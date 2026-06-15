package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// GetClassroomMaintenance godoc
// @Summary      List maintenance records for a classroom
// @Tags         Classrooms
// @Produce      json
// @Param        id     path  string false "Classroom UUID"
// @Param        status query string false "Filter by status: REPORTED|IN_PROGRESS|COMPLETED"
// @Success      200 {array}  models.ClassroomMaintenanceRecord
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/maintenance [get]
func GetClassroomMaintenance(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	query := database.DB.Where("classroom_id = ?", id).Order("created_at DESC")
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	var records []models.ClassroomMaintenanceRecord
	query.Preload("ReportedBy").Find(&records)
	return c.JSON(records)
}

// CreateMaintenanceRecord godoc
// @Summary      Report a maintenance issue for a classroom
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        id   path string                              true "Classroom UUID"
// @Param        body body dto.CreateMaintenanceRecordRequest  true "Issue details"
// @Success      201 {object} models.ClassroomMaintenanceRecord
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/maintenance [post]
func CreateMaintenanceRecord(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	var req dto.CreateMaintenanceRecordRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return c.Status(400).JSON(errs)
	}
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}
	record := models.ClassroomMaintenanceRecord{
		ClassroomID:  classroom.ID,
		Title:        req.Title,
		Description:  req.Description,
		ReportedByID: userUUID,
		Status:       models.MaintenanceReported,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create maintenance record"})
	}
	database.DB.Preload("ReportedBy").First(&record, "id = ?", record.ID)
	return c.Status(201).JSON(record)
}

// UpdateMaintenanceStatus godoc
// @Summary      Update the status of a maintenance record
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        id       path string                             true "Classroom UUID"
// @Param        recordId path string                             true "Maintenance record UUID"
// @Param        body     body dto.UpdateMaintenanceStatusRequest true "New status"
// @Success      200 {object} models.ClassroomMaintenanceRecord
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/maintenance/{recordId}/status [patch]
func UpdateMaintenanceStatus(c fiber.Ctx) error {
	classroomID := c.Params("id")
	recordID := c.Params("recordId")
	var record models.ClassroomMaintenanceRecord
	if err := database.DB.First(&record, "id = ? AND classroom_id = ?", recordID, classroomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Maintenance record not found"})
	}
	var req dto.UpdateMaintenanceStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return c.Status(400).JSON(errs)
	}
	record.Status = req.Status
	now := time.Now()
	switch req.Status {
	case models.MaintenanceInProgress:
		if record.StartedAt == nil {
			record.StartedAt = &now
		}
	case models.MaintenanceCompleted:
		if record.CompletedAt == nil {
			record.CompletedAt = &now
		}
	}
	if err := database.DB.Save(&record).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update status"})
	}
	database.DB.Preload("ReportedBy").First(&record, "id = ?", record.ID)
	return c.JSON(record)
}
