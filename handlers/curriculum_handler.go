package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetCurriculumItems returns curriculum items for a teacher, optionally filtered by semester and week.
// GET /api/lecturers/:id/curriculum?semester_id=&week=
func GetCurriculumItems(c fiber.Ctx) error {
	teacherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	q := database.DB.
		Joins("JOIN lecturer_subject_allocations lsa ON lsa.id = curriculum_items.allocation_id").
		Where("lsa.teacher_id = ? AND curriculum_items.deleted_at IS NULL", teacherID).
		Order("curriculum_items.week_number, curriculum_items.created_at")

	if semID := c.Query("semester_id"); semID != "" {
		sid, err := uuid.Parse(semID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("lsa.semester_id = ?", sid)
	}

	if week := c.Query("week"); week != "" {
		q = q.Where("curriculum_items.week_number = ?", week)
	}

	var items []models.CurriculumItem
	if err := q.Preload("Allocation").Preload("Allocation.Subject").Find(&items).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch curriculum items"})
	}

	resp := make([]dto.CurriculumItemResponse, len(items))
	for i, item := range items {
		resp[i] = curriculumItemToResponse(item)
	}
	return c.JSON(resp)
}

// CreateCurriculumItem adds a teaching topic to an allocation.
// POST /api/curriculum/
func CreateCurriculumItem(c fiber.Ctx) error {
	var req dto.CreateCurriculumItemRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Topic == "" || req.WeekNumber <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "topic and week_number are required"})
	}

	// Verify allocation exists
	var alloc models.LecturerSubjectAllocation
	if err := database.DB.First(&alloc, "id = ? AND deleted_at IS NULL", req.AllocationID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Allocation not found"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	item := models.CurriculumItem{
		AllocationID: req.AllocationID,
		Topic:        req.Topic,
		Description:  req.Description,
		WeekNumber:   req.WeekNumber,
		CreatedBy:    userID,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create curriculum item"})
	}
	return c.Status(201).JSON(curriculumItemToResponse(item))
}

// UpdateCurriculumItem performs a partial update on a curriculum item.
// PUT /api/curriculum/:itemId
func UpdateCurriculumItem(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	var item models.CurriculumItem
	if err := database.DB.First(&item, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Curriculum item not found"})
	}

	var req dto.UpdateCurriculumItemRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Topic != nil {
		item.Topic = *req.Topic
	}
	if req.Description != nil {
		item.Description = req.Description
	}
	if req.WeekNumber != nil {
		item.WeekNumber = *req.WeekNumber
	}
	if req.IsCompleted != nil {
		item.IsCompleted = *req.IsCompleted
		if *req.IsCompleted && item.CompletedAt == nil {
			now := time.Now()
			item.CompletedAt = &now
		} else if !*req.IsCompleted {
			item.CompletedAt = nil
		}
	}

	if err := database.DB.Save(&item).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update curriculum item"})
	}
	return c.JSON(curriculumItemToResponse(item))
}

// CompleteCurriculumItem marks an item as completed and stamps CompletedAt.
// PATCH /api/curriculum/:itemId/complete
func CompleteCurriculumItem(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	var item models.CurriculumItem
	if err := database.DB.First(&item, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Curriculum item not found"})
	}

	if item.IsCompleted {
		return c.Status(400).JSON(fiber.Map{"error": "Item is already marked as completed"})
	}

	now := time.Now()
	item.IsCompleted = true
	item.CompletedAt = &now

	if err := database.DB.Save(&item).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to complete curriculum item"})
	}
	return c.JSON(curriculumItemToResponse(item))
}

// DeleteCurriculumItem soft-deletes a curriculum item.
// DELETE /api/curriculum/:itemId
func DeleteCurriculumItem(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	result := database.DB.Where("id = ?", id).Delete(&models.CurriculumItem{})
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete curriculum item"})
	}
	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Curriculum item not found"})
	}
	return c.JSON(fiber.Map{"message": "Curriculum item deleted"})
}

func curriculumItemToResponse(item models.CurriculumItem) dto.CurriculumItemResponse {
	r := dto.CurriculumItemResponse{
		ID:           item.ID,
		AllocationID: item.AllocationID,
		Topic:        item.Topic,
		Description:  item.Description,
		WeekNumber:   item.WeekNumber,
		IsCompleted:  item.IsCompleted,
		CompletedAt:  item.CompletedAt,
		CreatedBy:    item.CreatedBy,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
	if item.Allocation != nil && item.Allocation.Subject != nil {
		r.SubjectName = item.Allocation.Subject.Name
	}
	return r
}
