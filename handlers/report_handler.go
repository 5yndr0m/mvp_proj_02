package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetAttendanceReport produces a per-session attendance breakdown for a date range.
// Optional filters: class_id, student_id.
// Add ?format=csv to receive the report as a downloadable CSV file.
// GET /api/reports/attendance?from=YYYY-MM-DD&to=YYYY-MM-DD&class_id=&student_id=&format=json|csv
func GetAttendanceReport(c fiber.Ctx) error {
	fromStr := c.Query("from")
	toStr := c.Query("to")
	if fromStr == "" || toStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "from and to query params are required (YYYY-MM-DD)"})
	}

	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid from date"})
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid to date"})
	}
	to = to.Add(24*time.Hour - time.Second) // include the full end day

	// Load sessions in range
	q := database.DB.
		Preload("Class.Teacher").
		Where("session_date BETWEEN ? AND ? AND deleted_at IS NULL AND status != ?", from, to, models.SessionStatusCancelled)

	var classID *uuid.UUID
	if cid := c.Query("class_id"); cid != "" {
		id, err := uuid.Parse(cid)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid class_id"})
		}
		q = q.Where("class_id = ?", id)
		classID = &id
	}

	if sid := c.Query("student_id"); sid != "" {
		// Only include sessions where this student has an attendance record
		q = q.Joins("JOIN attendances a ON a.session_id = class_sessions.id").
			Where("a.student_id = ?", sid)
	}

	var sessions []models.ClassSession
	q.Order("session_date, start_time").Find(&sessions)

	// Build per-session stats
	rows := make([]dto.AttendanceReportSession, 0, len(sessions))
	var totPresent, totAbsent, totLate, totMarked int

	for _, s := range sessions {
		type countRow struct {
			Status string
			Cnt    int
		}
		var counts []countRow
		database.DB.Raw(`
			SELECT status, COUNT(*) as cnt
			FROM attendances
			WHERE session_id = ? AND deleted_at IS NULL
			GROUP BY status
		`, s.ID).Scan(&counts)

		present, absent, late := 0, 0, 0
		for _, r := range counts {
			switch r.Status {
			case "PRESENT":
				present = r.Cnt
			case "ABSENT":
				absent = r.Cnt
			case "LATE":
				late = r.Cnt
			}
		}
		total := present + absent + late
		rate := 0.0
		if total > 0 {
			rate = math.Round(float64(present+late)/float64(total)*1000) / 10
		}

		teacherName := ""
		className := ""
		if s.Class != nil {
			className = s.Class.Name
			if s.Class.Teacher != nil {
				teacherName = s.Class.Teacher.FullName
			}
		}

		rows = append(rows, dto.AttendanceReportSession{
			SessionID:   s.ID,
			SessionDate: s.SessionDate.Format("2006-01-02"),
			StartTime:   s.StartTime,
			EndTime:     s.EndTime,
			ClassID:     s.ClassID,
			ClassName:   className,
			TeacherName: teacherName,
			Present:     present,
			Absent:      absent,
			Late:        late,
			Total:       total,
			Rate:        rate,
		})

		totPresent += present
		totAbsent += absent
		totLate += late
		totMarked += total
	}

	avgRate := 0.0
	if totMarked > 0 {
		avgRate = math.Round(float64(totPresent+totLate)/float64(totMarked)*1000) / 10
	}

	summary := dto.AttendanceReportSummary{
		TotalSessions: len(rows),
		TotalPresent:  totPresent,
		TotalAbsent:   totAbsent,
		TotalLate:     totLate,
		TotalMarked:   totMarked,
		AvgRate:       avgRate,
	}

	// CSV export
	if c.Query("format") == "csv" {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"Date", "Class", "Teacher", "Start", "End", "Present", "Absent", "Late", "Total", "Rate%"})
		for _, r := range rows {
			_ = w.Write([]string{
				r.SessionDate, r.ClassName, r.TeacherName,
				r.StartTime, r.EndTime,
				strconv.Itoa(r.Present), strconv.Itoa(r.Absent), strconv.Itoa(r.Late),
				strconv.Itoa(r.Total), fmt.Sprintf("%.1f", r.Rate),
			})
		}
		w.Flush()
		fname := fmt.Sprintf("attendance-%s-to-%s.csv", fromStr, toStr)
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
		return c.Send(buf.Bytes())
	}

	return c.JSON(dto.AttendanceReportResponse{
		From:     fromStr,
		To:       toStr,
		ClassID:  classID,
		Sessions: rows,
		Summary:  summary,
	})
}

// GetClassPerformanceReport aggregates StudentResult records by subject + exam type.
// GET /api/reports/class-performance?semester_id=&subject_id=
func GetClassPerformanceReport(c fiber.Ctx) error {
	type resultRow struct {
		SubjectID uuid.UUID
		ExamType  string
		AvgScore  float64
		MaxScore  float64
		Count     int64
		PassCount int64
	}

	q := database.DB.Model(&models.StudentResult{}).
		Select(`subject_id, exam_type,
			AVG(score) as avg_score,
			AVG(max_score) as max_score,
			COUNT(*) as count,
			SUM(CASE WHEN max_score > 0 AND (score/max_score) >= 0.5 THEN 1 ELSE 0 END) as pass_count`).
		Where("student_results.deleted_at IS NULL").
		Group("subject_id, exam_type").
		Order("subject_id, exam_type")

	if sid := c.Query("semester_id"); sid != "" {
		id, err := uuid.Parse(sid)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		// Join through lecturer_subject_allocations to filter by semester
		q = q.Joins(`JOIN lecturer_subject_allocations lsa ON lsa.subject_id = student_results.subject_id
			AND lsa.semester_id = ? AND lsa.deleted_at IS NULL`, id)
	}
	if subj := c.Query("subject_id"); subj != "" {
		id, err := uuid.Parse(subj)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid subject_id"})
		}
		q = q.Where("student_results.subject_id = ?", id)
	}

	var rows []resultRow
	q.Scan(&rows)

	// Gather unique subject IDs to load names
	subjectIDs := make([]uuid.UUID, 0)
	seen := map[uuid.UUID]bool{}
	for _, r := range rows {
		if !seen[r.SubjectID] {
			subjectIDs = append(subjectIDs, r.SubjectID)
			seen[r.SubjectID] = true
		}
	}
	subjectNames := map[uuid.UUID]string{}
	if len(subjectIDs) > 0 {
		var subjects []models.Subject
		database.DB.Where("id IN ?", subjectIDs).Find(&subjects)
		for _, s := range subjects {
			subjectNames[s.ID] = s.Name
		}
	}

	entries := make([]dto.ClassPerformanceEntry, 0, len(rows))
	for _, r := range rows {
		avgPct := 0.0
		passRate := 0.0
		if r.MaxScore > 0 {
			avgPct = math.Round((r.AvgScore/r.MaxScore)*1000) / 10
		}
		if r.Count > 0 {
			passRate = math.Round(float64(r.PassCount)/float64(r.Count)*1000) / 10
		}
		entries = append(entries, dto.ClassPerformanceEntry{
			SubjectID:   r.SubjectID,
			SubjectName: subjectNames[r.SubjectID],
			ExamType:    r.ExamType,
			AvgScore:    math.Round(r.AvgScore*100) / 100,
			MaxScore:    math.Round(r.MaxScore*100) / 100,
			AvgPercent:  avgPct,
			PassRate:    passRate,
			Count:       int(r.Count),
		})
	}

	// Optionally resolve semester name
	semName := ""
	var semID *uuid.UUID
	if sid := c.Query("semester_id"); sid != "" {
		id, _ := uuid.Parse(sid)
		semID = &id
		var sem models.Semester
		if err := database.DB.First(&sem, "id = ?", id).Error; err == nil {
			semName = sem.Name
		}
	}

	return c.JSON(dto.ClassPerformanceResponse{
		SemesterID:   semID,
		SemesterName: semName,
		Entries:      entries,
	})
}

// GetLecturerSummaryReport returns all teachers with hours completion % and effectiveness.
// GET /api/reports/lecturer-summary?semester_id=
func GetLecturerSummaryReport(c fiber.Ctx) error {
	type allocRow struct {
		TeacherID       uuid.UUID
		AllocCount      int
		TotalAllocated  float64
		SemesterName    string
	}

	allocQ := database.DB.Model(&models.LecturerSubjectAllocation{}).
		Select("teacher_id, COUNT(*) as alloc_count, SUM(total_hours_allocated) as total_allocated").
		Where("deleted_at IS NULL").
		Group("teacher_id")

	var semesterName string
	var semID *uuid.UUID
	if sid := c.Query("semester_id"); sid != "" {
		id, err := uuid.Parse(sid)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid semester_id"})
		}
		allocQ = allocQ.Where("semester_id = ?", id)
		semID = &id
		var sem models.Semester
		if err := database.DB.First(&sem, "id = ?", id).Error; err == nil {
			semesterName = sem.Name
		}
	}

	var allocRows []struct {
		TeacherID      uuid.UUID
		AllocCount     int
		TotalAllocated float64
	}
	allocQ.Scan(&allocRows)

	// Map teacher IDs
	teacherIDs := make([]uuid.UUID, 0, len(allocRows))
	allocByTeacher := map[uuid.UUID]struct {
		Count     int
		Allocated float64
	}{}
	for _, r := range allocRows {
		teacherIDs = append(teacherIDs, r.TeacherID)
		allocByTeacher[r.TeacherID] = struct {
			Count     int
			Allocated float64
		}{r.AllocCount, r.TotalAllocated}
	}

	// Load teachers
	var teachers []models.Teacher
	if len(teacherIDs) > 0 {
		database.DB.Where("id IN ?", teacherIDs).Find(&teachers)
	}

	// Report counts per teacher
	type reportCountRow struct {
		TeacherID uuid.UUID
		Cnt       int64
	}
	var reportCounts []reportCountRow
	if len(teacherIDs) > 0 {
		database.DB.Model(&models.LectureDailyReport{}).
			Select("teacher_id, COUNT(*) as cnt").
			Where("teacher_id IN ?", teacherIDs).
			Group("teacher_id").
			Scan(&reportCounts)
	}
	reportByTeacher := map[uuid.UUID]int{}
	for _, r := range reportCounts {
		reportByTeacher[r.TeacherID] = int(r.Cnt)
	}

	// Effectiveness (avg percent across all subjects) per teacher via allocations
	type effRow struct {
		TeacherID   uuid.UUID
		AvgEffPct   float64
	}
	var effRows []effRow
	if len(teacherIDs) > 0 {
		database.DB.Raw(`
			SELECT lsa.teacher_id,
				AVG(CASE WHEN sr.max_score > 0 THEN (sr.score / sr.max_score * 100) ELSE NULL END) as avg_eff_pct
			FROM lecturer_subject_allocations lsa
			JOIN student_results sr ON sr.subject_id = lsa.subject_id AND sr.deleted_at IS NULL
			WHERE lsa.teacher_id IN ? AND lsa.deleted_at IS NULL
			GROUP BY lsa.teacher_id
		`, teacherIDs).Scan(&effRows)
	}
	effByTeacher := map[uuid.UUID]float64{}
	for _, r := range effRows {
		effByTeacher[r.TeacherID] = math.Round(r.AvgEffPct*10) / 10
	}

	entries := make([]dto.LecturerSummaryEntry, 0, len(teachers))
	for _, t := range teachers {
		alloc := allocByTeacher[t.ID]
		conducted := computeConductedHours(t.ID, uuid.Nil)
		pct := 0.0
		if alloc.Allocated > 0 {
			pct = math.Round(conducted/alloc.Allocated*1000) / 10
		}
		entries = append(entries, dto.LecturerSummaryEntry{
			TeacherID:         t.ID,
			TeacherName:       t.FullName,
			AllocatedSubjects: alloc.Count,
			TotalAllocated:    alloc.Allocated,
			TotalConducted:    conducted,
			HoursPercent:      pct,
			ReportCount:       reportByTeacher[t.ID],
			AvgEffectiveness:  effByTeacher[t.ID],
		})
	}

	return c.JSON(dto.LecturerSummaryResponse{
		SemesterID:   semID,
		SemesterName: semesterName,
		Entries:      entries,
	})
}

// GetStudentProgressReport returns a full academic profile for one student.
// GET /api/reports/student-progress/:studentId
func GetStudentProgressReport(c fiber.Ctx) error {
	studentID, err := uuid.Parse(c.Params("studentId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid student ID"})
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", studentID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found"})
	}

	// Enrollments
	var enrollments []models.Enrollment
	database.DB.Preload("Class").Where("student_id = ?", studentID).Find(&enrollments)

	enrollEntries := make([]dto.StudentEnrollmentEntry, 0, len(enrollments))
	for _, e := range enrollments {
		className := ""
		if e.Class != nil {
			className = e.Class.Name
		}
		enrollEntries = append(enrollEntries, dto.StudentEnrollmentEntry{
			EnrollmentID: e.ID,
			ClassID:      e.ClassID,
			ClassName:    className,
			Status:       e.Status,
			EnrolledAt:   e.CreatedAt,
		})
	}

	// Results — grouped by subject + exam type (reuse effectiveness entry shape)
	type resultRow struct {
		SubjectID uuid.UUID
		ExamType  string
		AvgScore  float64
		MaxScore  float64
		Count     int64
	}
	var resultRows []resultRow
	database.DB.Model(&models.StudentResult{}).
		Select("subject_id, exam_type, AVG(score) as avg_score, AVG(max_score) as max_score, COUNT(*) as count").
		Where("student_id = ? AND deleted_at IS NULL", studentID).
		Group("subject_id, exam_type").
		Scan(&resultRows)

	// Load subject names
	subjIDs := make([]uuid.UUID, 0, len(resultRows))
	for _, r := range resultRows {
		subjIDs = append(subjIDs, r.SubjectID)
	}
	subjNames := map[uuid.UUID]string{}
	if len(subjIDs) > 0 {
		var subjects []models.Subject
		database.DB.Where("id IN ?", subjIDs).Find(&subjects)
		for _, s := range subjects {
			subjNames[s.ID] = s.Name
		}
	}

	resultEntries := make([]dto.LecturerEffectivenessEntry, 0, len(resultRows))
	for _, r := range resultRows {
		pct := 0.0
		if r.MaxScore > 0 {
			pct = math.Round((r.AvgScore/r.MaxScore)*1000) / 10
		}
		resultEntries = append(resultEntries, dto.LecturerEffectivenessEntry{
			SubjectID:   r.SubjectID,
			SubjectName: subjNames[r.SubjectID],
			ExamType:    r.ExamType,
			AvgScore:    math.Round(r.AvgScore*100) / 100,
			MaxScore:    math.Round(r.MaxScore*100) / 100,
			AvgPercent:  pct,
			Count:       int(r.Count),
		})
	}

	// Attendance stats
	type attCount struct {
		Status string
		Cnt    int
	}
	var attCounts []attCount
	database.DB.Raw(`
		SELECT status, COUNT(*) as cnt
		FROM attendances
		WHERE student_id = ? AND deleted_at IS NULL
		GROUP BY status
	`, studentID).Scan(&attCounts)

	present, absent, late := 0, 0, 0
	for _, a := range attCounts {
		switch a.Status {
		case "PRESENT":
			present = a.Cnt
		case "ABSENT":
			absent = a.Cnt
		case "LATE":
			late = a.Cnt
		}
	}
	total := present + absent + late
	attRate := 0.0
	if total > 0 {
		attRate = math.Round(float64(present+late)/float64(total)*1000) / 10
	}

	// Payment history
	var payments []models.StudentPaymentRecord
	database.DB.Where("student_id = ?", studentID).Order("payment_date DESC").Find(&payments)

	payEntries := make([]dto.StudentPaymentEntry, 0, len(payments))
	var totalFees float64
	for _, p := range payments {
		payEntries = append(payEntries, dto.StudentPaymentEntry{
			ID:            p.ID,
			Amount:        p.Amount,
			PaymentDate:   p.PaymentDate,
			PaymentMethod: p.PaymentMethod,
			Notes:         p.Notes,
		})
		totalFees += p.Amount
	}

	return c.JSON(dto.StudentProgressReport{
		StudentID:     studentID,
		AdmissionNo:   student.AdmissionNo,
		FullName:      student.FullName,
		Enrollments:   enrollEntries,
		Results:       resultEntries,
		AttendPresent: present,
		AttendAbsent:  absent,
		AttendLate:    late,
		AttendTotal:   total,
		AttendRate:    attRate,
		TotalFeesPaid: totalFees,
		Payments:      payEntries,
	})
}

// GetInstituteSummary returns a high-level snapshot of the institute's current state.
// GET /api/reports/institute-summary
func GetInstituteSummary(c fiber.Ctx) error {
	var activeStudents, activeTeachers, activeClasses, activeSemesters int64
	var sessionsThisMonth, pendingConflicts int64

	database.DB.Model(&models.Student{}).Count(&activeStudents)
	database.DB.Model(&models.Teacher{}).Where("is_active = true AND deleted_at IS NULL").Count(&activeTeachers)
	database.DB.Model(&models.Class{}).Where("status = 'ACTIVE' AND deleted_at IS NULL").Count(&activeClasses)
	database.DB.Model(&models.Semester{}).Where("is_active = true").Count(&activeSemesters)

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	database.DB.Model(&models.ClassSession{}).
		Where("session_date >= ? AND session_date < ? AND status = ? AND deleted_at IS NULL",
			monthStart, monthStart.AddDate(0, 1, 0), models.SessionStatusCompleted).
		Count(&sessionsThisMonth)

	database.DB.Model(&models.ConflictRecord{}).
		Where("status = 'PENDING'").
		Count(&pendingConflicts)

	// Attendance rate this month
	type attStat struct {
		Total   int64
		Present int64
	}
	var stat attStat
	database.DB.Raw(`
		SELECT COUNT(*) as total,
			SUM(CASE WHEN a.status IN ('PRESENT','LATE') THEN 1 ELSE 0 END) as present
		FROM attendances a
		JOIN class_sessions cs ON cs.id = a.session_id
		WHERE cs.session_date >= ? AND cs.session_date < ? AND a.deleted_at IS NULL
	`, monthStart, monthStart.AddDate(0, 1, 0)).Scan(&stat)

	attRate := 0.0
	if stat.Total > 0 {
		attRate = math.Round(float64(stat.Present)/float64(stat.Total)*1000) / 10
	}

	// Revenue this month
	var revenueThisMonth float64
	database.DB.Model(&models.StudentPaymentRecord{}).
		Where("payment_date >= ? AND payment_date < ?",
			monthStart.Format("2006-01-02"), monthStart.AddDate(0, 1, 0).Format("2006-01-02")).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&revenueThisMonth)

	return c.JSON(dto.InstituteSummary{
		ActiveStudents:      activeStudents,
		ActiveTeachers:      activeTeachers,
		ActiveClasses:       activeClasses,
		ActiveSemesters:     activeSemesters,
		SessionsThisMonth:   sessionsThisMonth,
		AttendanceThisMonth: attRate,
		RevenueThisMonth:    revenueThisMonth,
		PendingConflicts:    pendingConflicts,
		GeneratedAt:         now,
	})
}
