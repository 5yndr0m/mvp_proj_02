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

// CreateExpenseRecord creates a new expense record
func CreateExpenseRecord(c fiber.Ctx) error {
	var req dto.CreateExpenseRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Parse expense date
	expenseDate, err := time.Parse("2006-01-02", req.ExpenseDate)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid expense_date format, use YYYY-MM-DD",
		})
	}

	// Get recorder ID from JWT context
	recordedBy, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Create expense record
	expenseRecord := models.ExpenseRecord{
		Category:      req.Category,
		Description:   req.Description,
		Amount:        req.Amount,
		Vendor:        req.Vendor,
		ExpenseDate:   expenseDate,
		PaymentMethod: req.PaymentMethod,
		RecordedBy:    recordedBy,
		ReceiptRef:    req.ReceiptRef,
		Notes:         req.Notes,
	}

	if err := database.DB.Create(&expenseRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not create expense record",
		})
	}

	// Load relationships for response
	database.DB.Preload("RecordedByUser").First(&expenseRecord, expenseRecord.ID)

	response := convertExpenseToDTO(expenseRecord)
	return c.Status(http.StatusCreated).JSON(response)
}

// GetExpenseRecords retrieves expense records with filtering
func GetExpenseRecords(c fiber.Ctx) error {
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
	query := database.DB.Model(&models.ExpenseRecord{}).
		Preload("RecordedByUser")

	// Apply filters
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	if month := c.Query("month"); month != "" {
		query = query.Where("TO_CHAR(expense_date, 'YYYY-MM') = ?", month)
	}

	if paymentMethod := c.Query("payment_method"); paymentMethod != "" {
		query = query.Where("payment_method = ?", paymentMethod)
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		query = query.Where("expense_date >= ?", fromDate)
	}

	if toDate := c.Query("to_date"); toDate != "" {
		query = query.Where("expense_date <= ?", toDate)
	}

	if vendor := c.Query("vendor"); vendor != "" {
		query = query.Where("vendor ILIKE ?", "%"+vendor+"%")
	}

	if search := c.Query("search"); search != "" {
		query = query.Where("description ILIKE ? OR vendor ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Get total count
	var totalCount int64
	countQuery := query
	countQuery.Count(&totalCount)

	// Get paginated results
	var expenseRecords []models.ExpenseRecord
	if err := query.Order("expense_date DESC").Offset(offset).Limit(limit).Find(&expenseRecords).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch expense records",
		})
	}

	// Convert to DTOs
	responses := make([]dto.ExpenseResponse, len(expenseRecords))
	for i, record := range expenseRecords {
		responses[i] = convertExpenseToDTO(record)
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

// GetExpenseRecordByID retrieves a single expense record
func GetExpenseRecordByID(c fiber.Ctx) error {
	id := c.Params("id")
	expenseID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid expense ID format",
		})
	}

	var expenseRecord models.ExpenseRecord
	if err := database.DB.Preload("RecordedByUser").
		First(&expenseRecord, "id = ?", expenseID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Expense record not found",
		})
	}

	response := convertExpenseToDTO(expenseRecord)
	return c.JSON(response)
}

// UpdateExpenseRecord updates an existing expense record
func UpdateExpenseRecord(c fiber.Ctx) error {
	id := c.Params("id")
	expenseID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid expense ID format",
		})
	}

	var req dto.UpdateExpenseRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	// Find existing record
	var expenseRecord models.ExpenseRecord
	if err := database.DB.First(&expenseRecord, "id = ?", expenseID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Expense record not found",
		})
	}

	// Update fields if provided
	if req.Category != nil {
		expenseRecord.Category = *req.Category
	}

	if req.Description != nil {
		expenseRecord.Description = *req.Description
	}

	if req.Amount != nil {
		expenseRecord.Amount = *req.Amount
	}

	if req.Vendor != nil {
		expenseRecord.Vendor = *req.Vendor
	}

	if req.ExpenseDate != nil {
		expenseDate, err := time.Parse("2006-01-02", *req.ExpenseDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid expense_date format, use YYYY-MM-DD",
			})
		}
		expenseRecord.ExpenseDate = expenseDate
	}

	if req.PaymentMethod != nil {
		expenseRecord.PaymentMethod = *req.PaymentMethod
	}

	if req.ReceiptRef != nil {
		expenseRecord.ReceiptRef = *req.ReceiptRef
	}

	if req.Notes != nil {
		expenseRecord.Notes = *req.Notes
	}

	// Save changes
	if err := database.DB.Save(&expenseRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update expense record",
		})
	}

	// Load relationships for response
	database.DB.Preload("RecordedByUser").First(&expenseRecord, expenseRecord.ID)

	response := convertExpenseToDTO(expenseRecord)
	return c.JSON(response)
}

// DeleteExpenseRecord deletes an expense record
func DeleteExpenseRecord(c fiber.Ctx) error {
	id := c.Params("id")
	expenseID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid expense ID format",
		})
	}

	// Check if record exists
	var expenseRecord models.ExpenseRecord
	if err := database.DB.First(&expenseRecord, "id = ?", expenseID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Expense record not found",
		})
	}

	// Delete the record
	if err := database.DB.Delete(&expenseRecord).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete expense record",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Expense record deleted successfully",
	})
}

// GetExpenseCategories returns available expense categories
func GetExpenseCategories(c fiber.Ctx) error {
	categories := models.GetExpenseCategories()

	return c.JSON(fiber.Map{
		"categories": categories,
	})
}

// Helper function to convert model to DTO
func convertExpenseToDTO(expense models.ExpenseRecord) dto.ExpenseResponse {
	response := dto.ExpenseResponse{
		ID:            expense.ID.String(),
		Category:      expense.Category,
		Description:   expense.Description,
		Amount:        expense.Amount,
		Vendor:        expense.Vendor,
		ExpenseDate:   expense.ExpenseDate.Format("2006-01-02"),
		PaymentMethod: expense.PaymentMethod,
		RecordedBy:    expense.RecordedBy.String(),
		ReceiptRef:    expense.ReceiptRef,
		Notes:         expense.Notes,
		CreatedAt:     expense.CreatedAt,
		UpdatedAt:     expense.UpdatedAt,
	}

	// Add relationship data if loaded
	if expense.RecordedByUser != nil {
		response.RecordedByName = expense.RecordedByUser.Name
		response.RecordedByUser = &dto.UserSummaryForFinancialDTO{
			ID:       expense.RecordedByUser.ID.String(),
			Username: expense.RecordedByUser.UserName,
			Name:     expense.RecordedByUser.Name,
			Email:    expense.RecordedByUser.Email,
		}
	}

	return response
}
