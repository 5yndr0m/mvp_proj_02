package dto

import (
	"time"

	"github.com/google/uuid"
)

// ── Attendance Report ──────────────────────────────────────────────────────────

// AttendanceReportSession is one row in the attendance report — one session.
type AttendanceReportSession struct {
	SessionID   uuid.UUID `json:"session_id"`
	SessionDate string    `json:"session_date"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	ClassID     uuid.UUID `json:"class_id"`
	ClassName   string    `json:"class_name"`
	TeacherName string    `json:"teacher_name"`
	Present     int       `json:"present"`
	Absent      int       `json:"absent"`
	Late        int       `json:"late"`
	Total       int       `json:"total"`
	Rate        float64   `json:"rate"` // (present+late)/total * 100
}

type AttendanceReportSummary struct {
	TotalSessions int     `json:"total_sessions"`
	TotalPresent  int     `json:"total_present"`
	TotalAbsent   int     `json:"total_absent"`
	TotalLate     int     `json:"total_late"`
	TotalMarked   int     `json:"total_marked"`
	AvgRate       float64 `json:"avg_rate"`
}

type AttendanceReportResponse struct {
	From     string                    `json:"from"`
	To       string                    `json:"to"`
	ClassID  *uuid.UUID                `json:"class_id,omitempty"`
	Sessions []AttendanceReportSession `json:"sessions"`
	Summary  AttendanceReportSummary   `json:"summary"`
}

// ── Class Performance Report ───────────────────────────────────────────────────

type ClassPerformanceEntry struct {
	SubjectID   uuid.UUID `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	ExamType    string    `json:"exam_type"`
	AvgScore    float64   `json:"avg_score"`
	MaxScore    float64   `json:"max_score"`
	AvgPercent  float64   `json:"avg_percent"`
	PassRate    float64   `json:"pass_rate"` // % scoring >= 50% of max_score
	Count       int       `json:"count"`
}

type ClassPerformanceResponse struct {
	SemesterID   *uuid.UUID              `json:"semester_id,omitempty"`
	SemesterName string                  `json:"semester_name,omitempty"`
	Entries      []ClassPerformanceEntry `json:"entries"`
}

// ── Lecturer Summary Report ────────────────────────────────────────────────────

type LecturerSummaryEntry struct {
	TeacherID         uuid.UUID `json:"teacher_id"`
	TeacherName       string    `json:"teacher_name"`
	AllocatedSubjects int       `json:"allocated_subjects"`
	TotalAllocated    float64   `json:"total_allocated_hours"`
	TotalConducted    float64   `json:"total_conducted_hours"`
	HoursPercent      float64   `json:"hours_percent"`
	ReportCount       int       `json:"report_count"`
	AvgEffectiveness  float64   `json:"avg_effectiveness"` // avg across all subjects
}

type LecturerSummaryResponse struct {
	SemesterID   *uuid.UUID             `json:"semester_id,omitempty"`
	SemesterName string                 `json:"semester_name,omitempty"`
	Entries      []LecturerSummaryEntry `json:"entries"`
}

// ── Student Progress Report ────────────────────────────────────────────────────

type StudentEnrollmentEntry struct {
	EnrollmentID uuid.UUID `json:"enrollment_id"`
	ClassID      uuid.UUID `json:"class_id"`
	ClassName    string    `json:"class_name"`
	Status       string    `json:"status"`
	EnrolledAt   time.Time `json:"enrolled_at"`
}

type StudentPaymentEntry struct {
	ID            uuid.UUID `json:"id"`
	Amount        float64   `json:"amount"`
	PaymentDate   time.Time `json:"payment_date"`
	PaymentMethod string    `json:"payment_method"`
	Notes         string    `json:"notes"`
}

type StudentProgressReport struct {
	StudentID     uuid.UUID                    `json:"student_id"`
	AdmissionNo   string                       `json:"admission_no"`
	FullName      string                       `json:"full_name"`
	Enrollments   []StudentEnrollmentEntry     `json:"enrollments"`
	Results       []LecturerEffectivenessEntry `json:"results"` // reuse effectiveness entry
	AttendPresent int                          `json:"attend_present"`
	AttendAbsent  int                          `json:"attend_absent"`
	AttendLate    int                          `json:"attend_late"`
	AttendTotal   int                          `json:"attend_total"`
	AttendRate    float64                      `json:"attend_rate"`
	TotalFeesPaid float64                      `json:"total_fees_paid"`
	Payments      []StudentPaymentEntry        `json:"payments"`
}

// ── Institute Summary ──────────────────────────────────────────────────────────

type InstituteSummary struct {
	ActiveStudents      int64     `json:"active_students"`
	ActiveTeachers      int64     `json:"active_teachers"`
	ActiveClasses       int64     `json:"active_classes"`
	ActiveSemesters     int64     `json:"active_semesters"`
	SessionsThisMonth   int64     `json:"sessions_this_month"`
	AttendanceThisMonth float64   `json:"attendance_rate_this_month"` // % of marked records that are PRESENT/LATE
	RevenueThisMonth    float64   `json:"revenue_this_month"`
	PendingConflicts    int64     `json:"pending_conflicts"`
	GeneratedAt         time.Time `json:"generated_at"`
}
