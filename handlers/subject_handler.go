package handlers

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateSubject godoc
// @Summary      Create a subject
// @Description  Adds a new subject (e.g. Ballet, Mathematics). Subject names must be unique.
// @Tags         Subjects
// @Accept       json
// @Produce      json
// @Param        body body     dto.SubjectRequest true "Subject details"
// @Success      201 {object} models.Subject
// @Failure      400 {object} fiber.Map
// @Failure      409 {object} fiber.Map "Subject already exists"
// @Security     BearerAuth
// @Router       /subjects [post]
func CreateSubject(c fiber.Ctx) error {
	var req dto.SubjectRequest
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

	subject := models.Subject{Name: req.Name, CreatedBy: userUUID}
	if err := database.DB.Create(&subject).Error; err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return c.Status(409).JSON(fiber.Map{"error": "Subject already exists"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create subject"})
	}
	return c.Status(201).JSON(subject)
}

// GetSubjects godoc
// @Summary      List all subjects
// @Description  Returns all subjects available in the system. Supports search by name.
// @Tags         Subjects
// @Produce      json
// @Param        search query    string false "Search subjects by name"
// @Success      200 {array}  models.Subject
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /subjects [get]
func GetSubjects(c fiber.Ctx) error {
	search := c.Query("search")

	var subjects []models.Subject
	query := database.DB

	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	// Only show active subjects by default
	query = query.Where("status = ?", models.SubjectStatusActive)

	if err := query.Order("name ASC").Find(&subjects).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch subjects"})
	}

	return c.JSON(subjects)
}

// GetSubjectDependencies godoc
// @Summary      Check subject dependencies
// @Description  Check what depends on a subject before deletion. Returns dependency counts and deletion recommendations.
// @Tags         Subjects
// @Produce      json
// @Param        id   path     string true "Subject UUID"
// @Success      200 {object} dto.SubjectDependencies
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /subjects/{id}/dependencies [get]
func GetSubjectDependencies(c fiber.Ctx) error {
	id := c.Params("id")
	subjectUUID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid subject ID"})
	}

	// Check if subject exists
	var subject models.Subject
	if err := database.DB.First(&subject, "id = ?", subjectUUID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Subject not found"})
	}

	// Count active teachers assigned to this subject
	var activeTeachers int64
	database.DB.Model(&models.TeacherSubject{}).
		Where("subject_id = ?", subjectUUID).
		Count(&activeTeachers)

	// Count active classes using this subject
	var activeClasses int64
	database.DB.Model(&models.Class{}).
		Where("subject_id = ? AND status = ?", subjectUUID, models.ClassStatusActive).
		Count(&activeClasses)

	// Count historical records (sessions, enrollments, etc.)
	var historicalSessions int64
	database.DB.Model(&models.ClassSession{}).
		Joins("JOIN classes ON classes.id = class_sessions.class_id").
		Where("classes.subject_id = ?", subjectUUID).
		Count(&historicalSessions)

	var historicalEnrollments int64
	database.DB.Model(&models.Enrollment{}).
		Joins("JOIN classes ON classes.id = enrollments.class_id").
		Where("classes.subject_id = ?", subjectUUID).
		Count(&historicalEnrollments)

	totalHistorical := historicalSessions + historicalEnrollments

	// Determine if it's safe to delete
	canSafeDelete := activeTeachers == 0 && activeClasses == 0
	canDelete := true // Can always force delete with admin rights

	// Build blocking items list
	blockingItems := make([]string, 0)
	if activeTeachers > 0 {
		blockingItems = append(blockingItems, fmt.Sprintf("%d teacher(s) are assigned to this subject", activeTeachers))
	}
	if activeClasses > 0 {
		blockingItems = append(blockingItems, fmt.Sprintf("%d active class(es) are using this subject", activeClasses))
	}
	if totalHistorical > 0 {
		blockingItems = append(blockingItems, fmt.Sprintf("%d historical record(s) reference this subject", totalHistorical))
	}

	// Determine recommended action
	var recommendedAction string
	if canSafeDelete && totalHistorical == 0 {
		recommendedAction = "safe_delete"
	} else if !canSafeDelete {
		recommendedAction = "archive"
	} else {
		recommendedAction = "archive"
	}

	dependencies := dto.SubjectDependencies{
		CanDelete:         canDelete,
		CanSafeDelete:     canSafeDelete,
		ActiveTeachers:    int(activeTeachers),
		ActiveClasses:     int(activeClasses),
		HistoricalRecords: int(totalHistorical),
		BlockingItems:     blockingItems,
		RecommendedAction: recommendedAction,
	}

	return c.JSON(dependencies)
}

// ArchiveSubject godoc
// @Summary      Archive a subject (soft delete)
// @Description  Archives a subject by marking it as ARCHIVED. This is the recommended way to remove subjects with dependencies.
// @Tags         Subjects
// @Produce      json
// @Param        id   path     string true "Subject UUID"
// @Success      200 {object} fiber.Map{message=string,subject=models.Subject}
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /subjects/{id}/archive [patch]
func ArchiveSubject(c fiber.Ctx) error {
	id := c.Params("id")
	subjectUUID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid subject ID"})
	}

	var subject models.Subject
	if err := database.DB.First(&subject, "id = ? AND status != ?", subjectUUID, models.SubjectStatusDeleted).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Subject not found"})
	}

	// Update status to archived
	now := time.Now()
	subject.Status = models.SubjectStatusArchived
	subject.DeletedAt = &now

	if err := database.DB.Save(&subject).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not archive subject"})
	}

	return c.JSON(fiber.Map{
		"message": "Subject archived successfully",
		"subject": subject,
	})
}

// RestoreSubject godoc
// @Summary      Restore an archived subject
// @Description  Restores an archived subject back to active status.
// @Tags         Subjects
// @Produce      json
// @Param        id   path     string true "Subject UUID"
// @Success      200 {object} fiber.Map{message=string,subject=models.Subject}
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /subjects/{id}/restore [patch]
func RestoreSubject(c fiber.Ctx) error {
	id := c.Params("id")
	subjectUUID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid subject ID"})
	}

	var subject models.Subject
	if err := database.DB.First(&subject, "id = ? AND status = ?", subjectUUID, models.SubjectStatusArchived).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Archived subject not found"})
	}

	// Restore to active status
	subject.Status = models.SubjectStatusActive
	subject.DeletedAt = nil

	if err := database.DB.Save(&subject).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not restore subject"})
	}

	return c.JSON(fiber.Map{
		"message": "Subject restored successfully",
		"subject": subject,
	})
}

// ForceDeleteSubject godoc
// @Summary      Force delete a subject (hard delete)
// @Description  Permanently deletes a subject from the database. This will set related foreign keys to NULL or cause constraint violations. Admin only.
// @Tags         Subjects
// @Produce      json
// @Param        id   path     string true "Subject UUID"
// @Success      200 {object} fiber.Map{message=string,affected_records=int}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /subjects/{id}/force [delete]
func ForceDeleteSubject(c fiber.Ctx) error {
	id := c.Params("id")
	subjectUUID, err := uuid.Parse(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid subject ID"})
	}

	var subject models.Subject
	if err := database.DB.First(&subject, "id = ?", subjectUUID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Subject not found"})
	}

	// Start a transaction for safe deletion
	tx := database.DB.Begin()

	// Count affected records before deletion
	var affectedRecords int64 = 0

	// Remove teacher-subject relationships
	var teacherSubjects int64
	tx.Model(&models.TeacherSubject{}).Where("subject_id = ?", subjectUUID).Count(&teacherSubjects)
	affectedRecords += teacherSubjects
	if err := tx.Where("subject_id = ?", subjectUUID).Delete(&models.TeacherSubject{}).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Could not remove teacher assignments"})
	}

	// Set classes subject_id to NULL (preserve classes but remove subject reference)
	var affectedClasses int64
	tx.Model(&models.Class{}).Where("subject_id = ?", subjectUUID).Count(&affectedClasses)
	affectedRecords += affectedClasses
	if err := tx.Model(&models.Class{}).Where("subject_id = ?", subjectUUID).Update("subject_id", nil).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Could not update classes"})
	}

	// Finally delete the subject
	if err := tx.Delete(&subject).Error; err != nil {
		tx.Rollback()
		return c.Status(500).JSON(fiber.Map{"error": "Could not delete subject"})
	}

	// Commit the transaction
	tx.Commit()

	return c.JSON(fiber.Map{
		"message":          "Subject force deleted successfully",
		"affected_records": affectedRecords,
	})
}
