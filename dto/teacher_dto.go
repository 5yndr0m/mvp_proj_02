package dto

import "github.com/google/uuid"

type TeacherRequest struct {
	FullName      string      `json:"full_name" validate:"required"`
	ContactNumber string      `json:"contact_number" validate:"required"`
	Email         *string     `json:"email" validate:"omitempty,email"`
	SubjectIDs    []uuid.UUID `json:"subject_ids" validate:"required,min=1"`
}

type UpdateTeacherRequest struct {
	FullName      string  `json:"full_name" validate:"required"`
	ContactNumber string  `json:"contact_number" validate:"required"`
	Email         *string `json:"email" validate:"omitempty,email"`
}

type UpdateSubjectsRequest struct {
	SubjectIDs []uuid.UUID `json:"subject_ids" validate:"required"`
}
