package models

import (
	"time"

	"github.com/google/uuid"
)

type TeacherStatus string

const (
	TeacherStatusActive   TeacherStatus = "ACTIVE"
	TeacherStatusInactive TeacherStatus = "INACTIVE"
)

type Teacher struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	FullName      string        `gorm:"type:varchar(255);not null" json:"full_name"`
	ContactNumber string        `gorm:"type:varchar(20);not null" json:"contact_number"`
	Email         *string       `gorm:"type:varchar(255)" json:"email"`
	Status        TeacherStatus `gorm:"type:varchar(20);default:'ACTIVE'" json:"status"`

	// PayoutPercentage has been removed from Teacher.
	// Each class carries its own agreed payout percentage with the teacher.
	// See Class.PayoutPercentage.

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	CreatedByUser *User `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
