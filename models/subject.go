package models

import (
	"time"

	"github.com/google/uuid"
)

type SubjectStatus string

const (
	SubjectStatusActive   SubjectStatus = "ACTIVE"
	SubjectStatusArchived SubjectStatus = "ARCHIVED"
	SubjectStatusDeleted  SubjectStatus = "DELETED"
)

type Subject struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Name      string        `gorm:"type:varchar(255);not null;unique" json:"name"`
	Status    SubjectStatus `gorm:"type:varchar(20);default:'ACTIVE'" json:"status"`
	CreatedBy uuid.UUID     `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`

	CreatedByUser *User `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
