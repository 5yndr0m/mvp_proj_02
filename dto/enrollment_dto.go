package dto

import "github.com/google/uuid"

type EnrollmentRequest struct {
	StudentID uuid.UUID `json:"student_id" validate:"required"`
	ClassID   uuid.UUID `json:"class_id" validate:"required"`
}

type BulkEnrollmentActionRequest struct {
	EnrollmentIDs []uuid.UUID `json:"enrollment_ids" validate:"required,min=1"`
}
