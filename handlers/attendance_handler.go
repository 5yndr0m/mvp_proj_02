package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

// MarkAttendance godoc
// @Summary      Mark student attendance
// @Description  Records or corrects a student's attendance for a session. Uses upsert logic — calling this again updates an existing record (e.g. correcting ABSENT to PRESENT). The student must be actively enrolled in the class.
// @Tags         Attendance
// @Accept       json
// @Produce      json
// @Param        body body     dto.MarkAttendanceRequest true "Attendance details. Status: PRESENT | ABSENT | LATE"
// @Success      200 {object} models.Attendance
// @Failure      400 {object} fiber.Map "Student not enrolled"
// @Failure      404 {object} fiber.Map "Session not found"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance [post]
func MarkAttendance(c fiber.Ctx) error {
	var req dto.MarkAttendanceRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Verify session exists
	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", req.SessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	// Verify student is enrolled in the class for this session
	var enrollCount int64
	database.DB.Model(&models.Enrollment{}).
		Where("student_id = ? AND class_id = ? AND status = ?",
			req.StudentID, session.ClassID, models.EnrollmentStatusEnrolled).
		Count(&enrollCount)
	if enrollCount == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Student is not enrolled in this class"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	attendance := models.Attendance{
		SessionID: req.SessionID,
		StudentID: req.StudentID,
		Status:    req.Status,
		MarkedBy:  userUUID,
	}

	// Upsert: update if exists, create if not
	err := database.DB.
		Where(models.Attendance{SessionID: req.SessionID, StudentID: req.StudentID}).
		Assign(models.Attendance{Status: req.Status, MarkedBy: userUUID}).
		FirstOrCreate(&attendance).Error

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to mark attendance"})
	}

	return c.JSON(attendance)
}

// GetAttendanceBySession godoc
// @Summary      Get attendance for a session
// @Description  Returns all attendance records for a specific class session.
// @Tags         Attendance
// @Produce      json
// @Param        sessionId path     string true "Session UUID"
// @Success      200 {array}  models.Attendance
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/session/{sessionId} [get]
func GetAttendanceBySession(c fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	var records []models.Attendance

	if err := database.DB.
		Preload("Student").
		Where("session_id = ?", sessionID).
		Find(&records).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch attendance"})
	}

	return c.JSON(records)
}

// GetAttendanceByStudent godoc
// @Summary      Get attendance history for a student
// @Description  Returns a student's attendance records with an optional filter by class or month. Also returns a summary count of PRESENT, ABSENT, and LATE.
// @Tags         Attendance
// @Produce      json
// @Param        studentId path     string true  "Student UUID"
// @Param        class_id  query    string false "Filter by class UUID"
// @Param        month     query    string false "Filter by month (YYYY-MM)"
// @Success      200 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/student/{studentId} [get]
func GetAttendanceByStudent(c fiber.Ctx) error {
	studentID := c.Params("studentId")
	classID := c.Query("class_id")
	month := c.Query("month") // "2026-03"

	query := database.DB.
		Preload("Session.Class").
		Preload("Session.Classroom").
		Where("student_id = ?", studentID)

	if classID != "" {
		query = query.Joins("JOIN class_sessions cs ON cs.id = attendances.session_id").
			Where("cs.class_id = ?", classID)
	}

	if month != "" {
		query = query.Joins("JOIN class_sessions cs2 ON cs2.id = attendances.session_id").
			Where("TO_CHAR(cs2.session_date, 'YYYY-MM') = ?", month)
	}

	var records []models.Attendance
	if err := query.Order("created_at DESC").Find(&records).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch attendance"})
	}

	// Summary counts
	present, absent, late := 0, 0, 0
	for _, r := range records {
		switch r.Status {
		case models.AttendanceStatusPresent:
			present++
		case models.AttendanceStatusAbsent:
			absent++
		case models.AttendanceStatusLate:
			late++
		}
	}

	return c.JSON(fiber.Map{
		"records": records,
		"summary": fiber.Map{
			"present": present,
			"absent":  absent,
			"late":    late,
			"total":   len(records),
		},
	})
}

// GetEnrolledStudentsForSession godoc
// @Summary      Get students for a session with attendance status
// @Description  Returns all enrolled students for a session's class, each annotated with their current attendance status (empty if not yet marked). Used to render the attendance marking UI.
// @Tags         Attendance
// @Produce      json
// @Param        sessionId path     string true "Session UUID"
// @Success      200 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/session/{sessionId}/students [get]
func GetEnrolledStudentsForSession(c fiber.Ctx) error {
	sessionID := c.Params("sessionId")

	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", sessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	// Get enrolled students for this class
	var enrollments []models.Enrollment
	database.DB.Preload("Student").
		Where("class_id = ? AND status = ?", session.ClassID, models.EnrollmentStatusEnrolled).
		Find(&enrollments)

	// Get existing attendance records for this session
	var attendanceRecords []models.Attendance
	database.DB.Where("session_id = ?", sessionID).Find(&attendanceRecords)

	// Map existing records by student ID for quick lookup
	attendanceMap := make(map[uuid.UUID]string)
	for _, a := range attendanceRecords {
		attendanceMap[a.StudentID] = a.Status
	}

	type StudentAttendanceEntry struct {
		StudentID   uuid.UUID `json:"student_id"`
		FullName    string    `json:"fullname"`
		AdmissionNo string    `json:"admission_no"`
		Status      string    `json:"status"` // empty string if not yet marked
	}

	result := make([]StudentAttendanceEntry, 0, len(enrollments))
	for _, enr := range enrollments {
		if enr.Student == nil {
			continue
		}
		status := attendanceMap[enr.StudentID]
		result = append(result, StudentAttendanceEntry{
			StudentID:   enr.StudentID,
			FullName:    enr.Student.FullName,
			AdmissionNo: enr.Student.AdmissionNo,
			Status:      status,
		})
	}

	return c.JSON(fiber.Map{
		"session":  session,
		"students": result,
	})
}

// GetTodayClassesForStaff godoc
// @Summary      Get today's classes for staff attendance marking
// @Description  Returns all classes scheduled for today with enrollment counts and attendance marking status. Used by staff to see which classes need attendance marking.
// @Tags         Attendance
// @Produce      json
// @Success      200 {array}  fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/today/classes [get]
func GetTodayClassesForStaff(c fiber.Ctx) error {
	attendanceService, err := services.NewAttendanceService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize attendance service"})
	}

	classes, err := attendanceService.GetTodayClassesForStaff()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch today's classes"})
	}

	return c.JSON(classes)
}

// GetWeeklyAttendanceForClass godoc
// @Summary      Get weekly attendance summary for a class
// @Description  Returns weekly attendance summary for all students in a specific class. Shows attendance rate, present/absent counts for the week.
// @Tags         Attendance
// @Produce      json
// @Param        classId   path     string true  "Class UUID"
// @Param        week_start query   string true  "Week start date (YYYY-MM-DD, should be Monday)"
// @Success      200 {array}  services.WeeklyAttendanceSummary
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/weekly/class/{classId} [get]
func GetWeeklyAttendanceForClass(c fiber.Ctx) error {
	classID := c.Params("classId")
	weekStart := c.Query("week_start")

	if weekStart == "" {
		return c.Status(400).JSON(fiber.Map{"error": "week_start parameter is required (YYYY-MM-DD)"})
	}

	classUUID, err := uuid.Parse(classID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid class ID"})
	}

	weekStartDate, err := time.Parse("2006-01-02", weekStart)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid week_start format, use YYYY-MM-DD"})
	}

	attendanceService, err := services.NewAttendanceService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize attendance service"})
	}

	summaries, err := attendanceService.GetWeeklyAttendanceForClass(classUUID, weekStartDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch weekly attendance"})
	}

	return c.JSON(summaries)
}

// GetStudentWeeklyAttendance godoc
// @Summary      Get weekly attendance for a student
// @Description  Returns weekly attendance summary for a specific student across all their enrolled classes.
// @Tags         Attendance
// @Produce      json
// @Param        studentId  path     string true  "Student UUID"
// @Param        week_start query    string true  "Week start date (YYYY-MM-DD, should be Monday)"
// @Success      200 {array}  services.WeeklyAttendanceSummary
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/weekly/student/{studentId} [get]
func GetStudentWeeklyAttendance(c fiber.Ctx) error {
	studentID := c.Params("studentId")
	weekStart := c.Query("week_start")

	if weekStart == "" {
		return c.Status(400).JSON(fiber.Map{"error": "week_start parameter is required (YYYY-MM-DD)"})
	}

	studentUUID, err := uuid.Parse(studentID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid student ID"})
	}

	weekStartDate, err := time.Parse("2006-01-02", weekStart)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid week_start format, use YYYY-MM-DD"})
	}

	attendanceService, err := services.NewAttendanceService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize attendance service"})
	}

	summaries, err := attendanceService.GetStudentWeeklyAttendance(studentUUID, weekStartDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch weekly attendance"})
	}

	return c.JSON(summaries)
}

// GetClassAttendanceOverview godoc
// @Summary      Get overall attendance statistics for a class
// @Description  Returns comprehensive attendance statistics for a class including average attendance rate and student distribution by attendance performance.
// @Tags         Attendance
// @Produce      json
// @Param        classId    path     string true  "Class UUID"
// @Param        from_date  query    string true  "Start date for analysis (YYYY-MM-DD)"
// @Param        to_date    query    string true  "End date for analysis (YYYY-MM-DD)"
// @Success      200 {object} services.ClassAttendanceOverview
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/overview/class/{classId} [get]
func GetClassAttendanceOverview(c fiber.Ctx) error {
	classID := c.Params("classId")
	fromDate := c.Query("from_date")
	toDate := c.Query("to_date")

	if fromDate == "" || toDate == "" {
		return c.Status(400).JSON(fiber.Map{"error": "from_date and to_date parameters are required (YYYY-MM-DD)"})
	}

	classUUID, err := uuid.Parse(classID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid class ID"})
	}

	from, err := time.Parse("2006-01-02", fromDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid from_date format, use YYYY-MM-DD"})
	}

	to, err := time.Parse("2006-01-02", toDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid to_date format, use YYYY-MM-DD"})
	}

	attendanceService, err := services.NewAttendanceService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize attendance service"})
	}

	overview, err := attendanceService.GetClassAttendanceOverview(classUUID, from, to)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch class attendance overview"})
	}

	return c.JSON(overview)
}

// GetStudentAttendanceOverall godoc
// @Summary      Get overall attendance statistics for a student
// @Description  Returns comprehensive attendance statistics for a student across all their enrolled classes.
// @Tags         Attendance
// @Produce      json
// @Param        studentId  path     string true  "Student UUID"
// @Param        from_date  query    string true  "Start date for analysis (YYYY-MM-DD)"
// @Param        to_date    query    string true  "End date for analysis (YYYY-MM-DD)"
// @Success      200 {object} services.StudentAttendanceOverall
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/overview/student/{studentId} [get]
func GetStudentAttendanceOverall(c fiber.Ctx) error {
	studentID := c.Params("studentId")
	fromDate := c.Query("from_date")
	toDate := c.Query("to_date")

	if fromDate == "" || toDate == "" {
		return c.Status(400).JSON(fiber.Map{"error": "from_date and to_date parameters are required (YYYY-MM-DD)"})
	}

	studentUUID, err := uuid.Parse(studentID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid student ID"})
	}

	from, err := time.Parse("2006-01-02", fromDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid from_date format, use YYYY-MM-DD"})
	}

	to, err := time.Parse("2006-01-02", toDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid to_date format, use YYYY-MM-DD"})
	}

	attendanceService, err := services.NewAttendanceService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize attendance service"})
	}

	overview, err := attendanceService.GetStudentAttendanceOverall(studentUUID, from, to)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch student attendance overview"})
	}

	return c.JSON(overview)
}

// BulkMarkAttendance godoc
// @Summary      Mark attendance for multiple students at once
// @Description  Allows staff to mark attendance for multiple students in a single session efficiently. Used for quick attendance marking during class.
// @Tags         Attendance
// @Accept       json
// @Produce      json
// @Param        body body     dto.BulkAttendanceRequest true "Bulk attendance details"
// @Success      200 {object} fiber.Map{message=string,marked_count=int,failed_count=int}
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /attendance/bulk [post]
func BulkMarkAttendance(c fiber.Ctx) error {
	var req dto.BulkAttendanceRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Verify session exists
	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", req.SessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	markedCount := 0
	failedCount := 0

	for _, attendanceRecord := range req.Attendance {
		// Verify student is enrolled in the class
		var enrollCount int64
		database.DB.Model(&models.Enrollment{}).
			Where("student_id = ? AND class_id = ? AND status = ?",
				attendanceRecord.StudentID, session.ClassID, models.EnrollmentStatusEnrolled).
			Count(&enrollCount)

		if enrollCount == 0 {
			failedCount++
			continue
		}

		attendance := models.Attendance{
			SessionID: req.SessionID,
			StudentID: attendanceRecord.StudentID,
			Status:    attendanceRecord.Status,
			MarkedBy:  userUUID,
		}

		// Upsert: update if exists, create if not
		err := database.DB.
			Where(models.Attendance{SessionID: req.SessionID, StudentID: attendanceRecord.StudentID}).
			Assign(models.Attendance{Status: attendanceRecord.Status, MarkedBy: userUUID}).
			FirstOrCreate(&attendance).Error

		if err != nil {
			failedCount++
		} else {
			markedCount++
		}
	}

	return c.JSON(fiber.Map{
		"message":      "Bulk attendance marking completed",
		"marked_count": markedCount,
		"failed_count": failedCount,
	})
}
