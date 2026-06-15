package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateStudentResultRequest struct {
	StudentID  uuid.UUID `json:"student_id" validate:"required"`
	SubjectID  uuid.UUID `json:"subject_id" validate:"required"`
	SemesterID uuid.UUID `json:"semester_id" validate:"required"`
	ExamType   string    `json:"exam_type" validate:"required,oneof=MIDTERM FINAL QUIZ ASSIGNMENT"`
	Score      float64   `json:"score" validate:"min=0"`
	MaxScore   float64   `json:"max_score" validate:"required,min=1"`
	Date       time.Time `json:"date" validate:"required"`
	Notes      *string   `json:"notes"`
}

type UpdateStudentResultRequest struct {
	ExamType *string    `json:"exam_type"`
	Score    *float64   `json:"score"`
	MaxScore *float64   `json:"max_score"`
	Date     *time.Time `json:"date"`
	Notes    *string    `json:"notes"`
}

type StudentResultResponse struct {
	ID          uuid.UUID `json:"id"`
	StudentID   uuid.UUID `json:"student_id"`
	StudentName string    `json:"student_name,omitempty"`
	SubjectID   uuid.UUID `json:"subject_id"`
	SubjectName string    `json:"subject_name,omitempty"`
	SemesterID  uuid.UUID `json:"semester_id"`
	ExamType    string    `json:"exam_type"`
	Score       float64   `json:"score"`
	MaxScore    float64   `json:"max_score"`
	Percentage  float64   `json:"percentage"`
	Date        time.Time `json:"date"`
	Notes       *string   `json:"notes,omitempty"`
	CreatedBy   uuid.UUID `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
