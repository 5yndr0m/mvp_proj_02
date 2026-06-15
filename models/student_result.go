package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StudentResult stores an assessment score for a student in a subject/semester.
type StudentResult struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	StudentID  uuid.UUID `gorm:"type:uuid;not null" json:"student_id"`
	SubjectID  uuid.UUID `gorm:"type:uuid;not null" json:"subject_id"`
	SemesterID uuid.UUID `gorm:"type:uuid;not null" json:"semester_id"`

	ExamType string    `gorm:"type:varchar(20);not null" json:"exam_type"` // MIDTERM | FINAL | QUIZ | ASSIGNMENT
	Score    float64   `gorm:"type:numeric(6,2);not null" json:"score"`
	MaxScore float64   `gorm:"type:numeric(6,2);not null;default:100" json:"max_score"`
	Date     time.Time `gorm:"type:date;not null" json:"date"`
	Notes    *string   `gorm:"type:text" json:"notes,omitempty"`

	CreatedBy uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Student       *Student  `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Subject       *Subject  `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Semester      *Semester `gorm:"foreignKey:SemesterID" json:"semester,omitempty"`
	CreatedByUser *User     `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}

// Exam type constants
const (
	ExamTypeMidterm    = "MIDTERM"
	ExamTypeFinal      = "FINAL"
	ExamTypeQuiz       = "QUIZ"
	ExamTypeAssignment = "ASSIGNMENT"
)
