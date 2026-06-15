package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateClass godoc
// @Summary      Create a class
// @Description  Creates a new class for a teacher and subject. PayoutPercentage is the agreed percentage the teacher receives from collected fees for this class.
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        body body     dto.ClassRequest true "Class details"
// @Success      201 {object} models.Class
// @Failure      400 {object} fiber.Map "Validation error"
// @Failure      404 {object} fiber.Map "Teacher or subject not found"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classes [post]
func CreateClass(c fiber.Ctx) error {
	var req dto.ClassRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Verify teacher exists and is active
	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", req.TeacherID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}
	if teacher.Status != models.TeacherStatusActive {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot create a class for an inactive teacher"})
	}

	// Verify subject exists
	var subject models.Subject
	if err := database.DB.First(&subject, "id = ?", req.SubjectID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Subject not found"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	class := models.Class{
		Name:             req.Name,
		BaseMonthlyFee:   req.BaseMonthlyFee,
		PayoutPercentage: req.PayoutPercentage,
		TeacherID:        req.TeacherID,
		SubjectID:        req.SubjectID,
		Status:           models.ClassStatusActive,
		CreatedBy:        userUUID,
	}

	if err := database.DB.Create(&class).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create class"})
	}

	if err := database.DB.Preload("Teacher").Preload("Subject").First(&class, "id = ?", class.ID).Error; err != nil {
		return c.Status(201).JSON(fiber.Map{"id": class.ID, "message": "Class created"})
	}
	return c.Status(201).JSON(class)
}

// GetClasses godoc
// @Summary      List all classes
// @Description  Returns all classes with their teacher and subject details. Supports search by class name.
// @Tags         Classes
// @Produce      json
// @Param        search query    string false "Search classes by name"
// @Success      200 {array}  models.Class
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classes [get]
func GetClasses(c fiber.Ctx) error {
	search := c.Query("search")

	var classes []models.Class
	query := database.DB.Preload("Teacher").Preload("Subject")

	if search != "" {
		query = query.Joins("LEFT JOIN teachers ON classes.teacher_id = teachers.id").
			Joins("LEFT JOIN subjects ON classes.subject_id = subjects.id").
			Where("classes.name ILIKE ? OR teachers.full_name ILIKE ? OR subjects.name ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Find(&classes).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch classes"})
	}
	return c.JSON(classes)
}

// GetClassByID godoc
// @Summary      Get a class by ID
// @Description  Returns class details including teacher, subject, and current enrolled student count.
// @Tags         Classes
// @Produce      json
// @Param        id  path     string true "Class UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classes/{id} [get]
func GetClassByID(c fiber.Ctx) error {
	id := c.Params("id")
	var class models.Class
	if err := database.DB.Preload("Teacher").Preload("Subject").First(&class, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}

	// Also return enrolled student count
	var enrolledCount int64
	database.DB.Model(&models.Enrollment{}).
		Where("class_id = ? AND status = ?", id, models.EnrollmentStatusEnrolled).
		Count(&enrolledCount)

	return c.JSON(fiber.Map{
		"class":          class,
		"enrolled_count": enrolledCount,
	})
}

// UpdateClass godoc
// @Summary      Update a class
// @Description  Updates class name, fees, payout percentage, teacher, or subject.
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        id   path     string           true "Class UUID"
// @Param        body body     dto.ClassRequest true "Updated class details"
// @Success      200 {object} models.Class
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classes/{id} [put]
func UpdateClass(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.ClassRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var class models.Class
	if err := database.DB.First(&class, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}

	class.Name = req.Name
	class.BaseMonthlyFee = req.BaseMonthlyFee
	class.PayoutPercentage = req.PayoutPercentage
	class.TeacherID = req.TeacherID
	class.SubjectID = req.SubjectID

	if err := database.DB.Save(&class).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update class"})
	}

	return c.JSON(class)
}

// ToggleClassStatus godoc
// @Summary      Toggle class status
// @Description  Switches a class between ACTIVE and INACTIVE. Inactive classes cannot accept new enrollments.
// @Tags         Classes
// @Produce      json
// @Param        id  path     string true "Class UUID"
// @Success      200 {object} fiber.Map{message=string,id=string,status=string}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classes/{id}/status [patch]
func ToggleClassStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var class models.Class
	if err := database.DB.First(&class, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}

	if class.Status == models.ClassStatusActive {
		class.Status = models.ClassStatusInactive
	} else {
		class.Status = models.ClassStatusActive
	}

	if err := database.DB.Save(&class).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update class status"})
	}

	return c.JSON(fiber.Map{"message": "Class status updated", "id": class.ID, "status": class.Status})
}
