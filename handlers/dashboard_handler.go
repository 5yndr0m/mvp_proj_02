package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetDashboard godoc
// @Summary      Get dashboard data
// @Description  Single endpoint that returns everything needed for the main dashboard: today's sessions, classroom occupancy status, full weekly schedule, current month financial summary, last 20 audit log entries, and total counts for students, teachers, and active classes.
// @Tags         Dashboard
// @Produce      json
// @Success      200 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /dashboard [get]
func GetDashboard(c fiber.Ctx) error {
	today := time.Now()
	todayStr := today.Format("2006-01-02")
	currentMonth := today.Format("2006-01")
	dayOfWeek := int(today.Weekday())

	// Today's sessions (actual session instances)
	var todaySessions []models.ClassSession
	database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date = ?", todayStr).
		Find(&todaySessions)

	// If no sessions found for today, check for recurring schedules for this day
	var scheduleForToday []models.ClassSchedule
	if len(todaySessions) == 0 {
		database.DB.
			Preload("Class.Teacher").
			Preload("Class.Subject").
			Preload("Classroom").
			Where("day_of_week = ?", dayOfWeek).
			Find(&scheduleForToday)
	}

	// Convert schedules to session-like structure if no sessions exist
	type TodayClass struct {
		ID         string            `json:"id"`
		StartTime  string            `json:"start_time"`
		EndTime    string            `json:"end_time"`
		Class      *models.Class     `json:"class,omitempty"`
		Classroom  *models.Classroom `json:"classroom,omitempty"`
		IsSchedule bool              `json:"is_schedule"` // Flag to indicate this is from schedule, not session
	}

	var todayClasses []TodayClass

	// Add actual sessions first
	for _, session := range todaySessions {
		todayClasses = append(todayClasses, TodayClass{
			ID:         session.ID.String(),
			StartTime:  session.StartTime,
			EndTime:    session.EndTime,
			Class:      session.Class,
			Classroom:  session.Classroom,
			IsSchedule: false,
		})
	}

	// Add schedule-based classes if no sessions exist
	for _, schedule := range scheduleForToday {
		todayClasses = append(todayClasses, TodayClass{
			ID:         schedule.ID.String(),
			StartTime:  schedule.StartTime,
			EndTime:    schedule.EndTime,
			Class:      schedule.Class,
			Classroom:  schedule.Classroom,
			IsSchedule: true,
		})
	}

	// Classroom availability right now
	// Returns all usable rooms, each annotated with whether they are currently
	// occupied based on active sessions at this moment.
	var allUsableRooms []models.Classroom
	database.DB.Where("is_usable = ?", true).Find(&allUsableRooms)

	now := today
	type ClassroomStatus struct {
		models.Classroom
		IsOccupied    bool   `json:"is_occupied"`
		OccupiedBy    string `json:"occupied_by,omitempty"`    // Class name if occupied
		OccupiedUntil string `json:"occupied_until,omitempty"` // end_time if occupied
	}

	classroomStatuses := make([]ClassroomStatus, 0, len(allUsableRooms))
	currentTime := now.Format("15:04")

	for _, room := range allUsableRooms {
		status := ClassroomStatus{Classroom: room}

		// Check 1: Direct session for today
		var activeSession models.ClassSession
		sessionErr := database.DB.Preload("Class").
			Where("classroom_id = ? AND session_date = ? AND start_time <= ? AND end_time > ?",
				room.ID, todayStr, currentTime, currentTime).
			First(&activeSession).Error

		// Check 2: Recurring schedule for this day of week
		var activeSchedule models.ClassSchedule
		scheduleErr := database.DB.Preload("Class").
			Where("classroom_id = ? AND day_of_week = ? AND start_time <= ? AND end_time > ?",
				room.ID, dayOfWeek, currentTime, currentTime).
			First(&activeSchedule).Error

		// Room is occupied if either check finds a conflict
		if sessionErr == nil {
			// Occupied by direct session
			status.IsOccupied = true
			if activeSession.Class != nil {
				status.OccupiedBy = activeSession.Class.Name
			}
			status.OccupiedUntil = activeSession.EndTime
		} else if scheduleErr == nil {
			// Occupied by recurring schedule
			status.IsOccupied = true
			if activeSchedule.Class != nil {
				status.OccupiedBy = activeSchedule.Class.Name + " (scheduled)"
			}
			status.OccupiedUntil = activeSchedule.EndTime
		}

		classroomStatuses = append(classroomStatuses, status)
	}

	// Weekly schedule grouped by day
	var allSchedules []models.ClassSchedule
	database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Find(&allSchedules)

	weeklySchedule := map[string][]models.ClassSchedule{
		"Sunday": {}, "Monday": {}, "Tuesday": {}, "Wednesday": {},
		"Thursday": {}, "Friday": {}, "Saturday": {},
	}
	dayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	for _, s := range allSchedules {
		if s.DayOfWeek >= 0 && s.DayOfWeek <= 6 {
			day := dayNames[s.DayOfWeek]
			weeklySchedule[day] = append(weeklySchedule[day], s)
		}
	}

	// Financial summary for current month
	var totalCollected, totalTeacherPayouts, totalStaffCommissions, totalExpenses float64
	var pendingCount int64
	var pendingAmount float64

	database.DB.Model(&models.StudentPaymentRecord{}).
		Where("TO_CHAR(payment_date, 'YYYY-MM') = ?", currentMonth).
		Select("COALESCE(SUM(amount), 0)").Scan(&totalCollected)

	database.DB.Model(&models.TeacherPayoutRecord{}).
		Where("TO_CHAR(payout_date, 'YYYY-MM') = ?", currentMonth).
		Select("COALESCE(SUM(amount), 0)").Scan(&totalTeacherPayouts)

	database.DB.Model(&models.StaffCommissionRecord{}).
		Where("TO_CHAR(commission_date, 'YYYY-MM') = ?", currentMonth).
		Select("COALESCE(SUM(amount), 0)").Scan(&totalStaffCommissions)

	database.DB.Model(&models.ExpenseRecord{}).
		Where("TO_CHAR(expense_date, 'YYYY-MM') = ?", currentMonth).
		Select("COALESCE(SUM(amount), 0)").Scan(&totalExpenses)

	// Note: No pending payments concept in manual cash recording system
	pendingCount = 0
	pendingAmount = 0

	financialSummary := fiber.Map{
		"month":                   currentMonth,
		"total_collected":         totalCollected,
		"total_teacher_payouts":   totalTeacherPayouts,
		"total_staff_commissions": totalStaffCommissions,
		"total_expenses":          totalExpenses,
		"net_income":              totalCollected - totalTeacherPayouts - totalStaffCommissions - totalExpenses,
		"pending_invoices": fiber.Map{
			"count":  pendingCount,
			"amount": pendingAmount,
		},
	}

	// Latest audit log entries — mapped to the shape the frontend AuditLog type expects
	var rawAuditLogs []models.SystemAuditLog
	database.DB.
		Preload("User").
		Order("created_at DESC").
		Limit(8).
		Find(&rawAuditLogs)

	type AuditLogResponse struct {
		ID          string `json:"id"`
		Action      string `json:"action"`
		EntityType  string `json:"entity_type"`
		EntityID    string `json:"entity_id"`
		PerformedBy string `json:"performed_by"`
		Description string `json:"description"`
		IPAddress   string `json:"ip_address"`
		CreatedAt   string `json:"created_at"`
	}

	recentAuditLogs := make([]AuditLogResponse, 0, len(rawAuditLogs))
	for _, l := range rawAuditLogs {
		performedBy := l.UserID.String()
		if l.User != nil {
			performedBy = l.User.UserName
		}
		recentAuditLogs = append(recentAuditLogs, AuditLogResponse{
			ID:          l.ID.String(),
			Action:      l.ActionType,
			EntityType:  l.TableAffected,
			EntityID:    l.RecordID.String(),
			PerformedBy: performedBy,
			Description: l.Description,
			IPAddress:   l.IPAddress,
			CreatedAt:   l.CreatedAt.Format(time.RFC3339),
		})
	}

	// Quick counts
	var totalStudents, totalTeachers, totalActiveClasses int64
	database.DB.Model(&models.Student{}).Count(&totalStudents)
	database.DB.Model(&models.Teacher{}).Count(&totalTeachers)
	database.DB.Model(&models.Class{}).Where("status = ?", models.ClassStatusActive).Count(&totalActiveClasses)

	return c.JSON(fiber.Map{
		"today":             todayStr,
		"today_sessions":    todayClasses,
		"classroom_status":  classroomStatuses,
		"weekly_schedule":   weeklySchedule,
		"financial_summary": financialSummary,
		"recent_audit_logs": recentAuditLogs,
		"counts": fiber.Map{
			"students":       totalStudents,
			"teachers":       totalTeachers,
			"active_classes": totalActiveClasses,
		},
		"has_actual_sessions":       len(todaySessions) > 0,
		"session_generation_needed": len(todaySessions) == 0 && len(scheduleForToday) > 0,
	})
}

// SearchStudents godoc
// @Summary      Quick search students
// @Description  Searches students by name, admission number, or contact number. Minimum 2 characters. Returns up to 20 results.
// @Tags         Dashboard
// @Produce      json
// @Param        q query    string true "Search term (min 2 chars)"
// @Success      200 {object} fiber.Map{results=[]models.Student,count=int}
// @Failure      400 {object} fiber.Map "Query too short"
// @Security     BearerAuth
// @Router       /search/students [get]
func SearchStudents(c fiber.Ctx) error {
	q := c.Query("q")
	if len(q) < 2 {
		return c.Status(400).JSON(fiber.Map{"error": "Search query must be at least 2 characters"})
	}

	like := "%" + q + "%"
	var students []models.Student
	database.DB.
		Where("full_name ILIKE ? OR admission_no ILIKE ? OR contact_number ILIKE ?", like, like, like).
		Order("full_name ASC").
		Limit(20).
		Find(&students)

	return c.JSON(fiber.Map{
		"results": students,
		"count":   len(students),
	})
}

// SearchTeachers godoc
// @Summary      Quick search teachers
// @Description  Searches teachers by name or contact number. Minimum 2 characters. Returns up to 20 results with linked subjects.
// @Tags         Dashboard
// @Produce      json
// @Param        q query    string true "Search term (min 2 chars)"
// @Success      200 {object} fiber.Map{results=[]models.Teacher,count=int}
// @Failure      400 {object} fiber.Map "Query too short"
// @Security     BearerAuth
// @Router       /search/teachers [get]
func SearchTeachers(c fiber.Ctx) error {
	q := c.Query("q")
	if len(q) < 2 {
		return c.Status(400).JSON(fiber.Map{"error": "Search query must be at least 2 characters"})
	}

	like := "%" + q + "%"
	var teachers []models.Teacher
	database.DB.
		Where("full_name ILIKE ? OR contact_number ILIKE ?", like, like).
		Order("full_name ASC").
		Limit(20).
		Find(&teachers)

	// Attach subjects
	type TeacherResult struct {
		models.Teacher
		Subjects []models.Subject `json:"subjects"`
	}

	result := make([]TeacherResult, 0, len(teachers))
	for _, t := range teachers {
		var teacherSubjects []models.TeacherSubject
		database.DB.Preload("Subject").Where("teacher_id = ?", t.ID).Find(&teacherSubjects)
		subjects := make([]models.Subject, 0)
		for _, ts := range teacherSubjects {
			if ts.Subject != nil {
				subjects = append(subjects, *ts.Subject)
			}
		}
		result = append(result, TeacherResult{Teacher: t, Subjects: subjects})
	}

	return c.JSON(fiber.Map{
		"results": result,
		"count":   len(result),
	})
}
