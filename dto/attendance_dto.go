package dto

import "github.com/google/uuid"

type MarkAttendanceRequest struct {
	SessionID uuid.UUID `json:"session_id" validate:"required"`
	StudentID uuid.UUID `json:"student_id" validate:"required"`
	Status    string    `json:"status" validate:"required,oneof=PRESENT ABSENT LATE"`
}

type AttendanceEntry struct {
	StudentID uuid.UUID `json:"student_id" validate:"required"`
	Status    string    `json:"status" validate:"required,oneof=PRESENT ABSENT LATE"`
}

type BulkAttendanceRequest struct {
	SessionID  uuid.UUID         `json:"session_id" validate:"required"`
	Attendance []AttendanceEntry `json:"attendance" validate:"required,dive"`
}
