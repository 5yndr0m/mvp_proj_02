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

// RegisterStudent godoc
// @Summary      Register a new student
// @Description  Creates a new student admission record. AuthorizedBy is the staff member who signed off on the admission form — this can differ from the user creating the record. AdmissionFeePaid tracks whether the one-time fee was collected.
// @Tags         Students
// @Accept       json
// @Produce      json
// @Param        body body     dto.StudentRegisterRequest true "Student and guardian details"
// @Success      201 {object} models.Student
// @Failure      400 {object} fiber.Map "Validation error or invalid date format"
// @Failure      409 {object} fiber.Map "Admission number already exists"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /students [post]
func RegisterStudent(c fiber.Ctx) error {
	var req dto.StudentRegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Check for duplicate admission number
	var existing models.Student
	if err := database.DB.Where("admission_no = ?", req.AdmissionNo).First(&existing).Error; err == nil {
		return c.Status(409).JSON(fiber.Map{"error": "Admission number already exists"})
	}

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date_of_birth format, use YYYY-MM-DD"})
	}

	regDate := time.Now()
	if req.RegistrationDate != "" {
		regDate, err = time.Parse("2006-01-02", req.RegistrationDate)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid registration_date format, use YYYY-MM-DD"})
		}
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	student := models.Student{
		AdmissionNo:             req.AdmissionNo,
		FullName:                req.FullName,
		NICNo:                   req.NICNo,
		Occupation:              req.Occupation,
		Gender:                  req.Gender,
		DateOfBirth:             dob,
		Address:                 req.Address,
		HomeContact:             req.HomeContact,
		GuardianName:            req.GuardianName,
		GuardianContact:         req.GuardianContact,
		GuardianEmail:           req.GuardianEmail,
		GuardianEmailConsent:    req.GuardianEmailConsent,
		GuardianWhatsAppConsent: req.GuardianWhatsAppConsent,
		AdmissionFeePaid:        req.AdmissionFeePaid,
		AuthorizedBy:            req.AuthorizedBy, // from DTO, not forced to be creator
		RegistrationDate:        regDate,
		CreatedBy:               userUUID,
	}

	if err := database.DB.Create(&student).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not register student"})
	}

	return c.Status(201).JSON(student)
}

// GetStudents godoc
// @Summary      List students
// @Description  Returns all students. Supports partial search by fullname or admission number via the 'search' query param.
// @Tags         Students
// @Produce      json
// @Param        search query    string false "Partial match on fullname or admission_no"
// @Success      200 {array}  models.Student
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /students [get]
func GetStudents(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit > 200 {
		limit = 200
	}

	query := database.DB.Model(&models.Student{})
	if search := c.Query("search"); search != "" {
		like := "%" + search + "%"
		query = query.Where("full_name ILIKE ? OR admission_no ILIKE ?", like, like)
	}

	var total int64
	query.Count(&total)

	var students []models.Student
	if err := query.Order("full_name ASC").Limit(limit).Offset(offset).Find(&students).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch students"})
	}

	return c.JSON(fiber.Map{"students": students, "total": total, "limit": limit, "offset": offset})
}

// GetStudentByID godoc
// @Summary      Get a student by ID
// @Description  Returns a student's full profile and their active class enrollments.
// @Tags         Students
// @Produce      json
// @Param        id  path     string true "Student UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /students/{id} [get]
func GetStudentByID(c fiber.Ctx) error {
	id := c.Params("id")
	var student models.Student
	if err := database.DB.First(&student, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found"})
	}

	var enrollments []models.Enrollment
	database.DB.Preload("Class.Teacher").Preload("Class.Subject").
		Where("student_id = ?", id).Find(&enrollments)

	return c.JSON(fiber.Map{
		"student":     student,
		"enrollments": enrollments,
	})
}

// UpdateStudent godoc
// @Summary      Update student details
// @Description  Updates a student's personal and guardian contact details. Admission number and date of birth cannot be changed.
// @Tags         Students
// @Accept       json
// @Produce      json
// @Param        id   path     string                  true "Student UUID"
// @Param        body body     dto.UpdateStudentRequest true "Updated student details"
// @Success      200 {object} models.Student
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /students/{id} [put]
func UpdateStudent(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateStudentRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found"})
	}

	student.FullName = req.FullName
	student.NICNo = req.NICNo
	student.Occupation = req.Occupation
	student.Address = req.Address
	student.HomeContact = req.HomeContact
	student.GuardianName = req.GuardianName
	student.GuardianContact = req.GuardianContact
	student.GuardianEmail = req.GuardianEmail
	student.GuardianEmailConsent = req.GuardianEmailConsent
	student.GuardianWhatsAppConsent = req.GuardianWhatsAppConsent

	if err := database.DB.Save(&student).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update student"})
	}

	return c.JSON(student)
}

// UpdateAdmissionFee godoc
// @Summary      Update admission fee status
// @Description  Updates a student's admission fee payment status and related details. Used for managing admission fee payments separately from monthly fees.
// @Tags         Students
// @Accept       json
// @Produce      json
// @Param        id   path     string true "Student UUID"
// @Param        body body     dto.UpdateAdmissionFeeRequest true "Admission fee update details"
// @Success      200 {object} models.Student
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /students/{id}/admission-fee [patch]
func UpdateAdmissionFee(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateAdmissionFeeRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found"})
	}

	student.AdmissionFeePaid = req.AdmissionFeePaid
	if req.AdmissionFeeAmount != nil {
		student.AdmissionFeeAmount = req.AdmissionFeeAmount
	}
	if req.PaymentMethod != nil {
		student.AdmissionFeePaymentMethod = req.PaymentMethod
	}
	if req.Notes != nil {
		student.AdmissionFeeNotes = req.Notes
	}

	if err := database.DB.Save(&student).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update admission fee status"})
	}

	return c.JSON(student)
}
