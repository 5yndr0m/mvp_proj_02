package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateCurriculumItemRequest struct {
	AllocationID uuid.UUID `json:"allocation_id" validate:"required"`
	Topic        string    `json:"topic" validate:"required,min=2,max=200"`
	Description  *string   `json:"description"`
	WeekNumber   int       `json:"week_number" validate:"required,min=1"`
}

type UpdateCurriculumItemRequest struct {
	Topic       *string `json:"topic"`
	Description *string `json:"description"`
	WeekNumber  *int    `json:"week_number"`
	IsCompleted *bool   `json:"is_completed"`
}

type CurriculumItemResponse struct {
	ID           uuid.UUID  `json:"id"`
	AllocationID uuid.UUID  `json:"allocation_id"`
	Topic        string     `json:"topic"`
	Description  *string    `json:"description,omitempty"`
	WeekNumber   int        `json:"week_number"`
	IsCompleted  bool       `json:"is_completed"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedBy    uuid.UUID  `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Allocation context
	SubjectName string `json:"subject_name,omitempty"`
}
