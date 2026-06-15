package dto

import "github.com/google/uuid"

type ScheduleRequest struct {
	ClassID     uuid.UUID `json:"class_id" validate:"required"`
	ClassroomID uuid.UUID `json:"classroom_id" validate:"required"`
	DayOfWeek   int       `json:"day_of_week" validate:"min=0,max=6"`
	StartTime   string    `json:"start_time" validate:"required"` // HH:mm
	EndTime     string    `json:"end_time" validate:"required"`   // HH:mm
}
