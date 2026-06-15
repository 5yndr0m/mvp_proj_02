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

// CreateStaffCommission creates a new staff commission record
func CreateStaffCommission(c fiber.Ctx) error {
	var req dto.CreateStaffCommissionRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Parse dates
	paymentDate, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment_date format, use YYYY-MM-DD",
		})
	}

	paymentMonth, err := time.Parse("2006-01", req.PaymentMonth)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payment_month format, use YYYY-MM",
		})
	}

	// Verify staff member exists
	var staff models.User
	if err := database.DB.First(&staff, "id = ?", req.StaffID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Staff member not found",
		})
	}

	// Get recorder ID from JWT context
	recordedBy, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Create commission record
	commissionRecord := models.StaffCommissionRecord{
		StaffID:              req.StaffID,
		Amount:               req.Amount,
		CommissionPercentage: req.CommissionPercentage,
		PaymentDate:          paymentDate,
		PaymentMonth:         paymentMonth,
		PaymentMethod:        req.PaymentMethod,
		RecordedBy:           recordedBy,
		Notes:                req.Notes,
	}

	if err := database.DB.Create(&commissionRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not create commission record",
		})
	}

	// Load relationships for response
	database.DB.Preload("Staff").Preload("RecordedByUser").First(&commissionRecord, commissionRecord.ID)

	response := convertStaffCommissionToDTO(commissionRecord)
	return c.Status(http.StatusCreated).JSON(response)
}

// GetStaffCommissions retrieves staff commission records with filtering
func GetStaffCommissions(c fiber.Ctx) error {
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
	query := database.DB.Model(&models.StaffCommissionRecord{}).
		Preload("Staff").
		Preload("RecordedByUser")

	// Apply filters
	if staffID := c.Query("staff_id"); staffID != "" {
		query = query.Where("staff_id = ?", staffID)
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
	countQuery := query
	countQuery.Count(&totalCount)

	// Get paginated results
	var commissionRecords []models.StaffCommissionRecord
	if err := query.Order("payment_date DESC").Offset(offset).Limit(limit).Find(&commissionRecords).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch commission records",
		})
	}

	// Convert to DTOs
	responses := make([]dto.StaffCommissionResponse, len(commissionRecords))
	for i, record := range commissionRecords {
		responses[i] = convertStaffCommissionToDTO(record)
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

// GetStaffCommissionByID retrieves a single staff commission record
func GetStaffCommissionByID(c fiber.Ctx) error {
	id := c.Params("id")
	commissionID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid commission ID format",
		})
	}

	var commissionRecord models.StaffCommissionRecord
	if err := database.DB.Preload("Staff").Preload("RecordedByUser").
		First(&commissionRecord, "id = ?", commissionID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Commission record not found",
		})
	}

	response := convertStaffCommissionToDTO(commissionRecord)
	return c.JSON(response)
}

// UpdateStaffCommission updates an existing staff commission record
func UpdateStaffCommission(c fiber.Ctx) error {
	id := c.Params("id")
	commissionID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid commission ID format",
		})
	}

	var req dto.UpdateStaffCommissionRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Find existing record
	var commissionRecord models.StaffCommissionRecord
	if err := database.DB.First(&commissionRecord, "id = ?", commissionID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Commission record not found",
		})
	}

	// Update fields if provided
	if req.Amount != nil {
		commissionRecord.Amount = *req.Amount
	}

	if req.CommissionPercentage != nil {
		commissionRecord.CommissionPercentage = *req.CommissionPercentage
	}

	if req.PaymentDate != nil {
		paymentDate, err := time.Parse("2006-01-02", *req.PaymentDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payment_date format, use YYYY-MM-DD",
			})
		}
		commissionRecord.PaymentDate = paymentDate
	}

	if req.PaymentMonth != nil {
		paymentMonth, err := time.Parse("2006-01", *req.PaymentMonth)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid payment_month format, use YYYY-MM",
			})
		}
		commissionRecord.PaymentMonth = paymentMonth
	}

	if req.PaymentMethod != nil {
		commissionRecord.PaymentMethod = *req.PaymentMethod
	}

	if req.Notes != nil {
		commissionRecord.Notes = *req.Notes
	}

	// Save changes
	if err := database.DB.Save(&commissionRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update commission record",
		})
	}

	// Load relationships for response
	database.DB.Preload("Staff").Preload("RecordedByUser").First(&commissionRecord, commissionRecord.ID)

	response := convertStaffCommissionToDTO(commissionRecord)
	return c.JSON(response)
}

// DeleteStaffCommission deletes a staff commission record
func DeleteStaffCommission(c fiber.Ctx) error {
	id := c.Params("id")
	commissionID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid commission ID format",
		})
	}

	// Check if record exists
	var commissionRecord models.StaffCommissionRecord
	if err := database.DB.First(&commissionRecord, "id = ?", commissionID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Commission record not found",
		})
	}

	// Delete the record
	if err := database.DB.Delete(&commissionRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete commission record",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Commission record deleted successfully",
	})
}

// CalculateStaffCommission calculates the commission amount based on net revenue and percentage
func CalculateStaffCommission(c fiber.Ctx) error {
	var req dto.CommissionCalculationRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	netRevenue := req.TotalRevenue - req.TotalTeacherPayouts
	amount := (netRevenue * req.CommissionPercentage) / 100

	response := dto.CalculationResponse{
		Amount:     amount,
		NetRevenue: netRevenue,
	}

	return c.JSON(response)
}

// Helper function to convert model to DTO
func convertStaffCommissionToDTO(commission models.StaffCommissionRecord) dto.StaffCommissionResponse {
	response := dto.StaffCommissionResponse{
		ID:                   commission.ID.String(),
		StaffID:              commission.StaffID.String(),
		Amount:               commission.Amount,
		CommissionPercentage: commission.CommissionPercentage,
		PaymentDate:          commission.PaymentDate.Format("2006-01-02"),
		PaymentMonth:         commission.PaymentMonth.Format("2006-01"),
		PaymentMethod:        commission.PaymentMethod,
		RecordedBy:           commission.RecordedBy.String(),
		Notes:                commission.Notes,
		CreatedAt:            commission.CreatedAt,
		UpdatedAt:            commission.UpdatedAt,
	}

	// Add relationship data if loaded
	if commission.Staff != nil {
		response.StaffName = commission.Staff.Name
	}

	if commission.RecordedByUser != nil {
		response.RecordedByName = commission.RecordedByUser.Name
		response.RecordedByUser = &dto.UserSummaryForFinancialDTO{
			ID:       commission.RecordedByUser.ID.String(),
			Username: commission.RecordedByUser.UserName,
			Name:     commission.RecordedByUser.Name,
			Email:    commission.RecordedByUser.Email,
		}
	}

	return response
}
