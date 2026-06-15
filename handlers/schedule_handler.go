package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateSchedule godoc
// @Summary      Create a recurring class schedule
// @Description  Sets up a weekly recurring schedule for a class (e.g. every Monday 09:00–11:00 in Classroom 1). Runs conflict checks for both the classroom and the teacher before saving.
// @Tags         Schedules
// @Accept       json
// @Produce      json
// @Param        body body     dto.ScheduleRequest true "Schedule details. DayOfWeek: 0=Sunday, 1=Monday ... 6=Saturday"
// @Success      201 {object} models.ClassSchedule
// @Failure      400 {object} fiber.Map "Validation error or unusable classroom"
// @Failure      404 {object} fiber.Map "Class or classroom not found"
// @Failure      409 {object} fiber.Map "Classroom or teacher conflict"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /schedules [post]
func CreateSchedule(c fiber.Ctx) error {
	var req dto.ScheduleRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}
	if class.Status != models.ClassStatusActive {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot create a schedule for an inactive class"})
	}

	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", req.ClassroomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	if !classroom.IsUsable {
		return c.Status(400).JSON(fiber.Map{"error": "Classroom is not usable"})
	}

	if req.EndTime <= req.StartTime {
		return c.Status(400).JSON(fiber.Map{"error": "end_time must be after start_time"})
	}

	conflictMsg, hasConflict := services.CheckScheduleConflict(
		req.ClassID,
		req.ClassroomID,
		class.TeacherID,
		req.DayOfWeek,
		req.StartTime,
		req.EndTime,
	)
	if hasConflict {
		return c.Status(409).JSON(fiber.Map{"error": conflictMsg})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	schedule := models.ClassSchedule{
		ClassID:     req.ClassID,
		ClassroomID: req.ClassroomID,
		DayOfWeek:   req.DayOfWeek,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		CreatedBy:   userUUID,
	}

	if err := database.DB.Create(&schedule).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create schedule"})
	}

	database.DB.Preload("Class").Preload("Classroom").First(&schedule, "id = ?", schedule.ID)
	return c.Status(201).JSON(schedule)
}

// GetSchedulesByClass godoc
// @Summary      Get schedules for a class
// @Description  Returns all recurring weekly schedules for a specific class.
// @Tags         Schedules
// @Produce      json
// @Param        classId path     string true "Class UUID"
// @Success      200 {array}  models.ClassSchedule
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /schedules/class/{classId} [get]
func GetSchedulesByClass(c fiber.Ctx) error {
	classID := c.Params("classId")
	var schedules []models.ClassSchedule
	if err := database.DB.Preload("Classroom").Where("class_id = ?", classID).Find(&schedules).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch schedules"})
	}
	return c.JSON(schedules)
}

// GetWeeklySchedule godoc
// @Summary      Get full weekly schedule
// @Description  Returns all class schedules grouped by day of week (sunday through saturday). Used by the dashboard weekly view.
// @Tags         Schedules
// @Produce      json
// @Success      200 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /schedules/weekly [get]
func GetWeeklySchedule(c fiber.Ctx) error {
	var schedules []models.ClassSchedule
	if err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Find(&schedules).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch weekly schedule"})
	}

	// Group by day_of_week (0=Sunday ... 6=Saturday)
	days := map[int]interface{}{0: nil, 1: nil, 2: nil, 3: nil, 4: nil, 5: nil, 6: nil}
	grouped := make(map[int][]models.ClassSchedule)
	for _, s := range schedules {
		grouped[s.DayOfWeek] = append(grouped[s.DayOfWeek], s)
	}
	_ = days

	return c.JSON(fiber.Map{
		"sunday":    grouped[0],
		"monday":    grouped[1],
		"tuesday":   grouped[2],
		"wednesday": grouped[3],
		"thursday":  grouped[4],
		"friday":    grouped[5],
		"saturday":  grouped[6],
	})
}

// UpdateSchedule godoc
// @Summary      Update a recurring class schedule
// @Description  Updates an existing weekly schedule entry. Runs conflict checks before saving.
// @Tags         Schedules
// @Accept       json
// @Produce      json
// @Param        id   path     string true "Schedule UUID"
// @Param        body body     dto.ScheduleRequest true "Updated schedule details"
// @Success      200 {object} models.ClassSchedule
// @Failure      400 {object} fiber.Map "Validation error"
// @Failure      404 {object} fiber.Map "Schedule not found"
// @Failure      409 {object} fiber.Map "Classroom or teacher conflict"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /schedules/{id} [put]
func UpdateSchedule(c fiber.Ctx) error {
	scheduleID := c.Params("id")

	var req dto.ScheduleRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var schedule models.ClassSchedule
	if err := database.DB.First(&schedule, "id = ?", scheduleID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Schedule not found"})
	}

	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}

	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", req.ClassroomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	if !classroom.IsUsable {
		return c.Status(400).JSON(fiber.Map{"error": "Classroom is not usable"})
	}

	if req.EndTime <= req.StartTime {
		return c.Status(400).JSON(fiber.Map{"error": "end_time must be after start_time"})
	}

	// Check conflicts but exclude the current schedule being updated
	conflictMsg, hasConflict := services.CheckScheduleConflictExcluding(
		req.ClassID,
		req.ClassroomID,
		class.TeacherID,
		req.DayOfWeek,
		req.StartTime,
		req.EndTime,
		schedule.ID,
	)
	if hasConflict {
		return c.Status(409).JSON(fiber.Map{"error": conflictMsg})
	}

	schedule.ClassID = req.ClassID
	schedule.ClassroomID = req.ClassroomID
	schedule.DayOfWeek = req.DayOfWeek
	schedule.StartTime = req.StartTime
	schedule.EndTime = req.EndTime

	if err := database.DB.Save(&schedule).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update schedule"})
	}

	database.DB.Preload("Class").Preload("Classroom").First(&schedule, "id = ?", schedule.ID)
	return c.JSON(schedule)
}

// DeleteSchedule godoc
// @Summary      Delete a recurring class schedule
// @Description  Removes a weekly schedule entry. Does not affect existing class sessions.
// @Tags         Schedules
// @Param        id path     string true "Schedule UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map "Schedule not found"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /schedules/{id} [delete]
func DeleteSchedule(c fiber.Ctx) error {
	scheduleID := c.Params("id")

	var schedule models.ClassSchedule
	if err := database.DB.First(&schedule, "id = ?", scheduleID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Schedule not found"})
	}

	if err := database.DB.Delete(&schedule).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete schedule"})
	}

	return c.JSON(fiber.Map{"message": "Schedule deleted successfully", "id": scheduleID})
}
