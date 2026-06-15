package handlers

import (
	"math"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetStudentResults lists results with optional filtering.
// GET /api/student-results?student_id=&subject_id=&semester_id=&exam_type=
func GetStudentResults(c fiber.Ctx) error {
	q := database.DB.
		Preload("Student").Preload("Subject").Preload("Semester").
		Where("student_results.deleted_at IS NULL").
		Order("date DESC")

	if studentID := c.Query("student_id"); studentID != "" {
		id, err := uuid.Parse(studentID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid student_id"})
		}
		q = q.Where("student_id = ?", id)
	}
	if subjectID := c.Query("subject_id"); subjectID != "" {
		id, err := uuid.Parse(subjectID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid subject_id"})
		}
		q = q.Where("subject_id = ?", id)
	}
	if semesterID := c.Query("semester_id"); semesterID != "" {
		id, err := uuid.Parse(semesterID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("semester_id = ?", id)
	}
	if examType := c.Query("exam_type"); examType != "" {
		q = q.Where("exam_type = ?", examType)
	}

	var results []models.StudentResult
	if err := q.Find(&results).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch results"})
	}

	resp := make([]dto.StudentResultResponse, len(results))
	for i, r := range results {
		resp[i] = studentResultToResponse(r)
	}
	return c.JSON(fiber.Map{"results": resp, "count": len(resp)})
}

// CreateStudentResult records a new assessment result.
// POST /api/student-results/
func CreateStudentResult(c fiber.Ctx) error {
	var req dto.CreateStudentResultRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.StudentID == uuid.Nil || req.SubjectID == uuid.Nil || req.SemesterID == uuid.Nil {
		return c.Status(400).JSON(fiber.Map{"error": "student_id, subject_id, and semester_id are required"})
	}
	if req.MaxScore <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "max_score must be greater than 0"})
	}
	if req.Score < 0 || req.Score > req.MaxScore {
		return c.Status(400).JSON(fiber.Map{"error": "score must be between 0 and max_score"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	result := models.StudentResult{
		StudentID:  req.StudentID,
		SubjectID:  req.SubjectID,
		SemesterID: req.SemesterID,
		ExamType:   req.ExamType,
		Score:      req.Score,
		MaxScore:   req.MaxScore,
		Date:       req.Date,
		Notes:      req.Notes,
		CreatedBy:  userID,
	}

	if err := database.DB.Create(&result).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create result"})
	}

	database.DB.Preload("Student").Preload("Subject").Preload("Semester").
		First(&result, "id = ?", result.ID)
	return c.Status(201).JSON(studentResultToResponse(result))
}

// UpdateStudentResult performs a partial update.
// PUT /api/student-results/:id
func UpdateStudentResult(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid result ID"})
	}

	var result models.StudentResult
	if err := database.DB.First(&result, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Result not found"})
	}

	var req dto.UpdateStudentResultRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.ExamType != nil {
		result.ExamType = *req.ExamType
	}
	if req.Score != nil {
		result.Score = *req.Score
	}
	if req.MaxScore != nil {
		result.MaxScore = *req.MaxScore
	}
	if req.Date != nil {
		result.Date = *req.Date
	}
	if req.Notes != nil {
		result.Notes = req.Notes
	}

	if result.Score < 0 || result.Score > result.MaxScore {
		return c.Status(400).JSON(fiber.Map{"error": "score must be between 0 and max_score"})
	}

	if err := database.DB.Save(&result).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update result"})
	}

	database.DB.Preload("Student").Preload("Subject").Preload("Semester").
		First(&result, "id = ?", result.ID)
	return c.JSON(studentResultToResponse(result))
}

// DeleteStudentResult soft-deletes a result.
// DELETE /api/student-results/:id
func DeleteStudentResult(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid result ID"})
	}

	res := database.DB.Where("id = ?", id).Delete(&models.StudentResult{})
	if res.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete result"})
	}
	if res.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Result not found"})
	}
	return c.JSON(fiber.Map{"message": "Result deleted"})
}

// GetResultsBySubject returns all results for a subject, optionally filtered by semester.
// GET /api/student-results/subject/:subjectId?semester_id=
func GetResultsBySubject(c fiber.Ctx) error {
	subjectID, err := uuid.Parse(c.Params("subjectId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid subject ID"})
	}

	q := database.DB.
		Preload("Student").Preload("Subject").Preload("Semester").
		Where("subject_id = ? AND student_results.deleted_at IS NULL", subjectID).
		Order("date DESC")

	if semesterID := c.Query("semester_id"); semesterID != "" {
		sid, err := uuid.Parse(semesterID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("semester_id = ?", sid)
	}

	var results []models.StudentResult
	if err := q.Find(&results).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch results"})
	}

	resp := make([]dto.StudentResultResponse, len(results))
	for i, r := range results {
		resp[i] = studentResultToResponse(r)
	}
	return c.JSON(fiber.Map{"results": resp, "count": len(resp)})
}

func studentResultToResponse(r models.StudentResult) dto.StudentResultResponse {
	pct := 0.0
	if r.MaxScore > 0 {
		pct = math.Round((r.Score/r.MaxScore)*1000) / 10
	}
	resp := dto.StudentResultResponse{
		ID:         r.ID,
		StudentID:  r.StudentID,
		SubjectID:  r.SubjectID,
		SemesterID: r.SemesterID,
		ExamType:   r.ExamType,
		Score:      r.Score,
		MaxScore:   r.MaxScore,
		Percentage: pct,
		Date:       r.Date,
		Notes:      r.Notes,
		CreatedBy:  r.CreatedBy,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
	if r.Student != nil {
		resp.StudentName = r.Student.FullName
	}
	if r.Subject != nil {
		resp.SubjectName = r.Subject.Name
	}
	return resp
}
