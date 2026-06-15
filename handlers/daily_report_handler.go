package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetDailyReports returns daily reports for a teacher.
// GET /api/lecturers/:id/daily-reports?from=&to=&session_id=
func GetDailyReports(c fiber.Ctx) error {
	teacherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	q := database.DB.
		Preload("Session").Preload("Session.Class").Preload("Teacher").
		Where("teacher_id = ?", teacherID).
		Order("submitted_at DESC")

	if from := c.Query("from"); from != "" {
		t, err := time.Parse("2006-01-02", from)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid from date"})
		}
		q = q.Where("submitted_at >= ?", t)
	}
	if to := c.Query("to"); to != "" {
		t, err := time.Parse("2006-01-02", to)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid to date"})
		}
		q = q.Where("submitted_at <= ?", t.Add(24*time.Hour))
	}
	if sessionID := c.Query("session_id"); sessionID != "" {
		sid, err := uuid.Parse(sessionID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid session_id"})
		}
		q = q.Where("session_id = ?", sid)
	}

	var reports []models.LectureDailyReport
	if err := q.Find(&reports).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}

	resp := make([]dto.DailyReportResponse, len(reports))
	for i, r := range reports {
		resp[i] = buildDailyReportResponse(r)
	}
	return c.JSON(fiber.Map{"reports": resp, "count": len(resp)})
}

// CreateDailyReport submits a new daily lecture report.
// POST /api/daily-reports/
func CreateDailyReport(c fiber.Ctx) error {
	var req dto.CreateDailyReportRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.TeacherID == uuid.Nil || req.TopicsCovered == "" {
		return c.Status(400).JSON(fiber.Map{"error": "teacher_id and topics_covered are required"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	report := models.LectureDailyReport{
		TeacherID:     req.TeacherID,
		SessionID:     req.SessionID,
		TopicsCovered: req.TopicsCovered,
		Notes:         req.Notes,
		SubmittedAt:   time.Now(),
		CreatedBy:     userID,
	}

	if err := database.DB.Create(&report).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create report"})
	}

	database.DB.Preload("Teacher").Preload("Session").Preload("Session.Class").
		First(&report, "id = ?", report.ID)
	return c.Status(201).JSON(buildDailyReportResponse(report))
}

// GetDailyReportByID returns a single report by ID.
// GET /api/daily-reports/:id
func GetDailyReportByID(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid report ID"})
	}

	var report models.LectureDailyReport
	if err := database.DB.
		Preload("Teacher").Preload("Session").Preload("Session.Class").
		First(&report, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
	}

	return c.JSON(buildDailyReportResponse(report))
}
