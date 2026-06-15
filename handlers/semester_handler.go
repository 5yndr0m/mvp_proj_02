package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetSemesters returns all semesters. Pass ?active=true to filter to active only.
func GetSemesters(c fiber.Ctx) error {
	var semesters []models.Semester
	q := database.DB.Order("start_date DESC")
	if c.Query("active") == "true" {
		q = q.Where("is_active = true")
	}
	if err := q.Find(&semesters).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch semesters"})
	}

	resp := make([]dto.SemesterResponse, len(semesters))
	for i, s := range semesters {
		resp[i] = semesterToResponse(s)
	}
	return c.JSON(resp)
}

// GetActiveSemester returns the single active semester (404 if none).
func GetActiveSemester(c fiber.Ctx) error {
	var semester models.Semester
	if err := database.DB.Where("is_active = true").First(&semester).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "No active semester found"})
	}
	return c.JSON(semesterToResponse(semester))
}

// CreateSemester creates a new semester. Does NOT auto-activate it.
func CreateSemester(c fiber.Ctx) error {
	var req dto.CreateSemesterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Name == "" || req.StartDate.IsZero() || req.EndDate.IsZero() {
		return c.Status(400).JSON(fiber.Map{"error": "name, start_date, and end_date are required"})
	}
	if !req.EndDate.After(req.StartDate) {
		return c.Status(400).JSON(fiber.Map{"error": "end_date must be after start_date"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)

	semester := models.Semester{
		Name:      req.Name,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		IsActive:  false,
		CreatedBy: userID,
	}

	if err := database.DB.Create(&semester).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create semester"})
	}
	return c.Status(201).JSON(semesterToResponse(semester))
}

// UpdateSemester performs a partial update. If is_active is set to true,
// all other semesters are deactivated first (only one can be active).
func UpdateSemester(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid semester ID"})
	}

	var semester models.Semester
	if err := database.DB.First(&semester, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Semester not found"})
	}

	var req dto.UpdateSemesterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name != nil {
		semester.Name = *req.Name
	}
	if req.StartDate != nil {
		semester.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		semester.EndDate = *req.EndDate
	}
	if req.IsActive != nil && *req.IsActive {
		// Deactivate all others before activating this one
		if err := database.DB.Model(&models.Semester{}).
			Where("id != ?", id).
			Update("is_active", false).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to deactivate other semesters"})
		}
		semester.IsActive = true
	} else if req.IsActive != nil {
		semester.IsActive = false
	}

	if !semester.EndDate.After(semester.StartDate) {
		return c.Status(400).JSON(fiber.Map{"error": "end_date must be after start_date"})
	}

	if err := database.DB.Save(&semester).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update semester"})
	}
	return c.JSON(semesterToResponse(semester))
}

// GetSemesterSchedule returns all ClassSchedules linked to a given semester.
func GetSemesterSchedule(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid semester ID"})
	}

	var semester models.Semester
	if err := database.DB.First(&semester, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Semester not found"})
	}

	var schedules []models.ClassSchedule
	if err := database.DB.
		Preload("Class").
		Preload("Classroom").
		Where("semester_id = ?", id).
		Order("day_of_week, start_time").
		Find(&schedules).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch schedules"})
	}

	return c.JSON(fiber.Map{
		"semester":  semesterToResponse(semester),
		"schedules": schedules,
		"count":     len(schedules),
	})
}

func semesterToResponse(s models.Semester) dto.SemesterResponse {
	return dto.SemesterResponse{
		ID:        s.ID,
		Name:      s.Name,
		StartDate: s.StartDate,
		EndDate:   s.EndDate,
		IsActive:  s.IsActive,
		CreatedBy: s.CreatedBy,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
