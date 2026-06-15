package handlers

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

var (
	emailServiceOnce sync.Once
	emailServiceInst *services.EmailService
)

func getEmailService() *services.EmailService {
	emailServiceOnce.Do(func() {
		emailServiceInst = services.NewEmailService()
	})
	return emailServiceInst
}

// SendPaymentReceiptEmail sends a payment receipt email to guardian
func SendPaymentReceiptEmail(c fiber.Ctx) error {
	var req dto.SendPaymentReceiptEmailRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Get user ID from JWT context
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Get student information
	var student models.Student
	if err := database.DB.First(&student, "id = ?", req.StudentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Student not found",
		})
	}

	// Check if guardian has email consent
	if !student.GuardianEmailConsent {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Guardian has not consented to email communications",
		})
	}

	// Generate PDF receipt
	receiptData := map[string]interface{}{
		"StudentName":   student.FullName,
		"Amount":        req.Amount,
		"PaymentDate":   req.PaymentDate,
		"PaymentMethod": req.PaymentMethod,
		"ClassName":     req.ClassName,
		"GeneratedDate": time.Now().Format("02 January 2006"),
		"AcademyName":   utils.AcademyName(),
	}

	receiptMarkdown := `
# Payment Receipt

**Academy:** {{.AcademyName}}
**Receipt Date:** {{.GeneratedDate}}

---

## Student Information
- **Name:** {{.StudentName}}
- **Class:** {{.ClassName}}

## Payment Details
- **Amount:** LKR {{.Amount}}
- **Payment Date:** {{.PaymentDate}}
- **Payment Method:** {{.PaymentMethod}}

---

*Thank you for your payment. This is an official receipt from {{.AcademyName}}.*
`

	pdfBytes, err := utils.GeneratePDFFromTemplate(receiptMarkdown, receiptData)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate PDF receipt",
		})
	}

	// Create email log entry
	emailLog := models.EmailLog{
		RecipientEmail: student.GuardianEmail,
		RecipientType:  models.RecipientTypeStudentGuardian,
		RecipientID:    &student.ID,
		Subject:        "Payment Receipt - " + student.FullName,
		Body:           "Payment receipt email with PDF attachment",
		IsHTML:         true,
		EmailType:      models.EmailTypePaymentReceipt,
		Purpose:        "Payment receipt for amount: LKR " + strconv.FormatFloat(req.Amount, 'f', 2, 64),
		Status:         models.EmailStatusPending,
		SentBy:         userUUID,
	}

	// Save email log to database
	if err := database.DB.Create(&emailLog).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create email log",
		})
	}

	// Send email
	err = getEmailService().SendPaymentReceipt(student.GuardianEmail, student.FullName, req.Amount, pdfBytes)
	if err != nil {
		// Update email log with failure
		emailLog.Status = models.EmailStatusFailed
		emailLog.ErrorMessage = err.Error()
		database.DB.Save(&emailLog)

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to send email: " + err.Error(),
		})
	}

	// Update email log with success
	now := time.Now()
	emailLog.Status = models.EmailStatusSent
	emailLog.SentAt = &now
	database.DB.Save(&emailLog)

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Payment receipt email sent successfully",
		"email_id": emailLog.ID.String(),
	})
}

// SendClassCancellationEmail sends class cancellation notification to guardians
func SendClassCancellationEmail(c fiber.Ctx) error {
	var req dto.SendClassCancellationEmailRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Get user ID from JWT context
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Get class information
	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Class not found",
		})
	}

	// Get all enrolled students with email consent
	var enrollments []models.Enrollment
	if err := database.DB.Preload("Student").Where("class_id = ? AND status = 'ACTIVE'", req.ClassID).Find(&enrollments).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch enrolled students",
		})
	}

	emailsSent := 0
	emailsFailed := 0

	for _, enrollment := range enrollments {
		student := enrollment.Student
		if student == nil || !student.GuardianEmailConsent {
			continue // Skip students without email consent
		}

		// Create email log entry
		emailLog := models.EmailLog{
			RecipientEmail: student.GuardianEmail,
			RecipientType:  models.RecipientTypeStudentGuardian,
			RecipientID:    &student.ID,
			Subject:        "Class Cancellation Notice - " + class.Name,
			Body:           "Class cancellation notification",
			IsHTML:         true,
			EmailType:      models.EmailTypeClassCancellation,
			Purpose:        "Class cancellation for " + class.Name + " on " + req.CancellationDate,
			Status:         models.EmailStatusPending,
			SentBy:         userUUID,
		}

		// Save email log to database
		if err := database.DB.Create(&emailLog).Error; err != nil {
			emailsFailed++
			continue
		}

		// Send email
		err := getEmailService().SendClassCancellation(
			student.GuardianEmail,
			student.FullName,
			class.Name,
			req.CancellationDate,
			req.Reason,
		)

		if err != nil {
			// Update email log with failure
			emailLog.Status = models.EmailStatusFailed
			emailLog.ErrorMessage = err.Error()
			database.DB.Save(&emailLog)
			emailsFailed++
		} else {
			// Update email log with success
			now := time.Now()
			emailLog.Status = models.EmailStatusSent
			emailLog.SentAt = &now
			database.DB.Save(&emailLog)
			emailsSent++
		}

		// Small delay between emails
		time.Sleep(500 * time.Millisecond)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "Class cancellation emails processed",
		"emails_sent":   emailsSent,
		"emails_failed": emailsFailed,
	})
}

// SendCustomEmail sends a custom email to specific recipients
func SendCustomEmail(c fiber.Ctx) error {
	var req dto.SendCustomEmailRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Get user ID from JWT context
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	emailsSent := 0
	emailsFailed := 0

	for _, recipientEmail := range req.Recipients {
		// Create email log entry
		emailLog := models.EmailLog{
			RecipientEmail: recipientEmail,
			RecipientType:  models.RecipientTypeBulk,
			Subject:        req.Subject,
			Body:           req.Body,
			IsHTML:         req.IsHTML,
			EmailType:      models.EmailTypeCustomMessage,
			Purpose:        "Custom email: " + req.Subject,
			Status:         models.EmailStatusPending,
			SentBy:         userUUID,
		}

		// Save email log to database
		if err := database.DB.Create(&emailLog).Error; err != nil {
			emailsFailed++
			continue
		}

		// Prepare email request
		emailReq := services.EmailRequest{
			To:      []string{recipientEmail},
			Subject: req.Subject,
			Body:    req.Body,
			IsHTML:  req.IsHTML,
		}

		// Send email
		err := getEmailService().SendEmail(emailReq)
		if err != nil {
			// Update email log with failure
			emailLog.Status = models.EmailStatusFailed
			emailLog.ErrorMessage = err.Error()
			database.DB.Save(&emailLog)
			emailsFailed++
		} else {
			// Update email log with success
			now := time.Now()
			emailLog.Status = models.EmailStatusSent
			emailLog.SentAt = &now
			database.DB.Save(&emailLog)
			emailsSent++
		}

		// Small delay between emails
		time.Sleep(500 * time.Millisecond)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "Custom emails processed",
		"emails_sent":   emailsSent,
		"emails_failed": emailsFailed,
	})
}

// GetEmailLogs retrieves email logs with filtering and pagination
func GetEmailLogs(c fiber.Ctx) error {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Build query with filters
	query := database.DB.Model(&models.EmailLog{}).
		Preload("SentByUser")

	// Apply filters
	if recipientEmail := c.Query("recipient_email"); recipientEmail != "" {
		query = query.Where("recipient_email ILIKE ?", "%"+recipientEmail+"%")
	}

	if emailType := c.Query("email_type"); emailType != "" {
		query = query.Where("email_type = ?", emailType)
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		query = query.Where("created_at >= ?", fromDate)
	}

	if toDate := c.Query("to_date"); toDate != "" {
		query = query.Where("created_at <= ?", toDate)
	}

	if recipientID := c.Query("recipient_id"); recipientID != "" {
		query = query.Where("recipient_id = ?", recipientID)
	}

	// Get total count
	var totalCount int64
	query.Count(&totalCount)

	// Get paginated results
	var emailLogs []models.EmailLog
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&emailLogs).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch email logs",
		})
	}

	// Convert to DTOs
	responses := make([]dto.EmailLogResponse, len(emailLogs))
	for i, log := range emailLogs {
		responses[i] = convertEmailLogToDTO(log)
	}

	totalPages := int((totalCount + int64(limit) - 1) / int64(limit))

	response := dto.PaginatedResponse{
		Data:       responses,
		TotalCount: totalCount,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return c.JSON(response)
}

// TestEmailService tests the email service configuration
func TestEmailService(c fiber.Ctx) error {
	// Get user ID from JWT context
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Create email log entry
	emailLog := models.EmailLog{
		RecipientEmail: "sdilanjana18@gmail.com",
		RecipientType:  models.RecipientTypeSystem,
		Subject:        "Email Service Test - CMS Academy",
		Body:           "This is a test email to verify the email service is working correctly.",
		IsHTML:         false,
		EmailType:      models.EmailTypeSystemTest,
		Purpose:        "Email service configuration test",
		Status:         models.EmailStatusPending,
		SentBy:         userUUID,
	}

	// Save email log to database
	if err := database.DB.Create(&emailLog).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create email log",
		})
	}

	// Test email service
	err := getEmailService().TestEmailConnection()
	if err != nil {
		// Update email log with failure
		emailLog.Status = models.EmailStatusFailed
		emailLog.ErrorMessage = err.Error()
		database.DB.Save(&emailLog)

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Email service test failed: " + err.Error(),
		})
	}

	// Update email log with success
	now := time.Now()
	emailLog.Status = models.EmailStatusSent
	emailLog.SentAt = &now
	database.DB.Save(&emailLog)

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Email service test successful",
	})
}

// Helper function to convert EmailLog model to DTO
func convertEmailLogToDTO(log models.EmailLog) dto.EmailLogResponse {
	response := dto.EmailLogResponse{
		ID:             log.ID.String(),
		RecipientEmail: log.RecipientEmail,
		RecipientType:  log.RecipientType,
		Subject:        log.Subject,
		EmailType:      log.EmailType,
		Purpose:        log.Purpose,
		Status:         log.Status,
		CreatedAt:      log.CreatedAt,
		UpdatedAt:      log.UpdatedAt,
	}

	if log.RecipientID != nil {
		recipientID := log.RecipientID.String()
		response.RecipientID = &recipientID
	}

	if log.SentAt != nil {
		sentAt := log.SentAt.Format("2006-01-02T15:04:05Z07:00")
		response.SentAt = &sentAt
	}

	if log.DeliveredAt != nil {
		deliveredAt := log.DeliveredAt.Format("2006-01-02T15:04:05Z07:00")
		response.DeliveredAt = &deliveredAt
	}

	if log.SentByUser != nil {
		response.SentByName = log.SentByUser.Name
	}

	return response
}

// SendEnhancedReceiptEmail sends a styled HTML payment receipt email to guardian
func SendEnhancedReceiptEmail(c fiber.Ctx) error {
	var req dto.SendPaymentReceiptEmailRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", req.StudentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}

	if !student.GuardianEmailConsent {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Guardian has not consented to email communications",
		})
	}

	receiptData := map[string]interface{}{
		"StudentName":   student.FullName,
		"Amount":        req.Amount,
		"PaymentDate":   req.PaymentDate,
		"PaymentMethod": req.PaymentMethod,
		"ClassName":     req.ClassName,
		"GeneratedDate": time.Now().Format("02 January 2006"),
		"AcademyName":   utils.AcademyName(),
	}

	receiptMarkdown := `
# Payment Receipt

**Academy:** {{.AcademyName}}
**Receipt Date:** {{.GeneratedDate}}

---

## Student Information
- **Name:** {{.StudentName}}
- **Class:** {{.ClassName}}

## Payment Details
- **Amount:** LKR {{.Amount}}
- **Payment Date:** {{.PaymentDate}}
- **Payment Method:** {{.PaymentMethod}}

---

*Thank you for your payment. This is an official receipt from {{.AcademyName}}.*
`

	pdfBytes, err := utils.GeneratePDFFromTemplate(receiptMarkdown, receiptData)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate PDF receipt"})
	}

	emailLog := models.EmailLog{
		RecipientEmail: student.GuardianEmail,
		RecipientType:  models.RecipientTypeStudentGuardian,
		RecipientID:    &student.ID,
		Subject:        "Payment Receipt - " + student.FullName,
		Body:           "Enhanced payment receipt email with PDF attachment",
		IsHTML:         true,
		EmailType:      models.EmailTypePaymentReceipt,
		Purpose:        "Enhanced payment receipt for amount: LKR " + strconv.FormatFloat(req.Amount, 'f', 2, 64),
		Status:         models.EmailStatusPending,
		SentBy:         userUUID,
	}

	if err := database.DB.Create(&emailLog).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create email log"})
	}

	err = getEmailService().SendEnhancedPaymentReceipt(
		student.GuardianEmail, student.FullName, req.ClassName,
		req.Amount, req.PaymentDate, req.PaymentMethod, pdfBytes,
	)
	if err != nil {
		emailLog.Status = models.EmailStatusFailed
		emailLog.ErrorMessage = err.Error()
		database.DB.Save(&emailLog)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send email: " + err.Error()})
	}

	now := time.Now()
	emailLog.Status = models.EmailStatusSent
	emailLog.SentAt = &now
	database.DB.Save(&emailLog)

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Enhanced payment receipt email sent successfully",
		"email_id": emailLog.ID.String(),
	})
}

// SendWelcomeEmail sends a welcome email to a newly enrolled student's guardian
func SendWelcomeEmail(c fiber.Ctx) error {
	var req struct {
		StudentID string `json:"student_id" validate:"required,uuid"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", req.StudentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}

	if !student.GuardianEmailConsent {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Guardian has not consented to email communications",
		})
	}

	// Get the student's most recent active enrollment for class name
	var enrollment models.Enrollment
	className := "your enrolled class"
	if err := database.DB.Preload("Class").
		Where("student_id = ? AND status = ?", student.ID, models.EnrollmentStatusEnrolled).
		Order("created_at DESC").
		First(&enrollment).Error; err == nil && enrollment.Class != nil {
		className = enrollment.Class.Name
	}

	emailLog := models.EmailLog{
		RecipientEmail: student.GuardianEmail,
		RecipientType:  models.RecipientTypeStudentGuardian,
		RecipientID:    &student.ID,
		Subject:        "Welcome to " + utils.AcademyName() + " - " + student.FullName,
		Body:           "Welcome email for new student",
		IsHTML:         true,
		EmailType:      models.EmailTypeWelcome,
		Purpose:        "Welcome email for student: " + student.FullName,
		Status:         models.EmailStatusPending,
		SentBy:         userUUID,
	}

	if err := database.DB.Create(&emailLog).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create email log"})
	}

	err := getEmailService().SendWelcomeEmail(student.GuardianEmail, student.FullName, className)
	if err != nil {
		emailLog.Status = models.EmailStatusFailed
		emailLog.ErrorMessage = err.Error()
		database.DB.Save(&emailLog)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send email: " + err.Error()})
	}

	now := time.Now()
	emailLog.Status = models.EmailStatusSent
	emailLog.SentAt = &now
	database.DB.Save(&emailLog)

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Welcome email sent successfully",
	})
}
