package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LecturerSubjectAllocation ties a teacher to a subject for a specific semester,
// with configured weekly and total hour targets.
type LecturerSubjectAllocation struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TeacherID uuid.UUID      `gorm:"type:uuid;not null" json:"teacher_id"`
	SubjectID uuid.UUID      `gorm:"type:uuid;not null" json:"subject_id"`
	SemesterID uuid.UUID     `gorm:"type:uuid;not null" json:"semester_id"`

	WeeklyHoursAllocated float64 `gorm:"type:numeric(5,2);default:0" json:"weekly_hours_allocated"`
	TotalHoursAllocated  float64 `gorm:"type:numeric(6,2);default:0" json:"total_hours_allocated"`

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Teacher       *Teacher   `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Subject       *Subject   `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Semester      *Semester  `gorm:"foreignKey:SemesterID" json:"semester,omitempty"`
	CreatedByUser *User      `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
