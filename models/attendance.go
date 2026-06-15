package models

import (
	"time"

	"github.com/google/uuid"
)

// CheckInMethod values for QR attendance.
const (
	CheckInMethodManual      = "MANUAL"
	CheckInMethodStudentQR   = "STUDENT_QR"
	CheckInMethodClassroomQR = "CLASSROOM_QR"
	CheckInMethodSessionQR   = "SESSION_QR"
)

// Attendance records whether a student was present at a specific ClassSession.
// Attendance is marked per session, allowing the institute to track
// attendance per class, per week, per month, and yearly.
type Attendance struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Status string `gorm:"type:varchar(50);not null;default:'PRESENT';check:chk_attendance_status,status IN ('PRESENT','ABSENT','LATE')" json:"status"`

	// QR / location fields (nullable — populated for QR-based check-in)
	CheckInMethod string     `gorm:"type:varchar(20);not null;default:'MANUAL'" json:"check_in_method"`
	CheckInTime   *time.Time `gorm:"type:timestamptz" json:"check_in_time,omitempty"`
	CheckOutTime  *time.Time `gorm:"type:timestamptz" json:"check_out_time,omitempty"`
	CheckInLat    *float64   `gorm:"type:double precision" json:"check_in_lat,omitempty"`
	CheckInLng    *float64   `gorm:"type:double precision" json:"check_in_lng,omitempty"`
	CheckOutLat   *float64   `gorm:"type:double precision" json:"check_out_lat,omitempty"`
	CheckOutLng   *float64   `gorm:"type:double precision" json:"check_out_lng,omitempty"`

	SessionID uuid.UUID `gorm:"type:uuid;not null;index:idx_attendance_session_student,unique" json:"session_id"`
	StudentID uuid.UUID `gorm:"type:uuid;not null;index:idx_attendance_session_student,unique" json:"student_id"`
	MarkedBy  uuid.UUID `gorm:"type:uuid;not null;index" json:"marked_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Session      *ClassSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	Student      *Student      `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	MarkedByUser *User         `gorm:"foreignKey:MarkedBy" json:"marked_by_user,omitempty"`
}
