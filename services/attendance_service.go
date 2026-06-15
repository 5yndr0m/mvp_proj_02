package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/models"
)

// AttendanceService handles attendance analytics and weekly tracking
type AttendanceService struct {
	sriLankaLoc *time.Location
}

// NewAttendanceService creates a new attendance service
func NewAttendanceService() (*AttendanceService, error) {
	loc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return nil, fmt.Errorf("failed to load Sri Lanka timezone: %w", err)
	}
	return &AttendanceService{sriLankaLoc: loc}, nil
}

// WeeklyAttendanceSummary represents attendance summary for a student in a class for a specific week
type WeeklyAttendanceSummary struct {
	StudentID      uuid.UUID `json:"student_id"`
	StudentName    string    `json:"student_name"`
	AdmissionNo    string    `json:"admission_no"`
	ClassID        uuid.UUID `json:"class_id"`
	ClassName      string    `json:"class_name"`
	WeekStartDate  time.Time `json:"week_start_date"`
	WeekEndDate    time.Time `json:"week_end_date"`
	TotalSessions  int       `json:"total_sessions"`
	PresentCount   int       `json:"present_count"`
	AbsentCount    int       `json:"absent_count"`
	LateCount      int       `json:"late_count"`
	AttendanceRate float64   `json:"attendance_rate"` // (Present + Late) / Total * 100
	Status         string    `json:"status"`          // EXCELLENT, GOOD, POOR, CRITICAL
}

// ClassAttendanceOverview represents overall attendance statistics for a class
type ClassAttendanceOverview struct {
	ClassID           uuid.UUID `json:"class_id"`
	ClassName         string    `json:"class_name"`
	TeacherName       string    `json:"teacher_name"`
	TotalStudents     int       `json:"total_students"`
	AverageAttendance float64   `json:"average_attendance"`
	ExcellentStudents int       `json:"excellent_students"` // >90%
	GoodStudents      int       `json:"good_students"`      // 75-90%
	PoorStudents      int       `json:"poor_students"`      // 50-75%
	CriticalStudents  int       `json:"critical_students"`  // <50%
}

// StudentAttendanceOverall represents overall attendance statistics for a student across all classes
type StudentAttendanceOverall struct {
	StudentID         uuid.UUID `json:"student_id"`
	StudentName       string    `json:"student_name"`
	AdmissionNo       string    `json:"admission_no"`
	TotalClasses      int       `json:"total_classes"`
	TotalSessions     int       `json:"total_sessions"`
	TotalPresent      int       `json:"total_present"`
	TotalAbsent       int       `json:"total_absent"`
	TotalLate         int       `json:"total_late"`
	OverallAttendance float64   `json:"overall_attendance"`
	Status            string    `json:"status"`
}

// GetWeeklyAttendanceForClass gets weekly attendance summary for all students in a class
func (s *AttendanceService) GetWeeklyAttendanceForClass(classID uuid.UUID, weekStartDate time.Time) ([]WeeklyAttendanceSummary, error) {
	weekStartDate = weekStartDate.In(s.sriLankaLoc)
	weekEndDate := weekStartDate.AddDate(0, 0, 6) // Add 6 days to get end of week

	// Get all enrolled students for this class
	var enrollments []models.Enrollment
	err := database.DB.
		Preload("Student").
		Where("class_id = ? AND status = ?", classID, models.EnrollmentStatusEnrolled).
		Find(&enrollments).Error
	if err != nil {
		return nil, err
	}

	// Get class name
	var class models.Class
	database.DB.Preload("Subject").First(&class, "id = ?", classID)

	var summaries []WeeklyAttendanceSummary

	for _, enrollment := range enrollments {
		if enrollment.Student == nil {
			continue
		}

		// Get all sessions for this class in the week
		var sessions []models.ClassSession
		database.DB.Where("class_id = ? AND session_date BETWEEN ? AND ?",
			classID, weekStartDate.Format("2006-01-02"), weekEndDate.Format("2006-01-02")).
			Find(&sessions)

		if len(sessions) == 0 {
			continue // No sessions this week for this class
		}

		// Get attendance records for this student in these sessions
		sessionIDs := make([]uuid.UUID, len(sessions))
		for i, session := range sessions {
			sessionIDs[i] = session.ID
		}

		var attendanceRecords []models.Attendance
		database.DB.Where("student_id = ? AND session_id IN ?",
			enrollment.StudentID, sessionIDs).Find(&attendanceRecords)

		// Count attendance by status
		present, absent, late := 0, 0, 0
		attendanceMap := make(map[uuid.UUID]string)
		for _, record := range attendanceRecords {
			attendanceMap[record.SessionID] = record.Status
			switch record.Status {
			case models.AttendanceStatusPresent:
				present++
			case models.AttendanceStatusAbsent:
				absent++
			case models.AttendanceStatusLate:
				late++
			}
		}

		// Count sessions without attendance as absent
		for _, session := range sessions {
			if _, exists := attendanceMap[session.ID]; !exists {
				absent++
			}
		}

		totalSessions := len(sessions)
		attendanceRate := float64(0)
		if totalSessions > 0 {
			attendanceRate = float64(present+late) / float64(totalSessions) * 100
		}

		status := s.getAttendanceStatus(attendanceRate)

		summary := WeeklyAttendanceSummary{
			StudentID:      enrollment.StudentID,
			StudentName:    enrollment.Student.FullName,
			AdmissionNo:    enrollment.Student.AdmissionNo,
			ClassID:        classID,
			ClassName:      class.Subject.Name,
			WeekStartDate:  weekStartDate,
			WeekEndDate:    weekEndDate,
			TotalSessions:  totalSessions,
			PresentCount:   present,
			AbsentCount:    absent,
			LateCount:      late,
			AttendanceRate: attendanceRate,
			Status:         status,
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// GetStudentWeeklyAttendance gets weekly attendance for a specific student across all their classes
func (s *AttendanceService) GetStudentWeeklyAttendance(studentID uuid.UUID, weekStartDate time.Time) ([]WeeklyAttendanceSummary, error) {
	weekStartDate = weekStartDate.In(s.sriLankaLoc)

	// Get all active enrollments for this student
	var enrollments []models.Enrollment
	err := database.DB.
		Preload("Class.Subject").
		Where("student_id = ? AND status = ?", studentID, models.EnrollmentStatusEnrolled).
		Find(&enrollments).Error
	if err != nil {
		return nil, err
	}

	// Get student info
	var student models.Student
	database.DB.First(&student, "id = ?", studentID)

	var summaries []WeeklyAttendanceSummary

	for _, enrollment := range enrollments {
		summary, err := s.getWeeklyAttendanceForStudentClass(studentID, enrollment.ClassID, weekStartDate,
			student.FullName, student.AdmissionNo, enrollment.Class.Subject.Name)
		if err != nil {
			continue
		}
		if summary.TotalSessions > 0 {
			summaries = append(summaries, *summary)
		}
	}

	return summaries, nil
}

// GetClassAttendanceOverview gets overall attendance statistics for a class
func (s *AttendanceService) GetClassAttendanceOverview(classID uuid.UUID, fromDate, toDate time.Time) (*ClassAttendanceOverview, error) {
	fromDate = fromDate.In(s.sriLankaLoc)
	toDate = toDate.In(s.sriLankaLoc)

	// Get class info
	var class models.Class
	err := database.DB.Preload("Subject").Preload("Teacher").First(&class, "id = ?", classID).Error
	if err != nil {
		return nil, err
	}

	// Get all enrolled students
	var enrollments []models.Enrollment
	database.DB.Preload("Student").
		Where("class_id = ? AND status = ?", classID, models.EnrollmentStatusEnrolled).
		Find(&enrollments)

	if len(enrollments) == 0 {
		return &ClassAttendanceOverview{
			ClassID:     classID,
			ClassName:   class.Subject.Name,
			TeacherName: class.Teacher.FullName,
		}, nil
	}

	totalAttendanceRate := float64(0)
	excellent, good, poor, critical := 0, 0, 0, 0

	for _, enrollment := range enrollments {
		attendanceRate := s.getStudentAttendanceRateForPeriod(enrollment.StudentID, classID, fromDate, toDate)
		totalAttendanceRate += attendanceRate

		switch {
		case attendanceRate >= 90:
			excellent++
		case attendanceRate >= 75:
			good++
		case attendanceRate >= 50:
			poor++
		default:
			critical++
		}
	}

	averageAttendance := totalAttendanceRate / float64(len(enrollments))

	return &ClassAttendanceOverview{
		ClassID:           classID,
		ClassName:         class.Subject.Name,
		TeacherName:       class.Teacher.FullName,
		TotalStudents:     len(enrollments),
		AverageAttendance: averageAttendance,
		ExcellentStudents: excellent,
		GoodStudents:      good,
		PoorStudents:      poor,
		CriticalStudents:  critical,
	}, nil
}

// GetStudentAttendanceOverall gets overall attendance statistics for a student across all classes
func (s *AttendanceService) GetStudentAttendanceOverall(studentID uuid.UUID, fromDate, toDate time.Time) (*StudentAttendanceOverall, error) {
	fromDate = fromDate.In(s.sriLankaLoc)
	toDate = toDate.In(s.sriLankaLoc)

	// Get student info
	var student models.Student
	err := database.DB.First(&student, "id = ?", studentID).Error
	if err != nil {
		return nil, err
	}

	// Get all active enrollments
	var enrollments []models.Enrollment
	database.DB.Where("student_id = ? AND status = ?", studentID, models.EnrollmentStatusEnrolled).
		Find(&enrollments)

	totalSessions, totalPresent, totalAbsent, totalLate := 0, 0, 0, 0

	for _, enrollment := range enrollments {
		// Get sessions for this class in the period
		var sessions []models.ClassSession
		database.DB.Where("class_id = ? AND session_date BETWEEN ? AND ?",
			enrollment.ClassID, fromDate.Format("2006-01-02"), toDate.Format("2006-01-02")).
			Find(&sessions)

		totalSessions += len(sessions)

		// Get attendance records
		sessionIDs := make([]uuid.UUID, len(sessions))
		for i, session := range sessions {
			sessionIDs[i] = session.ID
		}

		if len(sessionIDs) > 0 {
			var attendanceRecords []models.Attendance
			database.DB.Where("student_id = ? AND session_id IN ?", studentID, sessionIDs).
				Find(&attendanceRecords)

			attendanceMap := make(map[uuid.UUID]string)
			for _, record := range attendanceRecords {
				attendanceMap[record.SessionID] = record.Status
				switch record.Status {
				case models.AttendanceStatusPresent:
					totalPresent++
				case models.AttendanceStatusAbsent:
					totalAbsent++
				case models.AttendanceStatusLate:
					totalLate++
				}
			}

			// Count unmarked sessions as absent
			for _, session := range sessions {
				if _, exists := attendanceMap[session.ID]; !exists {
					totalAbsent++
				}
			}
		}
	}

	overallAttendance := float64(0)
	if totalSessions > 0 {
		overallAttendance = float64(totalPresent+totalLate) / float64(totalSessions) * 100
	}

	return &StudentAttendanceOverall{
		StudentID:         studentID,
		StudentName:       student.FullName,
		AdmissionNo:       student.AdmissionNo,
		TotalClasses:      len(enrollments),
		TotalSessions:     totalSessions,
		TotalPresent:      totalPresent,
		TotalAbsent:       totalAbsent,
		TotalLate:         totalLate,
		OverallAttendance: overallAttendance,
		Status:            s.getAttendanceStatus(overallAttendance),
	}, nil
}

// GetTodayClassesForStaff gets today's classes with enrollment counts for staff attendance marking
func (s *AttendanceService) GetTodayClassesForStaff() ([]map[string]interface{}, error) {
	today := time.Now().In(s.sriLankaLoc).Format("2006-01-02")

	var sessions []models.ClassSession
	err := database.DB.
		Preload("Class.Subject").
		Preload("Class.Teacher").
		Preload("Classroom").
		Where("session_date = ?", today).
		Order("start_time ASC").
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}

	for _, session := range sessions {
		// Count enrolled students
		var enrolledCount int64
		database.DB.Model(&models.Enrollment{}).
			Where("class_id = ? AND status = ?", session.ClassID, models.EnrollmentStatusEnrolled).
			Count(&enrolledCount)

		// Count attendance already marked
		var markedCount int64
		database.DB.Model(&models.Attendance{}).
			Where("session_id = ?", session.ID).
			Count(&markedCount)

		className := ""
		teacherName := ""
		roomName := ""

		if session.Class != nil && session.Class.Subject != nil {
			className = session.Class.Subject.Name
		}
		if session.Class != nil && session.Class.Teacher != nil {
			teacherName = session.Class.Teacher.FullName
		}
		if session.Classroom != nil {
			roomName = session.Classroom.Name
		}

		result = append(result, map[string]interface{}{
			"session_id":        session.ID,
			"class_name":        className,
			"teacher_name":      teacherName,
			"room_name":         roomName,
			"start_time":        session.StartTime,
			"end_time":          session.EndTime,
			"status":            session.Status,
			"enrolled_students": enrolledCount,
			"attendance_marked": markedCount,
			"completion_rate":   float64(markedCount) / float64(enrolledCount) * 100,
		})
	}

	return result, nil
}

// Helper function to get weekly attendance for a specific student in a specific class
func (s *AttendanceService) getWeeklyAttendanceForStudentClass(studentID, classID uuid.UUID, weekStartDate time.Time,
	studentName, admissionNo, className string) (*WeeklyAttendanceSummary, error) {

	weekEndDate := weekStartDate.AddDate(0, 0, 6)

	// Get sessions for this class in the week
	var sessions []models.ClassSession
	database.DB.Where("class_id = ? AND session_date BETWEEN ? AND ?",
		classID, weekStartDate.Format("2006-01-02"), weekEndDate.Format("2006-01-02")).
		Find(&sessions)

	if len(sessions) == 0 {
		return &WeeklyAttendanceSummary{}, nil
	}

	// Get attendance records
	sessionIDs := make([]uuid.UUID, len(sessions))
	for i, session := range sessions {
		sessionIDs[i] = session.ID
	}

	var attendanceRecords []models.Attendance
	database.DB.Where("student_id = ? AND session_id IN ?", studentID, sessionIDs).
		Find(&attendanceRecords)

	present, absent, late := 0, 0, 0
	attendanceMap := make(map[uuid.UUID]string)
	for _, record := range attendanceRecords {
		attendanceMap[record.SessionID] = record.Status
		switch record.Status {
		case models.AttendanceStatusPresent:
			present++
		case models.AttendanceStatusAbsent:
			absent++
		case models.AttendanceStatusLate:
			late++
		}
	}

	// Count unmarked sessions as absent
	for _, session := range sessions {
		if _, exists := attendanceMap[session.ID]; !exists {
			absent++
		}
	}

	totalSessions := len(sessions)
	attendanceRate := float64(0)
	if totalSessions > 0 {
		attendanceRate = float64(present+late) / float64(totalSessions) * 100
	}

	return &WeeklyAttendanceSummary{
		StudentID:      studentID,
		StudentName:    studentName,
		AdmissionNo:    admissionNo,
		ClassID:        classID,
		ClassName:      className,
		WeekStartDate:  weekStartDate,
		WeekEndDate:    weekEndDate,
		TotalSessions:  totalSessions,
		PresentCount:   present,
		AbsentCount:    absent,
		LateCount:      late,
		AttendanceRate: attendanceRate,
		Status:         s.getAttendanceStatus(attendanceRate),
	}, nil
}

// Helper function to get attendance rate for a student in a class for a specific period
func (s *AttendanceService) getStudentAttendanceRateForPeriod(studentID, classID uuid.UUID, fromDate, toDate time.Time) float64 {
	// Get sessions in the period
	var sessions []models.ClassSession
	database.DB.Where("class_id = ? AND session_date BETWEEN ? AND ?",
		classID, fromDate.Format("2006-01-02"), toDate.Format("2006-01-02")).
		Find(&sessions)

	if len(sessions) == 0 {
		return 0
	}

	sessionIDs := make([]uuid.UUID, len(sessions))
	for i, session := range sessions {
		sessionIDs[i] = session.ID
	}

	// Get attendance records
	var attendanceRecords []models.Attendance
	database.DB.Where("student_id = ? AND session_id IN ?", studentID, sessionIDs).
		Find(&attendanceRecords)

	present, late := 0, 0
	for _, record := range attendanceRecords {
		switch record.Status {
		case models.AttendanceStatusPresent:
			present++
		case models.AttendanceStatusLate:
			late++
		}
	}

	return float64(present+late) / float64(len(sessions)) * 100
}

// Helper function to determine attendance status based on rate
func (s *AttendanceService) getAttendanceStatus(attendanceRate float64) string {
	switch {
	case attendanceRate >= 90:
		return "EXCELLENT"
	case attendanceRate >= 75:
		return "GOOD"
	case attendanceRate >= 50:
		return "POOR"
	default:
		return "CRITICAL"
	}
}
