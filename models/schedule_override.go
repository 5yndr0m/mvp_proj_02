package models

import (
	"time"

	"github.com/google/uuid"
)

// ScheduleOverride records a single deviation from the original session schedule.
// Created whenever a session is delayed, rescheduled, extended, given a room change,
// or cancelled via the scheduling engine.
type ScheduleOverride struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	SessionID uuid.UUID `gorm:"type:uuid;not null" json:"session_id"`

	// Type of override
	Type string `gorm:"type:varchar(20);not null" json:"type"` // DELAY | RESCHEDULE | EXTEND | ROOM_CHANGE | CANCELLATION

	// Date fields (only populated for RESCHEDULE)
	OldDate *time.Time `gorm:"type:date" json:"old_date,omitempty"`
	NewDate *time.Time `gorm:"type:date" json:"new_date,omitempty"`

	// Time fields (populated for DELAY, RESCHEDULE, EXTEND)
	OldStartTime *string `gorm:"type:varchar(5)" json:"old_start_time,omitempty"`
	NewStartTime *string `gorm:"type:varchar(5)" json:"new_start_time,omitempty"`
	OldEndTime   *string `gorm:"type:varchar(5)" json:"old_end_time,omitempty"`
	NewEndTime   *string `gorm:"type:varchar(5)" json:"new_end_time,omitempty"`

	// Room fields (populated for ROOM_CHANGE)
	OldRoomID *uuid.UUID `gorm:"type:uuid" json:"old_room_id,omitempty"`
	NewRoomID *uuid.UUID `gorm:"type:uuid" json:"new_room_id,omitempty"`

	Reason    *string   `gorm:"type:text" json:"reason,omitempty"`
	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`

	Session       *ClassSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	OldRoom       *Classroom    `gorm:"foreignKey:OldRoomID" json:"old_room,omitempty"`
	NewRoom       *Classroom    `gorm:"foreignKey:NewRoomID" json:"new_room,omitempty"`
	CreatedByUser *User         `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}

// Override type constants
const (
	OverrideTypeDelay        = "DELAY"
	OverrideTypeReschedule   = "RESCHEDULE"
	OverrideTypeExtend       = "EXTEND"
	OverrideTypeRoomChange   = "ROOM_CHANGE"
	OverrideTypeCancellation = "CANCELLATION"
)
