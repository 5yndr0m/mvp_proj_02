package handlers

import (
	"math"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetLecturerProfile returns an enriched lecturer profile:
// teacher record + allocations (with conducted hours) + open curriculum + recent reports + result summary.
// GET /api/lecturers/:id/profile
func GetLecturerProfile(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	// Allocations
	var allocations []models.LecturerSubjectAllocation
	database.DB.Preload("Subject").Preload("Semester").
		Where("teacher_id = ?", id).
		Find(&allocations)

	allocationResponses := make([]dto.AllocationResponse, len(allocations))
	for i, a := range allocations {
		allocationResponses[i] = buildAllocationResponse(a)
	}

	// Open curriculum items
	var openCurriculum []models.CurriculumItem
	database.DB.
		Joins("JOIN lecturer_subject_allocations ON lecturer_subject_allocations.id = curriculum_items.allocation_id").
		Where("lecturer_subject_allocations.teacher_id = ? AND curriculum_items.is_completed = false AND curriculum_items.deleted_at IS NULL", id).
		Order("curriculum_items.week_number").
		Limit(20).
		Find(&openCurriculum)

	// Recent daily reports
	var reports []models.LectureDailyReport
	database.DB.Preload("Session").Preload("Session.Class").
		Where("teacher_id = ?", id).
		Order("submitted_at DESC").Limit(10).
		Find(&reports)

	reportResponses := make([]dto.DailyReportResponse, len(reports))
	for i, r := range reports {
		reportResponses[i] = buildDailyReportResponse(r)
	}

	return c.JSON(fiber.Map{
		"teacher":           teacher,
		"allocations":       allocationResponses,
		"open_curriculum":   openCurriculum,
		"recent_reports":    reportResponses,
	})
}

// GetLecturerAllocations returns subject allocations for a teacher.
// GET /api/lecturers/:id/allocations?semester_id=
func GetLecturerAllocations(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	q := database.DB.Preload("Subject").Preload("Semester").
		Where("teacher_id = ? AND lecturer_subject_allocations.deleted_at IS NULL", id)

	if semID := c.Query("semester_id"); semID != "" {
		sid, err := uuid.Parse(semID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("semester_id = ?", sid)
	}

	var allocations []models.LecturerSubjectAllocation
	if err := q.Find(&allocations).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch allocations"})
	}

	resp := make([]dto.AllocationResponse, len(allocations))
	for i, a := range allocations {
		resp[i] = buildAllocationResponse(a)
	}
	return c.JSON(resp)
}

// CreateLecturerAllocation assigns a teacher to a subject for a semester.
// POST /api/lecturers/:id/allocations
func CreateLecturerAllocation(c fiber.Ctx) error {
	teacherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	var req dto.CreateAllocationRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Enforce unique (teacher, subject, semester)
	var count int64
	database.DB.Model(&models.LecturerSubjectAllocation{}).
		Where("teacher_id = ? AND subject_id = ? AND semester_id = ? AND deleted_at IS NULL",
			teacherID, req.SubjectID, req.SemesterID).
		Count(&count)
	if count > 0 {
		return c.Status(409).JSON(fiber.Map{"error": "Teacher is already allocated to this subject for the given semester"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	allocation := models.LecturerSubjectAllocation{
		TeacherID:            teacherID,
		SubjectID:            req.SubjectID,
		SemesterID:           req.SemesterID,
		WeeklyHoursAllocated: req.WeeklyHoursAllocated,
		TotalHoursAllocated:  req.TotalHoursAllocated,
		CreatedBy:            userID,
	}

	if err := database.DB.Create(&allocation).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create allocation"})
	}

	database.DB.Preload("Subject").Preload("Semester").First(&allocation, "id = ?", allocation.ID)
	return c.Status(201).JSON(buildAllocationResponse(allocation))
}

// GetLecturerHours returns conducted vs allocated hours per subject for a teacher.
// GET /api/lecturers/:id/hours?semester_id=
func GetLecturerHours(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	q := database.DB.Preload("Subject").Preload("Semester").
		Where("teacher_id = ? AND lecturer_subject_allocations.deleted_at IS NULL", id)

	var semesterName string
	var semesterID *uuid.UUID

	if semID := c.Query("semester_id"); semID != "" {
		sid, err := uuid.Parse(semID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("semester_id = ?", sid)
		semesterID = &sid
	}

	var allocations []models.LecturerSubjectAllocation
	q.Find(&allocations)

	entries := make([]dto.LecturerHoursEntry, 0, len(allocations))
	var totalAllocated, totalConducted float64

	for _, a := range allocations {
		conducted := computeConductedHours(id, a.SubjectID)
		subjectName := ""
		if a.Subject != nil {
			subjectName = a.Subject.Name
		}
		if a.Semester != nil {
			semesterName = a.Semester.Name
		}

		pct := 0.0
		if a.TotalHoursAllocated > 0 {
			pct = math.Round((conducted/a.TotalHoursAllocated)*1000) / 10
		}

		entries = append(entries, dto.LecturerHoursEntry{
			SubjectID:   a.SubjectID,
			SubjectName: subjectName,
			Allocated:   a.TotalHoursAllocated,
			Conducted:   conducted,
			Remaining:   math.Max(0, a.TotalHoursAllocated-conducted),
			PercentDone: pct,
		})

		totalAllocated += a.TotalHoursAllocated
		totalConducted += conducted
	}

	return c.JSON(dto.LecturerHoursResponse{
		TeacherID:      id,
		TeacherName:    teacher.FullName,
		SemesterID:     semesterID,
		SemesterName:   semesterName,
		Subjects:       entries,
		TotalAllocated: totalAllocated,
		TotalConducted: totalConducted,
	})
}

// GetLecturerEffectiveness returns average student results per subject per exam type.
// GET /api/lecturers/:id/effectiveness?semester_id=
func GetLecturerEffectiveness(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid teacher ID"})
	}

	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Teacher not found"})
	}

	// Get subject IDs this teacher is allocated to
	q := database.DB.Model(&models.LecturerSubjectAllocation{}).
		Where("teacher_id = ? AND deleted_at IS NULL", id)
	if semID := c.Query("semester_id"); semID != "" {
		sid, err := uuid.Parse(semID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		q = q.Where("semester_id = ?", sid)
	}

	var allocs []models.LecturerSubjectAllocation
	q.Find(&allocs)

	subjectIDs := make([]uuid.UUID, 0, len(allocs))
	subjectNames := make(map[uuid.UUID]string)
	for _, a := range allocs {
		subjectIDs = append(subjectIDs, a.SubjectID)
		if a.Subject != nil {
			subjectNames[a.SubjectID] = a.Subject.Name
		}
	}

	if len(subjectIDs) == 0 {
		return c.JSON(dto.LecturerEffectivenessResponse{
			TeacherID:   id,
			TeacherName: teacher.FullName,
			Results:     []dto.LecturerEffectivenessEntry{},
		})
	}

	// Aggregate results grouped by subject + exam type
	type resultRow struct {
		SubjectID uuid.UUID
		ExamType  string
		AvgScore  float64
		MaxScore  float64
		Count     int64
	}

	var rows []resultRow
	database.DB.Model(&models.StudentResult{}).
		Select("subject_id, exam_type, AVG(score) as avg_score, AVG(max_score) as max_score, COUNT(*) as count").
		Where("subject_id IN ? AND deleted_at IS NULL", subjectIDs).
		Group("subject_id, exam_type").
		Scan(&rows)

	// Load subject names for ones we don't have yet
	missingIDs := make([]uuid.UUID, 0)
	for _, r := range rows {
		if _, ok := subjectNames[r.SubjectID]; !ok {
			missingIDs = append(missingIDs, r.SubjectID)
		}
	}
	if len(missingIDs) > 0 {
		var subjects []models.Subject
		database.DB.Where("id IN ?", missingIDs).Find(&subjects)
		for _, s := range subjects {
			subjectNames[s.ID] = s.Name
		}
	}

	entries := make([]dto.LecturerEffectivenessEntry, 0, len(rows))
	for _, r := range rows {
		pct := 0.0
		if r.MaxScore > 0 {
			pct = math.Round((r.AvgScore/r.MaxScore)*1000) / 10
		}
		entries = append(entries, dto.LecturerEffectivenessEntry{
			SubjectID:   r.SubjectID,
			SubjectName: subjectNames[r.SubjectID],
			ExamType:    r.ExamType,
			AvgScore:    math.Round(r.AvgScore*100) / 100,
			MaxScore:    math.Round(r.MaxScore*100) / 100,
			AvgPercent:  pct,
			Count:       int(r.Count),
		})
	}

	return c.JSON(dto.LecturerEffectivenessResponse{
		TeacherID:   id,
		TeacherName: teacher.FullName,
		Results:     entries,
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func buildAllocationResponse(a models.LecturerSubjectAllocation) dto.AllocationResponse {
	r := dto.AllocationResponse{
		ID:                   a.ID,
		TeacherID:            a.TeacherID,
		SubjectID:            a.SubjectID,
		SemesterID:           a.SemesterID,
		WeeklyHoursAllocated: a.WeeklyHoursAllocated,
		TotalHoursAllocated:  a.TotalHoursAllocated,
		ConductedHours:       computeConductedHours(a.TeacherID, a.SubjectID),
		CreatedAt:            a.CreatedAt,
		UpdatedAt:            a.UpdatedAt,
	}
	if a.Subject != nil {
		r.SubjectName = a.Subject.Name
	}
	if a.Semester != nil {
		r.SemesterName = a.Semester.Name
	}
	return r
}

// computeConductedHours sums the duration (in hours) of all COMPLETED sessions
// for a given teacher. SubjectID is accepted for future subject-level filtering.
func computeConductedHours(teacherID, subjectID uuid.UUID) float64 {
	var result struct{ Hours float64 }
	database.DB.Raw(`
		SELECT COALESCE(SUM(
			EXTRACT(EPOCH FROM (TO_TIMESTAMP(cs.end_time, 'HH24:MI') - TO_TIMESTAMP(cs.start_time, 'HH24:MI'))) / 3600
		), 0) AS hours
		FROM class_sessions cs
		JOIN classes c ON c.id = cs.class_id
		WHERE c.teacher_id = ?
		AND cs.status = 'COMPLETED'
		AND cs.deleted_at IS NULL
	`, teacherID).Scan(&result)
	_ = subjectID // reserved for subject-level breakdown when class→subject mapping is added
	return math.Round(result.Hours*100) / 100
}

func buildDailyReportResponse(r models.LectureDailyReport) dto.DailyReportResponse {
	resp := dto.DailyReportResponse{
		ID:            r.ID,
		TeacherID:     r.TeacherID,
		SessionID:     r.SessionID,
		TopicsCovered: r.TopicsCovered,
		Notes:         r.Notes,
		SubmittedAt:   r.SubmittedAt,
		CreatedBy:     r.CreatedBy,
		CreatedAt:     r.CreatedAt,
	}
	if r.Teacher != nil {
		resp.TeacherName = r.Teacher.FullName
	}
	if r.Session != nil {
		d := r.Session.SessionDate.Format("2006-01-02")
		resp.SessionDate = &d
		if r.Session.Class != nil {
			resp.ClassName = r.Session.Class.Name
		}
	}
	return resp
}

