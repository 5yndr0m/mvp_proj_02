package models

import (
	"time"

	"github.com/google/uuid"
)

// Enrollment links a student to a class.
// A student can be enrolled in multiple classes.
// A class can have many enrolled students.
type Enrollment struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Status string `gorm:"type:varchar(50);not null;default:'ENROLLED'" json:"status"`

	StudentID uuid.UUID `gorm:"type:uuid;not null;index:idx_enrollment_student_class,unique" json:"student_id"`
	ClassID   uuid.UUID `gorm:"type:uuid;not null;index:idx_enrollment_student_class,unique" json:"class_id"`
	CreatedBy uuid.UUID `gorm:"type:uuid;not null;index" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Student       *Student `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Class         *Class   `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	CreatedByUser *User    `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
