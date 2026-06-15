package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CurriculumItem represents a weekly teaching goal within a LecturerSubjectAllocation.
type CurriculumItem struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	AllocationID uuid.UUID `gorm:"type:uuid;not null" json:"allocation_id"`

	Topic       string  `gorm:"type:varchar(200);not null" json:"topic"`
	Description *string `gorm:"type:text" json:"description,omitempty"`
	WeekNumber  int     `gorm:"not null" json:"week_number"`

	IsCompleted bool       `gorm:"default:false" json:"is_completed"`
	CompletedAt *time.Time `gorm:"type:timestamp" json:"completed_at,omitempty"`

	CreatedBy uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Allocation    *LecturerSubjectAllocation `gorm:"foreignKey:AllocationID" json:"allocation,omitempty"`
	CreatedByUser *User                      `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
