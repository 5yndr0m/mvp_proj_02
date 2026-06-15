package models

import (
	"time"

	"github.com/google/uuid"
)

// SessionQRToken is a short-lived token projected on screen (Method 3).
// Students scan the QR, which encodes the attend URL with this token embedded.
// Token expires after ExpiresAt; once revoked it cannot be used again.
type SessionQRToken struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	SessionID uuid.UUID  `gorm:"type:uuid;not null;index" json:"session_id"`
	Token     string     `gorm:"type:varchar(64);not null;uniqueIndex" json:"token"`
	ExpiresAt time.Time  `gorm:"type:timestamptz;not null" json:"expires_at"`
	RevokedAt *time.Time `gorm:"type:timestamptz" json:"revoked_at,omitempty"`

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`

	Session       *ClassSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	CreatedByUser *User         `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
