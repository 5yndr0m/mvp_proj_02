package models

import (
	"time"

	"github.com/google/uuid"
)

// UtilityType constants
const (
	UtilityAC         = "AC"
	UtilityProjector  = "PROJECTOR"
	UtilitySmartboard = "SMARTBOARD"
	UtilityWhiteboard = "WHITEBOARD"
	UtilityOther      = "OTHER"
)

// ClassroomUtility tracks equipment/fixtures in a classroom.
type ClassroomUtility struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ClassroomID  uuid.UUID `gorm:"type:uuid;not null;index" json:"classroom_id"`
	UtilityType  string    `gorm:"type:varchar(50);not null" json:"utility_type"`
	Quantity     int       `gorm:"type:integer;not null;default:1" json:"quantity"`
	IsFunctional bool      `gorm:"type:boolean;not null;default:true" json:"is_functional"`
	Notes        string    `gorm:"type:text" json:"notes"`
	CreatedBy    uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Classroom     *Classroom `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
	CreatedByUser *User      `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
