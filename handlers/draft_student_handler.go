package handlers

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
	"gorm.io/gorm"
)

// SubmitDraftStudent handles public form submissions
func SubmitDraftStudent(c fiber.Ctx) error {
	var req dto.DraftStudentSubmissionRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request format"})
	}

	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date of birth format, use YYYY-MM-DD"})
	}

	// Get client IP and User-Agent for tracking
	clientIP := c.IP()
	userAgent := c.Get("User-Agent")

	// Create draft student record
	draftStudent := models.DraftStudent{
		FullName:                req.FullName,
		NICNo:                   req.NICNo,
		Occupation:              req.Occupation,
		Gender:                  req.Gender,
		DateOfBirth:             dob,
		Address:                 req.Address,
		HomeContact:             req.HomeContact,
		GuardianName:            req.GuardianName,
		GuardianContact:         req.GuardianContact,
		GuardianEmail:           req.GuardianEmail,
		GuardianEmailConsent:    req.GuardianEmailConsent,
		GuardianWhatsAppConsent: req.GuardianWhatsAppConsent,
		PreferredClassType:      req.PreferredClassType,
		AdditionalNotes:         req.AdditionalNotes,
		Status:                  "pending",
		SubmissionDate:          time.Now(),
		IPAddress:               &clientIP,
		UserAgent:               &userAgent,
		RegistrationToken:       req.RegistrationToken,
	}

	if err := database.DB.Create(&draftStudent).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to submit registration"})
	}

	// Send confirmation email to guardian if consent given
	if req.GuardianEmailConsent && req.GuardianEmail != "" {
		go sendConfirmationEmail(draftStudent)
	}

	return c.JSON(fiber.Map{
		"message": "Registration submitted successfully",
		"id":      draftStudent.ID,
		"status":  "pending",
	})
}

// GetDraftStudents retrieves all draft students with filtering
func GetDraftStudents(c fiber.Ctx) error {
	status := c.Query("status", "")
	limitStr := c.Query("limit", "50")
	offsetStr := c.Query("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	if limit > 100 {
		limit = 100
	}

	query := database.DB.Model(&models.DraftStudent{}).
		Preload("ReviewedByUser").
		Preload("CreatedStudent")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get paginated results
	var draftStudents []models.DraftStudent
	if err := query.Limit(limit).Offset(offset).Order("submission_date DESC").Find(&draftStudents).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to retrieve draft students"})
	}

	// Get status counts in a single query
	type statusCount struct {
		Status string
		Count  int64
	}
	var statusCounts []statusCount
	database.DB.Model(&models.DraftStudent{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&statusCounts)
	var pendingCount, approvedCount, rejectedCount int64
	for _, sc := range statusCounts {
		switch sc.Status {
		case "pending":
			pendingCount = sc.Count
		case "approved":
			approvedCount = sc.Count
		case "rejected":
			rejectedCount = sc.Count
		}
	}

	// Convert to response format
	responses := make([]dto.DraftStudentResponse, len(draftStudents))
	for i, ds := range draftStudents {
		responses[i] = toDraftStudentResponse(ds)
	}

	return c.JSON(dto.DraftStudentListResponse{
		DraftStudents: responses,
		Total:         int(total),
		PendingCount:  int(pendingCount),
		ApprovedCount: int(approvedCount),
		RejectedCount: int(rejectedCount),
	})
}

// GetDraftStudentByID retrieves a specific draft student
func GetDraftStudentByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	var draftStudent models.DraftStudent
	if err := database.DB.Preload("ReviewedByUser").Preload("CreatedStudent").First(&draftStudent, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Draft student not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	return c.JSON(toDraftStudentResponse(draftStudent))
}

// ApproveDraftStudent approves a draft and creates a real student
func ApproveDraftStudent(c fiber.Ctx) (retErr error) {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	var req dto.DraftStudentApprovalRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request format"})
	}

	// Start transaction
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			retErr = c.Status(500).JSON(fiber.Map{"error": "Internal server error during approval"})
		}
	}()

	// Get draft student
	var draftStudent models.DraftStudent
	if err := tx.First(&draftStudent, id).Error; err != nil {
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Draft student not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	if draftStudent.Status != "pending" {
		tx.Rollback()
		return c.Status(400).JSON(fiber.Map{"error": "Draft student is not in pending status"})
	}

	// Check if admission number already exists
	var existingStudent models.Student
	if err := tx.Where("admission_no = ?", req.AdmissionNo).First(&existingStudent).Error; err == nil {
		tx.Rollback()
		return c.Status(400).JSON(fiber.Map{"error": "Admission number already exists"})
	}

	// Parse registration date
	regDate := time.Now()
	if req.RegistrationDate != nil && *req.RegistrationDate != "" {
		regDate, err = time.Parse("2006-01-02", *req.RegistrationDate)
		if err != nil {
			tx.Rollback()
			return c.Status(400).JSON(fiber.Map{"error": "Invalid registration_date format, use YYYY-MM-DD"})
		}
	}

	// Create student record
	student := models.Student{
		AdmissionNo:               req.AdmissionNo,
		FullName:                  draftStudent.FullName,
		NICNo:                     draftStudent.NICNo,
		Occupation:                draftStudent.Occupation,
		Gender:                    draftStudent.Gender,
		DateOfBirth:               draftStudent.DateOfBirth,
		Address:                   draftStudent.Address,
		HomeContact:               draftStudent.HomeContact,
		GuardianName:              draftStudent.GuardianName,
		GuardianContact:           draftStudent.GuardianContact,
		GuardianEmail:             draftStudent.GuardianEmail,
		GuardianEmailConsent:      draftStudent.GuardianEmailConsent,
		GuardianWhatsAppConsent:   draftStudent.GuardianWhatsAppConsent,
		AdmissionFeePaid:          req.AdmissionFeePaid,
		AdmissionFeeAmount:        req.AdmissionFeeAmount,
		AdmissionFeePaymentMethod: req.AdmissionFeePaymentMethod,
		AdmissionFeeNotes:         req.AdmissionFeeNotes,
		RegistrationDate:          regDate,
		AuthorizedBy:              req.AuthorizedBy,
		CreatedBy:                 req.AuthorizedBy, // Same person who approves also becomes creator
	}

	if err := tx.Create(&student).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create student record"})
	}

	// Update draft student status
	now := time.Now()
	draftStudent.Status = "approved"
	draftStudent.ReviewedAt = &now
	draftStudent.ReviewedBy = &req.AuthorizedBy
	draftStudent.ReviewNotes = req.ReviewNotes
	draftStudent.CreatedStudentID = &student.ID

	if err := tx.Save(&draftStudent).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update draft student status"})
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to complete approval"})
	}

	// Send welcome email to guardian if consent given
	if draftStudent.GuardianEmailConsent && draftStudent.GuardianEmail != "" {
		go sendWelcomeEmail(student, draftStudent)
	}

	return c.JSON(fiber.Map{
		"message":          "Draft student approved successfully",
		"student_id":       student.ID,
		"admission_no":     student.AdmissionNo,
		"draft_student_id": draftStudent.ID,
	})
}

// RejectDraftStudent rejects a draft student
func RejectDraftStudent(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	var req dto.DraftStudentReviewRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request format"})
	}

	// Get draft student
	var draftStudent models.DraftStudent
	if err := database.DB.First(&draftStudent, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Draft student not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	if draftStudent.Status != "pending" {
		return c.Status(400).JSON(fiber.Map{"error": "Draft student is not in pending status"})
	}

	// Update draft student status
	now := time.Now()
	draftStudent.Status = "rejected"
	draftStudent.ReviewedAt = &now
	draftStudent.ReviewedBy = &req.ReviewedBy
	draftStudent.ReviewNotes = req.ReviewNotes

	if err := database.DB.Save(&draftStudent).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update draft student status"})
	}

	// Send rejection email to guardian if consent given
	if draftStudent.GuardianEmailConsent && draftStudent.GuardianEmail != "" {
		go sendRejectionEmail(draftStudent)
	}

	return c.JSON(fiber.Map{
		"message": "Draft student rejected",
		"id":      draftStudent.ID,
	})
}

// GetRegistrationFormConfig generates public form URL and QR code
func GetRegistrationFormConfig(c fiber.Ctx) error {
	// Generate unique registration token
	token := uuid.New().String()

	// Use FRONTEND_URL env var so the link points to the Next.js app, not the API server
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = c.BaseURL() // fallback
	}
	publicFormURL := frontendURL + "/register?token=" + token
	baseURL := c.BaseURL()

	// Generate QR code using the QR service
	qrService := services.NewQRService()
	qrCodeData, err := qrService.GenerateRegistrationQRCode(publicFormURL, utils.AcademyName())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate QR code"})
	}

	// Get institute info (you might want to store this in database or config)
	instituteInfo := dto.InstituteInfo{
		Name:        utils.AcademyName(),
		Address:     "123 Music Street, Colombo 03",
		Phone:       "+94 11 234 5678",
		Email:       "info@musicacademy.lk",
		Website:     stringPtr("https://musicacademy.lk"),
		Description: stringPtr("Premier music education institute"),
	}

	return c.JSON(fiber.Map{
		"public_form_url":    publicFormURL,
		"qr_code_data":       qrCodeData,
		"qr_code_url":        baseURL + "/api/qr/image?url=" + publicFormURL,
		"registration_token": token,
		"institute_info":     instituteInfo,
	})
}

// Helper functions
func toDraftStudentResponse(ds models.DraftStudent) dto.DraftStudentResponse {
	response := dto.DraftStudentResponse{
		ID:                      ds.ID,
		FullName:                ds.FullName,
		NICNo:                   ds.NICNo,
		Occupation:              ds.Occupation,
		Gender:                  ds.Gender,
		DateOfBirth:             ds.DateOfBirth.Format("2006-01-02"),
		Address:                 ds.Address,
		HomeContact:             ds.HomeContact,
		GuardianName:            ds.GuardianName,
		GuardianContact:         ds.GuardianContact,
		GuardianEmail:           ds.GuardianEmail,
		GuardianEmailConsent:    ds.GuardianEmailConsent,
		GuardianWhatsAppConsent: ds.GuardianWhatsAppConsent,
		PreferredClassType:      ds.PreferredClassType,
		AdditionalNotes:         ds.AdditionalNotes,
		Status:                  ds.Status,
		SubmissionDate:          ds.SubmissionDate.Format(time.RFC3339),
		ReviewNotes:             ds.ReviewNotes,
		CreatedStudentID:        ds.CreatedStudentID,
	}

	if ds.ReviewedAt != nil {
		reviewedAt := ds.ReviewedAt.Format(time.RFC3339)
		response.ReviewedAt = &reviewedAt
	}

	if ds.ReviewedByUser != nil {
		response.ReviewedByUser = ds.ReviewedByUser
	}

	if ds.CreatedStudent != nil {
		response.CreatedStudent = ds.CreatedStudent
	}

	return response
}

func sendConfirmationEmail(ds models.DraftStudent) {
	subject := "Registration Submitted Successfully"
	body := `Dear ` + ds.GuardianName + `,

Thank you for submitting the registration form for ` + ds.FullName + `.

Your application has been received and is currently under review. We will contact you within 2-3 business days with the next steps.

Reference ID: ` + ds.ID.String() + `

Best regards,
` + utils.AcademyName() + ` Admissions Team`

	emailSvc := services.NewEmailService()
	req := services.EmailRequest{
		To:      []string{ds.GuardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  false,
	}
	if err := emailSvc.SendEmail(req); err != nil {
		log.Printf("[EMAIL] Failed to send confirmation to %s: %v", ds.GuardianEmail, err)
	}
}

func sendWelcomeEmail(student models.Student, ds models.DraftStudent) {
	subject := "Welcome to " + utils.AcademyName() + "!"
	body := `Dear ` + ds.GuardianName + `,

Congratulations! We are pleased to inform you that ` + ds.FullName + `'s application has been approved.

Student Details:
- Admission Number: ` + student.AdmissionNo + `
- Registration Date: ` + student.RegistrationDate.Format("January 2, 2006") + `

Please contact our office to complete the enrollment process and schedule the first class.

Best regards,
` + utils.AcademyName() + ` Team`

	emailSvc := services.NewEmailService()
	req := services.EmailRequest{
		To:      []string{ds.GuardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  false,
	}
	if err := emailSvc.SendEmail(req); err != nil {
		log.Printf("[EMAIL] Failed to send welcome email to %s: %v", ds.GuardianEmail, err)
	}
}

func sendRejectionEmail(ds models.DraftStudent) {
	subject := "Registration Application Update"
	body := `Dear ` + ds.GuardianName + `,

Thank you for your interest in ` + utils.AcademyName() + ` for ` + ds.FullName + `.

After careful review, we are unable to proceed with the application at this time.`

	if ds.ReviewNotes != nil && *ds.ReviewNotes != "" {
		body += `

Reason: ` + *ds.ReviewNotes
	}

	body += `

Please feel free to contact us if you have any questions or would like to reapply in the future.

Best regards,
` + utils.AcademyName() + ` Admissions Team`

	emailSvc := services.NewEmailService()
	req := services.EmailRequest{
		To:      []string{ds.GuardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  false,
	}
	if err := emailSvc.SendEmail(req); err != nil {
		log.Printf("[EMAIL] Failed to send rejection email to %s: %v", ds.GuardianEmail, err)
	}
}

func stringPtr(s string) *string {
	return &s
}
