package dto

import "github.com/google/uuid"

type CreateSessionRequest struct {
	ClassID     uuid.UUID  `json:"class_id" validate:"required"`
	ClassroomID uuid.UUID  `json:"classroom_id" validate:"required"`
	SessionDate string     `json:"session_date" validate:"required"` // YYYY-MM-DD
	StartTime   string     `json:"start_time" validate:"required"`   // HH:mm
	EndTime     string     `json:"end_time" validate:"required"`     // HH:mm
	ScheduleID  *uuid.UUID `json:"schedule_id"`                      // nil = one-off session
}

type GenerateSessionsRequest struct {
	StartDate string `json:"start_date" validate:"required"` // YYYY-MM-DD
	EndDate   string `json:"end_date" validate:"required"`   // YYYY-MM-DD
}
