package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateDailyReportRequest struct {
	TeacherID     uuid.UUID  `json:"teacher_id" validate:"required"`
	SessionID     *uuid.UUID `json:"session_id"`
	TopicsCovered string     `json:"topics_covered" validate:"required,min=2"`
	Notes         *string    `json:"notes"`
}

type DailyReportResponse struct {
	ID            uuid.UUID  `json:"id"`
	TeacherID     uuid.UUID  `json:"teacher_id"`
	TeacherName   string     `json:"teacher_name,omitempty"`
	SessionID     *uuid.UUID `json:"session_id,omitempty"`
	SessionDate   *string    `json:"session_date,omitempty"`
	ClassName     string     `json:"class_name,omitempty"`
	TopicsCovered string     `json:"topics_covered"`
	Notes         *string    `json:"notes,omitempty"`
	SubmittedAt   time.Time  `json:"submitted_at"`
	CreatedBy     uuid.UUID  `json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
}
