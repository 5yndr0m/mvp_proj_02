package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateTeacher godoc
// @Summary      Add a new teacher
// @Description  Creates a teacher record and links them to one or more subjects in a single transaction. PayoutPercentage is set per-class, not here.
// @Tags         Teachers
// @Accept       json
// @Produce      json
// @Param        body body     dto.TeacherRequest true "Teacher details and subject IDs"
// @Success      201 {object} models.Teacher
// @Failure      400 {object} fiber.Map "Validation error or invalid subject ID"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers [post]
func CreateTeacher(c fiber.Ctx) error {
	var req dto.TeacherRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	teacher := models.Teacher{
		FullName:      req.FullName,
		ContactNumber: req.ContactNumber,
		Email:         req.Email,
		Status:        models.TeacherStatusActive,
		// PayoutPercentage is NOT set here — it lives on each Class
		CreatedBy: userUUID,
	}

	tx := database.DB.Begin()

	if err := tx.Create(&teacher).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Could not create teacher"})
	}

	// Verify each subject exists and link it
	for _, subjectID := range req.SubjectIDs {
		var subject models.Subject
		if err := tx.First(&subject, "id = ?", subjectID).Error; err != nil {
			tx.Rollback()
			return c.Status(400).JSON(fiber.Map{"error": "Subject not found: " + subjectID.String()})
		}
		ts := models.TeacherSubject{
			TeacherID: teacher.ID,
			SubjectID: subjectID,
		}
		if err := tx.Create(&ts).Error; err != nil {
			tx.Rollback()
			return c.Status(500).JSON(fiber.Map{"error": "Could not link subject to teacher"})
		}
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Transaction failed"})
	}

	// Reload teacher with subjects for the response
	database.DB.Preload("CreatedByUser").First(&teacher, "id = ?", teacher.ID)
	return c.Status(201).JSON(teacher)
}

// GetTeachers godoc
// @Summary      List all teachers
// @Description  Returns all teachers with their linked subjects. Supports search by name, contact, or email.
// @Tags         Teachers
// @Produce      json
// @Param        search query string false "Search term for name, contact, or email"
// @Success      200 {array}  models.Teacher
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers [get]
func GetTeachers(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit > 200 {
		limit = 200
	}

	query := database.DB.Model(&models.Teacher{}).Preload("CreatedByUser")

	search := strings.TrimSpace(c.Query("search"))
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("full_name ILIKE ? OR contact_number ILIKE ? OR email ILIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	if c.Query("active_only") == "true" {
		query = query.Where("status = ?", models.TeacherStatusActive)
	}

	var total int64
	query.Count(&total)

	var teachers []models.Teacher
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&teachers).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch teachers"})
	}

	// Attach subjects to each teacher via TeacherSubject join
	type TeacherWithSubjects struct {
		models.Teacher
		Subjects []models.Subject `json:"subjects"`
	}

	result := make([]TeacherWithSubjects, 0, len(teachers))
	for _, t := range teachers {
		var teacherSubjects []models.TeacherSubject
		database.DB.Preload("Subject").Where("teacher_id = ?", t.ID).Find(&teacherSubjects)

		subjects := make([]models.Subject, 0, len(teacherSubjects))
		for _, ts := range teacherSubjects {
			if ts.Subject != nil {
				subjects = append(subjects, *ts.Subject)
			}
		}
		result = append(result, TeacherWithSubjects{Teacher: t, Subjects: subjects})
	}

	return c.JSON(fiber.Map{"teachers": result, "total": total, "limit": limit, "offset": offset})
}

// GetTeacherByID godoc
// @Summary      Get a teacher by ID
// @Description  Returns a teacher's details, their subjects, and the classes they conduct.
// @Tags         Teachers
// @Produce      json
// @Param        id  path     string true "Teacher UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers/{id} [get]
func GetTeacherByID(c fiber.Ctx) error {
	id := c.Params("id")
	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	var teacherSubjects []models.TeacherSubject
	database.DB.Preload("Subject").Where("teacher_id = ?", id).Find(&teacherSubjects)

	subjects := make([]models.Subject, 0, len(teacherSubjects))
	for _, ts := range teacherSubjects {
		if ts.Subject != nil {
			subjects = append(subjects, *ts.Subject)
		}
	}

	var classes []models.Class
	database.DB.Preload("Subject").Where("teacher_id = ?", id).Find(&classes)

	return c.JSON(fiber.Map{
		"teacher":  teacher,
		"subjects": subjects,
		"classes":  classes,
	})
}

// UpdateTeacher godoc
// @Summary      Update teacher details
// @Description  Updates a teacher's name and contact number.
// @Tags         Teachers
// @Accept       json
// @Produce      json
// @Param        id   path     string                  true "Teacher UUID"
// @Param        body body     dto.UpdateTeacherRequest true "Updated teacher details"
// @Success      200 {object} models.Teacher
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers/{id} [put]
func UpdateTeacher(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateTeacherRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	teacher.FullName = req.FullName
	teacher.ContactNumber = req.ContactNumber
	teacher.Email = req.Email

	if err := database.DB.Save(&teacher).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update teacher"})
	}

	return c.JSON(teacher)
}

// ToggleTeacherStatus godoc
// @Summary      Toggle teacher status
// @Description  Switches a teacher between ACTIVE and INACTIVE status.
// @Tags         Teachers
// @Produce      json
// @Param        id   path     string true "Teacher UUID"
// @Success      200 {object} fiber.Map{message=string,id=string,status=string}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers/{id}/toggle [patch]
func ToggleTeacherStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var teacher models.Teacher

	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	if teacher.Status == models.TeacherStatusActive {
		teacher.Status = models.TeacherStatusInactive
	} else {
		teacher.Status = models.TeacherStatusActive
	}

	if err := database.DB.Save(&teacher).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update teacher status"})
	}

	return c.JSON(fiber.Map{
		"message": "Teacher status updated",
		"id":      teacher.ID,
		"status":  teacher.Status,
	})
}

// UpdateTeacherSubjects godoc
// @Summary      Update teacher subject assignments
// @Description  Updates the subjects assigned to a teacher by replacing all current assignments.
// @Tags         Teachers
// @Accept       json
// @Produce      json
// @Param        id   path     string                    true "Teacher UUID"
// @Param        body body     dto.UpdateSubjectsRequest true "Subject IDs to assign"
// @Success      200 {object} fiber.Map{message=string,subjects=[]models.Subject}
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /teachers/{id}/subjects [put]
func UpdateTeacherSubjects(c fiber.Ctx) error {
	id := c.Params("id")
	teacherUUID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	var req dto.UpdateSubjectsRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Check if teacher exists
	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", teacherUUID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	tx := database.DB.Begin()

	// Remove all existing subject assignments
	if err := tx.Where("teacher_id = ?", teacherUUID).Delete(&models.TeacherSubject{}).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Could not clear existing subject assignments"})
	}

	// Verify each subject exists and create new assignments
	var assignedSubjects []models.Subject
	for _, subjectID := range req.SubjectIDs {
		var subject models.Subject
		if err := tx.First(&subject, "id = ? AND status = ?", subjectID, models.SubjectStatusActive).Error; err != nil {
			tx.Rollback()
			return c.Status(400).JSON(fiber.Map{"error": "Subject not found or inactive: " + subjectID.String()})
		}

		ts := models.TeacherSubject{
			TeacherID: teacherUUID,
			SubjectID: subjectID,
		}
		if err := tx.Create(&ts).Error; err != nil {
			tx.Rollback()
			return c.Status(500).JSON(fiber.Map{"error": "Could not assign subject to teacher"})
		}

		assignedSubjects = append(assignedSubjects, subject)
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Transaction failed"})
	}

	return c.JSON(fiber.Map{
		"message":  "Teacher subjects updated successfully",
		"subjects": assignedSubjects,
	})
}
