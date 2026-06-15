package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// EnrollStudent godoc
// @Summary      Enroll a student in a class
// @Description  Links a student to a class. Prevents duplicate active enrollments. The class must be ACTIVE.
// @Tags         Enrollments
// @Accept       json
// @Produce      json
// @Param        body body     dto.EnrollmentRequest true "Student and class IDs"
// @Success      201 {object} models.Enrollment
// @Failure      400 {object} fiber.Map "Inactive class"
// @Failure      404 {object} fiber.Map "Student or class not found"
// @Failure      409 {object} fiber.Map "Already enrolled"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments [post]
func EnrollStudent(c fiber.Ctx) error {
	var req dto.EnrollmentRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Verify student exists
	var student models.Student
	if err := database.DB.First(&student, "id = ?", req.StudentID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found"})
	}

	// Verify class exists and is active
	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}
	if class.Status != models.ClassStatusActive {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot enroll in an inactive class"})
	}

	// Prevent duplicate active enrollment
	var count int64
	database.DB.Model(&models.Enrollment{}).
		Where("student_id = ? AND class_id = ? AND status = ?",
			req.StudentID, req.ClassID, models.EnrollmentStatusEnrolled).
		Count(&count)
	if count > 0 {
		return c.Status(409).JSON(fiber.Map{"error": "Student is already enrolled in this class"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	enrollment := models.Enrollment{
		StudentID: req.StudentID,
		ClassID:   req.ClassID,
		Status:    models.EnrollmentStatusEnrolled,
		CreatedBy: userUUID,
	}

	if err := database.DB.Create(&enrollment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to enroll student"})
	}

	// Note: Fee records are now manually created by staff through the finance interface
	// No automatic fee generation on enrollment since we moved to manual cash recording

	database.DB.Preload("Student").Preload("Class.Teacher").Preload("Class.Subject").
		First(&enrollment, "id = ?", enrollment.ID)
	return c.Status(201).JSON(enrollment)
}

// DropEnrollment godoc
// @Summary      Drop a student from a class
// @Description  Marks an enrollment as DROPPED. The student will no longer appear in attendance sheets for this class.
// @Tags         Enrollments
// @Produce      json
// @Param        id  path     string true "Enrollment UUID"
// @Success      200 {object} fiber.Map{message=string,id=string}
// @Failure      400 {object} fiber.Map "Already dropped"
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/{id}/drop [patch]
func DropEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment
	if err := database.DB.First(&enrollment, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Enrollment not found"})
	}

	if enrollment.Status == models.EnrollmentStatusDropped {
		return c.Status(400).JSON(fiber.Map{"error": "Enrollment is already dropped"})
	}

	enrollment.Status = models.EnrollmentStatusDropped
	if err := database.DB.Save(&enrollment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update enrollment"})
	}

	return c.JSON(fiber.Map{"message": "Enrollment dropped", "id": enrollment.ID})
}

// GetStudentEnrollments godoc
// @Summary      Get enrollments for a student
// @Description  Returns all class enrollments for a specific student, including class, teacher, and subject details.
// @Tags         Enrollments
// @Produce      json
// @Param        studentId path     string true "Student UUID"
// @Success      200 {array}  models.Enrollment
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/student/{studentId} [get]
func GetStudentEnrollments(c fiber.Ctx) error {
	studentID := c.Params("studentId")
	var enrollments []models.Enrollment

	if err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Where("student_id = ?", studentID).
		Find(&enrollments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch enrollments"})
	}

	return c.JSON(enrollments)
}

// ReactivateEnrollment godoc
// @Summary      Reactivate a dropped enrollment
// @Description  Marks a dropped enrollment as ENROLLED again. Used when students return to a class or when dropping was done in error.
// @Tags         Enrollments
// @Produce      json
// @Param        id  path     string true "Enrollment UUID"
// @Success      200 {object} fiber.Map{message=string,enrollment=models.Enrollment}
// @Failure      400 {object} fiber.Map "Already enrolled"
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/{id}/reactivate [patch]
func ReactivateEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment
	if err := database.DB.Preload("Class").First(&enrollment, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Enrollment not found"})
	}

	if enrollment.Status == models.EnrollmentStatusEnrolled {
		return c.Status(400).JSON(fiber.Map{"error": "Enrollment is already active"})
	}

	// Verify class is still active
	if enrollment.Class != nil && enrollment.Class.Status != models.ClassStatusActive {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot reactivate enrollment for an inactive class"})
	}

	enrollment.Status = models.EnrollmentStatusEnrolled
	if err := database.DB.Save(&enrollment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not reactivate enrollment"})
	}

	// Reload with relationships
	database.DB.Preload("Student").Preload("Class.Teacher").Preload("Class.Subject").
		First(&enrollment, "id = ?", enrollment.ID)

	return c.JSON(fiber.Map{
		"message":    "Enrollment reactivated successfully",
		"enrollment": enrollment,
	})
}

// CompleteEnrollment godoc
// @Summary      Mark enrollment as completed
// @Description  Marks an enrollment as COMPLETED. Used for students who have finished the course or moved to next grade. This preserves historical data while removing them from active attendance.
// @Tags         Enrollments
// @Produce      json
// @Param        id  path     string true "Enrollment UUID"
// @Success      200 {object} fiber.Map{message=string}
// @Failure      400 {object} fiber.Map "Already completed"
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/{id}/complete [patch]
func CompleteEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment
	if err := database.DB.First(&enrollment, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Enrollment not found"})
	}

	if enrollment.Status == models.EnrollmentStatusCompleted {
		return c.Status(400).JSON(fiber.Map{"error": "Enrollment is already completed"})
	}

	enrollment.Status = models.EnrollmentStatusCompleted
	if err := database.DB.Save(&enrollment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not complete enrollment"})
	}

	return c.JSON(fiber.Map{
		"message": "Enrollment marked as completed",
		"id":      enrollment.ID,
	})
}

// BulkCompleteEnrollments godoc
// @Summary      Complete multiple enrollments at once
// @Description  Marks multiple enrollments as COMPLETED in one operation. Used for grade transitions or course completions.
// @Tags         Enrollments
// @Accept       json
// @Produce      json
// @Param        body body     dto.BulkEnrollmentActionRequest true "List of enrollment IDs to complete"
// @Success      200 {object} fiber.Map{message=string,completed_count=int,failed_count=int}
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/bulk/complete [patch]
func BulkCompleteEnrollments(c fiber.Ctx) error {
	var req dto.BulkEnrollmentActionRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	completedCount := 0
	failedCount := 0

	for _, enrollmentID := range req.EnrollmentIDs {
		var enrollment models.Enrollment
		if err := database.DB.First(&enrollment, "id = ?", enrollmentID).Error; err != nil {
			failedCount++
			continue
		}

		if enrollment.Status == models.EnrollmentStatusCompleted {
			completedCount++ // Already completed counts as success
			continue
		}

		enrollment.Status = models.EnrollmentStatusCompleted
		if err := database.DB.Save(&enrollment).Error; err != nil {
			failedCount++
		} else {
			completedCount++
		}
	}

	return c.JSON(fiber.Map{
		"message":         "Bulk enrollment completion finished",
		"completed_count": completedCount,
		"failed_count":    failedCount,
	})
}

// GetStudentsNeedingGradeTransition godoc
// @Summary      Get students who may need grade transition
// @Description  Returns students whose enrollment is older than specified months and might need to move to next grade or complete the course.
// @Tags         Enrollments
// @Produce      json
// @Param        months_enrolled query    int false "Minimum months enrolled (default: 12)"
// @Param        class_id        query    string false "Filter by specific class"
// @Success      200 {array}  fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/grade-transition-candidates [get]
func GetStudentsNeedingGradeTransition(c fiber.Ctx) error {
	monthsThreshold := 12 // Default to 12 months
	if monthsStr := c.Query("months_enrolled"); monthsStr != "" {
		if months, err := strconv.Atoi(monthsStr); err == nil && months > 0 {
			monthsThreshold = months
		}
	}

	classIDFilter := c.Query("class_id")

	query := database.DB.
		Preload("Student").
		Preload("Class.Subject").
		Preload("Class.Teacher").
		Where("status = ? AND created_at <= ?",
			models.EnrollmentStatusEnrolled,
			time.Now().AddDate(0, -monthsThreshold, 0))

	if classIDFilter != "" {
		query = query.Where("class_id = ?", classIDFilter)
	}

	var enrollments []models.Enrollment
	if err := query.Find(&enrollments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch enrollment data"})
	}

	var candidates []map[string]interface{}
	for _, enrollment := range enrollments {
		monthsEnrolled := int(time.Since(enrollment.CreatedAt).Hours() / 24 / 30)

		candidates = append(candidates, map[string]interface{}{
			"enrollment_id":   enrollment.ID,
			"student_name":    enrollment.Student.FullName,
			"admission_no":    enrollment.Student.AdmissionNo,
			"class_name":      enrollment.Class.Subject.Name,
			"teacher_name":    enrollment.Class.Teacher.FullName,
			"enrolled_date":   enrollment.CreatedAt.Format("2006-01-02"),
			"months_enrolled": monthsEnrolled,
			"student_age":     time.Since(enrollment.Student.DateOfBirth).Hours() / 24 / 365,
		})
	}

	return c.JSON(candidates)
}

// GetClassEnrollments godoc
// @Summary      Get enrollments for a class
// @Description  Returns all active (ENROLLED status) students in a specific class.
// @Tags         Enrollments
// @Produce      json
// @Param        classId path     string true "Class UUID"
// @Success      200 {array}  models.Enrollment
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /enrollments/class/{classId} [get]
func GetClassEnrollments(c fiber.Ctx) error {
	classID := c.Params("classId")
	var enrollments []models.Enrollment

	if err := database.DB.
		Preload("Student").
		Where("class_id = ? AND status = ?", classID, models.EnrollmentStatusEnrolled).
		Find(&enrollments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch enrollments"})
	}

	return c.JSON(enrollments)
}
