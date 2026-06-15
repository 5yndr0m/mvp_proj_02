package models

import (
	"time"

	"github.com/google/uuid"
)

// ConflictRecord is a first-class entity that tracks detected scheduling conflicts.
// Conflicts are created when a collision is force-accepted or detected by the system.
type ConflictRecord struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Type     string    `gorm:"type:varchar(30);not null" json:"type"`                     // DOUBLE_BOOKING | TEACHER_OVERLAP | ROOM_CONFLICT
	Severity string    `gorm:"type:varchar(10);not null" json:"severity"`                 // HIGH | MEDIUM | LOW
	Status   string    `gorm:"type:varchar(10);not null;default:'PENDING'" json:"status"` // PENDING | RESOLVED | IGNORED

	// The two conflicting sessions (SessionBID may be nil for single-session conflicts)
	SessionAID uuid.UUID  `gorm:"type:uuid;not null" json:"session_a_id"`
	SessionBID *uuid.UUID `gorm:"type:uuid" json:"session_b_id,omitempty"`

	Description string `gorm:"type:text;not null" json:"description"`

	ResolvedBy *uuid.UUID `gorm:"type:uuid" json:"resolved_by,omitempty"`
	ResolvedAt *time.Time `gorm:"type:timestamp" json:"resolved_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`

	SessionA       *ClassSession `gorm:"foreignKey:SessionAID" json:"session_a,omitempty"`
	SessionB       *ClassSession `gorm:"foreignKey:SessionBID" json:"session_b,omitempty"`
	ResolvedByUser *User         `gorm:"foreignKey:ResolvedBy" json:"resolved_by_user,omitempty"`
}

// Conflict type constants
const (
	ConflictTypeDoubleBooking  = "DOUBLE_BOOKING"
	ConflictTypeTeacherOverlap = "TEACHER_OVERLAP"
	ConflictTypeRoomConflict   = "ROOM_CONFLICT"
)

// Conflict severity constants
const (
	ConflictSeverityHigh   = "HIGH"
	ConflictSeverityMedium = "MEDIUM"
	ConflictSeverityLow    = "LOW"
)

// Conflict status constants
const (
	ConflictStatusPending  = "PENDING"
	ConflictStatusResolved = "RESOLVED"
	ConflictStatusIgnored  = "IGNORED"
)
