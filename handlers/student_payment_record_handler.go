package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateStudentPayment creates a new student payment record
func CreateStudentPayment(c fiber.Ctx) error {
	var req dto.CreateStudentPaymentRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Parse payment date
	paymentDate, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment_date format, use YYYY-MM-DD",
		})
	}

	// Parse payment month (only for class payments)
	var paymentMonth *time.Time
	if req.PaymentType == models.StudentPaymentTypeClass {
		if req.PaymentMonth == nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "payment_month is required for class payments",
			})
		}
		parsed, err := time.Parse("2006-01", *req.PaymentMonth)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payment_month format, use YYYY-MM",
			})
		}
		paymentMonth = &parsed
	}

	// Verify student exists
	var student models.Student
	if err := database.DB.First(&student, "id = ?", req.StudentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Student not found",
		})
	}

	// Admission fee payments must not carry class_id or payment_month
	if req.PaymentType == models.StudentPaymentTypeAdmission {
		if req.ClassID != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "admission fee payments must not include class_id",
			})
		}
		if req.PaymentMonth != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "admission fee payments must not include payment_month",
			})
		}
	}

	// Verify class exists (only for class payments)
	if req.PaymentType == models.StudentPaymentTypeClass {
		if req.ClassID == nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "class_id is required for class payments",
			})
		}
		var class models.Class
		if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "Class not found",
			})
		}
	}

	// Get recorder ID from JWT context
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Create payment record
	record := models.StudentPaymentRecord{
		StudentID:     req.StudentID,
		ClassID:       req.ClassID,
		PaymentType:   req.PaymentType,
		Amount:        req.Amount,
		PaymentDate:   paymentDate,
		PaymentMonth:  paymentMonth,
		PaymentMethod: req.PaymentMethod,
		RecordedBy:    userUUID,
		Notes:         req.Notes,
	}

	if err := database.DB.Create(&record).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create payment record",
		})
	}

	// Auto-update admission fee status if this is an admission fee payment
	if req.PaymentType == models.StudentPaymentTypeAdmission {
		student.AdmissionFeePaid = true
		if err := database.DB.Save(&student).Error; err != nil {
			// Log the error but don't fail the payment record creation
			// The payment record is already created successfully
		}
	}

	// Load relationships for response
	database.DB.Preload("Student").Preload("Class").Preload("RecordedByUser").First(&record, record.ID)

	response := convertStudentPaymentToDTO(record)
	return c.Status(http.StatusCreated).JSON(response)
}

// GetStudentPayments retrieves student payment records with filtering
func GetStudentPayments(c fiber.Ctx) error {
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
	query := database.DB.Model(&models.StudentPaymentRecord{}).
		Preload("Student").
		Preload("Class").
		Preload("RecordedByUser")

	// Apply filters
	if studentID := c.Query("student_id"); studentID != "" {
		query = query.Where("student_id = ?", studentID)
	}

	if classID := c.Query("class_id"); classID != "" {
		query = query.Where("class_id = ?", classID)
	}

	if month := c.Query("month"); month != "" {
		query = query.Where("TO_CHAR(payment_month, 'YYYY-MM') = ?", month)
	}

	if paymentMethod := c.Query("payment_method"); paymentMethod != "" {
		query = query.Where("payment_method = ?", paymentMethod)
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		query = query.Where("payment_date >= ?", fromDate)
	}

	if toDate := c.Query("to_date"); toDate != "" {
		query = query.Where("payment_date <= ?", toDate)
	}

	// Get total count
	var totalCount int64
	query.Count(&totalCount)

	// Get paginated results
	var paymentRecords []models.StudentPaymentRecord
	if err := query.Order("payment_date DESC").Offset(offset).Limit(limit).Find(&paymentRecords).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch payment records",
		})
	}

	// Convert to DTOs
	responses := make([]dto.StudentPaymentResponse, len(paymentRecords))
	for i, record := range paymentRecords {
		responses[i] = convertStudentPaymentToDTO(record)
	}

	// Calculate statistics
	var totalAmount float64
	statsQuery := database.DB.Model(&models.StudentPaymentRecord{})

	// Apply same filters as main query
	if studentID := c.Query("student_id"); studentID != "" {
		statsQuery = statsQuery.Where("student_id = ?", studentID)
	}

	if classID := c.Query("class_id"); classID != "" {
		statsQuery = statsQuery.Where("class_id = ?", classID)
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		statsQuery = statsQuery.Where("payment_date >= ?", fromDate)
	}

	if toDate := c.Query("to_date"); toDate != "" {
		statsQuery = statsQuery.Where("payment_date <= ?", toDate)
	}

	statsQuery.Select("COALESCE(SUM(amount), 0)").Scan(&totalAmount)

	totalPages := int((totalCount + int64(limit) - 1) / int64(limit))

	stats := &dto.FinancialRecordStats{
		TotalCount:    totalCount,
		TotalAmount:   totalAmount,
		AverageAmount: 0,
	}

	if totalCount > 0 {
		stats.AverageAmount = totalAmount / float64(totalCount)
	}

	response := dto.PaginatedResponse{
		Data:       responses,
		TotalCount: totalCount,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
		Stats:      stats,
	}

	return c.JSON(response)
}

// GetStudentPaymentByID retrieves a single student payment record
func GetStudentPaymentByID(c fiber.Ctx) error {
	id := c.Params("id")
	paymentID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment ID format",
		})
	}

	var paymentRecord models.StudentPaymentRecord
	if err := database.DB.Preload("Student").Preload("Class").Preload("RecordedByUser").
		First(&paymentRecord, "id = ?", paymentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payment record not found",
		})
	}

	response := convertStudentPaymentToDTO(paymentRecord)
	return c.JSON(response)
}

// UpdateStudentPayment updates an existing student payment record
func UpdateStudentPayment(c fiber.Ctx) error {
	id := c.Params("id")
	paymentID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment ID format",
		})
	}

	var req dto.UpdateStudentPaymentRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Find existing record
	var paymentRecord models.StudentPaymentRecord
	if err := database.DB.First(&paymentRecord, "id = ?", paymentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payment record not found",
		})
	}

	// Update fields if provided
	if req.Amount != nil {
		paymentRecord.Amount = *req.Amount
	}

	if req.PaymentDate != nil {
		paymentDate, err := time.Parse("2006-01-02", *req.PaymentDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payment_date format, use YYYY-MM-DD",
			})
		}
		paymentRecord.PaymentDate = paymentDate
	}

	if req.PaymentMonth != nil {
		paymentMonth, err := time.Parse("2006-01", *req.PaymentMonth)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payment_month format, use YYYY-MM",
			})
		}
		paymentRecord.PaymentMonth = &paymentMonth
	}

	if req.PaymentMethod != nil {
		paymentRecord.PaymentMethod = *req.PaymentMethod
	}

	if req.Notes != nil {
		paymentRecord.Notes = *req.Notes
	}

	// Save changes
	if err := database.DB.Save(&paymentRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update payment record",
		})
	}

	// Load relationships for response
	database.DB.Preload("Student").Preload("Class").Preload("RecordedByUser").First(&paymentRecord, paymentRecord.ID)

	response := convertStudentPaymentToDTO(paymentRecord)
	return c.JSON(response)
}

// DeleteStudentPayment deletes a student payment record
func DeleteStudentPayment(c fiber.Ctx) error {
	id := c.Params("id")
	paymentID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment ID format",
		})
	}

	// Check if record exists
	var paymentRecord models.StudentPaymentRecord
	if err := database.DB.First(&paymentRecord, "id = ?", paymentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payment record not found",
		})
	}

	// Delete the record
	if err := database.DB.Delete(&paymentRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete payment record",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Payment record deleted successfully",
	})
}

// Helper function to convert model to DTO
func convertStudentPaymentToDTO(payment models.StudentPaymentRecord) dto.StudentPaymentResponse {
	response := dto.StudentPaymentResponse{
		ID:            payment.ID.String(),
		StudentID:     payment.StudentID.String(),
		PaymentType:   payment.PaymentType,
		Amount:        payment.Amount,
		PaymentDate:   payment.PaymentDate.Format("2006-01-02"),
		PaymentMethod: payment.PaymentMethod,
		RecordedBy:    payment.RecordedBy.String(),
		Notes:         payment.Notes,
		CreatedAt:     payment.CreatedAt,
		UpdatedAt:     payment.UpdatedAt,
	}

	// Handle optional ClassID
	if payment.ClassID != nil {
		classID := payment.ClassID.String()
		response.ClassID = &classID
	}

	// Handle optional PaymentMonth
	if payment.PaymentMonth != nil {
		paymentMonth := payment.PaymentMonth.Format("2006-01")
		response.PaymentMonth = &paymentMonth
	}

	// Add relationship data if loaded
	if payment.Student != nil {
		response.StudentName = payment.Student.FullName
	}

	if payment.Class != nil {
		className := payment.Class.Name
		response.ClassName = &className
	}

	if payment.RecordedByUser != nil {
		response.RecordedByName = payment.RecordedByUser.Name
		response.RecordedByUser = &dto.UserSummaryForFinancialDTO{
			ID:       payment.RecordedByUser.ID.String(),
			Username: payment.RecordedByUser.UserName,
			Name:     payment.RecordedByUser.Name,
			Email:    payment.RecordedByUser.Email,
		}
	}

	return response
}
