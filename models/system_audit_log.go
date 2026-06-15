package models

import (
	"time"

	"github.com/google/uuid"
)

// SystemAuditLog captures every meaningful action taken by any staff or admin user.
// Audit entries should be written explicitly in the service layer — never via GORM hooks.
//
// OldValues and NewValues store JSON snapshots of the record before and after the change,
// useful for understanding what exactly was modified.
type SystemAuditLog struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	ActionType    string    `gorm:"type:varchar(255);not null" json:"action_type"` // see Audit constants
	TableAffected string    `gorm:"type:varchar(255);not null" json:"table_affected"`
	RecordID      uuid.UUID `gorm:"type:uuid;not null" json:"record_id"`
	Description   string    `gorm:"type:text" json:"description"`       // human-readable summary of the action
	OldValues     *string   `gorm:"type:jsonb" json:"old_values"`       // JSON snapshot before change (nil for creates)
	NewValues     *string   `gorm:"type:jsonb" json:"new_values"`       // JSON snapshot after change (nil for deletes)
	IPAddress     string    `gorm:"type:varchar(50)" json:"ip_address"` // request origin

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`

	CreatedAt time.Time `json:"created_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
