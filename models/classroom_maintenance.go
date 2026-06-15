package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Maintenance status constants
const (
	MaintenanceReported   = "REPORTED"
	MaintenanceInProgress = "IN_PROGRESS"
	MaintenanceCompleted  = "COMPLETED"
)

// ClassroomMaintenanceRecord tracks maintenance issues reported for a classroom.
type ClassroomMaintenanceRecord struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ClassroomID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"classroom_id"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	ReportedByID uuid.UUID      `gorm:"type:uuid;not null" json:"reported_by_id"`
	Status       string         `gorm:"type:varchar(50);not null;default:'REPORTED'" json:"status"`
	StartedAt    *time.Time     `json:"started_at,omitempty"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Classroom  *Classroom `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
	ReportedBy *User      `gorm:"foreignKey:ReportedByID" json:"reported_by,omitempty"`
}
