package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// GetClassroomUtilities godoc
// @Summary      List utilities for a classroom
// @Tags         Classrooms
// @Produce      json
// @Param        id path string true "Classroom UUID"
// @Success      200 {array}  models.ClassroomUtility
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/utilities [get]
func GetClassroomUtilities(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	var utilities []models.ClassroomUtility
	database.DB.Where("classroom_id = ?", id).Order("utility_type, created_at").Find(&utilities)
	return c.JSON(utilities)
}

// CreateClassroomUtility godoc
// @Summary      Add a utility to a classroom
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        id   path string                              true "Classroom UUID"
// @Param        body body dto.CreateClassroomUtilityRequest  true "Utility details"
// @Success      201 {object} models.ClassroomUtility
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/utilities [post]
func CreateClassroomUtility(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	var req dto.CreateClassroomUtilityRequest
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
	utility := models.ClassroomUtility{
		ClassroomID:  classroom.ID,
		UtilityType:  req.UtilityType,
		Quantity:     req.Quantity,
		IsFunctional: req.IsFunctional,
		Notes:        req.Notes,
		CreatedBy:    userUUID,
	}
	if err := database.DB.Create(&utility).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create utility"})
	}
	return c.Status(201).JSON(utility)
}

// UpdateClassroomUtility godoc
// @Summary      Update a classroom utility
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        id        path string                              true "Classroom UUID"
// @Param        utilityId path string                              true "Utility UUID"
// @Param        body      body dto.UpdateClassroomUtilityRequest   true "Fields to update"
// @Success      200 {object} models.ClassroomUtility
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/utilities/{utilityId} [patch]
func UpdateClassroomUtility(c fiber.Ctx) error {
	classroomID := c.Params("id")
	utilityID := c.Params("utilityId")
	var utility models.ClassroomUtility
	if err := database.DB.First(&utility, "id = ? AND classroom_id = ?", utilityID, classroomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Utility not found"})
	}
	var req dto.UpdateClassroomUtilityRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Quantity != nil {
		utility.Quantity = *req.Quantity
	}
	if req.IsFunctional != nil {
		utility.IsFunctional = *req.IsFunctional
	}
	if req.Notes != nil {
		utility.Notes = *req.Notes
	}
	if err := database.DB.Save(&utility).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update utility"})
	}
	return c.JSON(utility)
}

// DeleteClassroomUtility godoc
// @Summary      Remove a utility from a classroom
// @Tags         Classrooms
// @Produce      json
// @Param        id        path string true "Classroom UUID"
// @Param        utilityId path string true "Utility UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/utilities/{utilityId} [delete]
func DeleteClassroomUtility(c fiber.Ctx) error {
	classroomID := c.Params("id")
	utilityID := c.Params("utilityId")
	result := database.DB.Where("id = ? AND classroom_id = ?", utilityID, classroomID).Delete(&models.ClassroomUtility{})
	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Utility not found"})
	}
	return c.JSON(fiber.Map{"message": "Utility removed"})
}
