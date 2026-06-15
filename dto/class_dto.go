package dto

import "github.com/google/uuid"

type ClassRequest struct {
	Name             string    `json:"name" validate:"required"`
	BaseMonthlyFee   float64   `json:"base_monthly_fee" validate:"required,gt=0"`
	PayoutPercentage float64   `json:"payout_percentage" validate:"required,gt=0,lte=100"`
	TeacherID        uuid.UUID `json:"teacher_id" validate:"required"`
	SubjectID        uuid.UUID `json:"subject_id" validate:"required"`
}
