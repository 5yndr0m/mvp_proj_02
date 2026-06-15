package models

import (
	"time"

	"github.com/google/uuid"
)

// TeacherSubject records which subjects a teacher is qualified to teach.
// A teacher can be linked to multiple subjects.
type TeacherSubject struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	TeacherID uuid.UUID `gorm:"type:uuid;not null" json:"teacher_id"`
	SubjectID uuid.UUID `gorm:"type:uuid;not null" json:"subject_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Teacher *Teacher `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Subject *Subject `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
}
