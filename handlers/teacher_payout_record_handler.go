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

// CreateTeacherPayout creates a new teacher payout record
func CreateTeacherPayout(c fiber.Ctx) error {
	var req dto.CreateTeacherPayoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Parse dates
	payoutDate, err := time.Parse("2006-01-02", req.PayoutDate)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payout_date format, use YYYY-MM-DD",
		})
	}

	payoutMonth, err := time.Parse("2006-01", req.PayoutMonth)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payout_month format, use YYYY-MM",
		})
	}

	// Verify teacher and class exist
	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", req.TeacherID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Teacher not found",
		})
	}

	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Class not found",
		})
	}

	// Get recorder ID from JWT context
	recordedBy, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Create payout record
	payoutRecord := models.TeacherPayoutRecord{
		TeacherID:             req.TeacherID,
		ClassID:               req.ClassID,
		Amount:                req.Amount,
		TotalRevenueCollected: req.TotalRevenueCollected,
		PayoutPercentage:      req.PayoutPercentage,
		PayoutDate:            payoutDate,
		PayoutMonth:           payoutMonth,
		PaymentMethod:         req.PaymentMethod,
		RecordedBy:            recordedBy,
		StudentCount:          req.StudentCount,
		Notes:                 req.Notes,
	}

	if err := database.DB.Create(&payoutRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not create payout record",
		})
	}

	// Load relationships for response
	database.DB.Preload("Teacher").Preload("Class").Preload("RecordedByUser").First(&payoutRecord, payoutRecord.ID)

	response := convertTeacherPayoutToDTO(payoutRecord)
	return c.Status(http.StatusCreated).JSON(response)
}

// GetTeacherPayouts retrieves teacher payout records with filtering
func GetTeacherPayouts(c fiber.Ctx) error {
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
	query := database.DB.Model(&models.TeacherPayoutRecord{}).
		Preload("Teacher").
		Preload("Class").
		Preload("RecordedByUser")

	// Apply filters
	if teacherID := c.Query("teacher_id"); teacherID != "" {
		query = query.Where("teacher_id = ?", teacherID)
	}

	if classID := c.Query("class_id"); classID != "" {
		query = query.Where("class_id = ?", classID)
	}

	if month := c.Query("month"); month != "" {
		query = query.Where("TO_CHAR(payout_month, 'YYYY-MM') = ?", month)
	}

	if paymentMethod := c.Query("payment_method"); paymentMethod != "" {
		query = query.Where("payment_method = ?", paymentMethod)
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		query = query.Where("payout_date >= ?", fromDate)
	}

	if toDate := c.Query("to_date"); toDate != "" {
		query = query.Where("payout_date <= ?", toDate)
	}

	// Get total count
	var totalCount int64
	countQuery := query
	countQuery.Count(&totalCount)

	// Get paginated results
	var payoutRecords []models.TeacherPayoutRecord
	if err := query.Order("payout_date DESC").Offset(offset).Limit(limit).Find(&payoutRecords).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch payout records",
		})
	}

	// Convert to DTOs
	responses := make([]dto.TeacherPayoutResponse, len(payoutRecords))
	for i, record := range payoutRecords {
		responses[i] = convertTeacherPayoutToDTO(record)
	}

	// Calculate statistics
	var totalAmount float64
	countQuery.Select("COALESCE(SUM(amount), 0)").Scan(&totalAmount)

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

// GetTeacherPayoutByID retrieves a single teacher payout record
func GetTeacherPayoutByID(c fiber.Ctx) error {
	id := c.Params("id")
	payoutID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payout ID format",
		})
	}

	var payoutRecord models.TeacherPayoutRecord
	if err := database.DB.Preload("Teacher").Preload("Class").Preload("RecordedByUser").
		First(&payoutRecord, "id = ?", payoutID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payout record not found",
		})
	}

	response := convertTeacherPayoutToDTO(payoutRecord)
	return c.JSON(response)
}

// UpdateTeacherPayout updates an existing teacher payout record
func UpdateTeacherPayout(c fiber.Ctx) error {
	id := c.Params("id")
	payoutID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payout ID format",
		})
	}

	var req dto.UpdateTeacherPayoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Find existing record
	var payoutRecord models.TeacherPayoutRecord
	if err := database.DB.First(&payoutRecord, "id = ?", payoutID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payout record not found",
		})
	}

	// Update fields if provided
	if req.Amount != nil {
		payoutRecord.Amount = *req.Amount
	}

	if req.TotalRevenueCollected != nil {
		payoutRecord.TotalRevenueCollected = *req.TotalRevenueCollected
	}

	if req.PayoutPercentage != nil {
		payoutRecord.PayoutPercentage = *req.PayoutPercentage
	}

	if req.PayoutDate != nil {
		payoutDate, err := time.Parse("2006-01-02", *req.PayoutDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payout_date format, use YYYY-MM-DD",
			})
		}
		payoutRecord.PayoutDate = payoutDate
	}

	if req.PayoutMonth != nil {
		payoutMonth, err := time.Parse("2006-01", *req.PayoutMonth)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payout_month format, use YYYY-MM",
			})
		}
		payoutRecord.PayoutMonth = payoutMonth
	}

	if req.PaymentMethod != nil {
		payoutRecord.PaymentMethod = *req.PaymentMethod
	}

	if req.StudentCount != nil {
		payoutRecord.StudentCount = *req.StudentCount
	}

	if req.Notes != nil {
		payoutRecord.Notes = *req.Notes
	}

	// Save changes
	if err := database.DB.Save(&payoutRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update payout record",
		})
	}

	// Load relationships for response
	database.DB.Preload("Teacher").Preload("Class").Preload("RecordedByUser").First(&payoutRecord, payoutRecord.ID)

	response := convertTeacherPayoutToDTO(payoutRecord)
	return c.JSON(response)
}

// DeleteTeacherPayout deletes a teacher payout record
func DeleteTeacherPayout(c fiber.Ctx) error {
	id := c.Params("id")
	payoutID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payout ID format",
		})
	}

	// Check if record exists
	var payoutRecord models.TeacherPayoutRecord
	if err := database.DB.First(&payoutRecord, "id = ?", payoutID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Payout record not found",
		})
	}

	// Delete the record
	if err := database.DB.Delete(&payoutRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete payout record",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Payout record deleted successfully",
	})
}

// CalculateTeacherPayout calculates the payout amount based on revenue and percentage
func CalculateTeacherPayout(c fiber.Ctx) error {
	var req dto.PayoutCalculationRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	amount := (req.TotalRevenue * req.PayoutPercentage) / 100

	response := dto.CalculationResponse{
		Amount: amount,
	}

	return c.JSON(response)
}

// Helper function to convert model to DTO
func convertTeacherPayoutToDTO(payout models.TeacherPayoutRecord) dto.TeacherPayoutResponse {
	response := dto.TeacherPayoutResponse{
		ID:                    payout.ID.String(),
		TeacherID:             payout.TeacherID.String(),
		ClassID:               payout.ClassID.String(),
		Amount:                payout.Amount,
		TotalRevenueCollected: payout.TotalRevenueCollected,
		PayoutPercentage:      payout.PayoutPercentage,
		PayoutDate:            payout.PayoutDate.Format("2006-01-02"),
		PayoutMonth:           payout.PayoutMonth.Format("2006-01"),
		PaymentMethod:         payout.PaymentMethod,
		RecordedBy:            payout.RecordedBy.String(),
		StudentCount:          payout.StudentCount,
		Notes:                 payout.Notes,
		CreatedAt:             payout.CreatedAt,
		UpdatedAt:             payout.UpdatedAt,
	}

	// Add relationship data if loaded
	if payout.Teacher != nil {
		response.TeacherName = payout.Teacher.FullName
	}

	if payout.Class != nil {
		response.ClassName = payout.Class.Name
	}

	if payout.RecordedByUser != nil {
		response.RecordedByName = payout.RecordedByUser.Name
		response.RecordedByUser = &dto.UserSummaryForFinancialDTO{
			ID:       payout.RecordedByUser.ID.String(),
			Username: payout.RecordedByUser.UserName,
			Name:     payout.RecordedByUser.Name,
			Email:    payout.RecordedByUser.Email,
		}
	}

	return response
}
