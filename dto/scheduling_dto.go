package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/services"
)

// ── Collision check ───────────────────────────────────────────────────────────

type CheckCollisionRequest struct {
	ClassroomID       uuid.UUID `json:"classroom_id" validate:"required"`
	DayOfWeek         int       `json:"day_of_week"`          // 0-6, used for schedule checks
	SessionDate       *string   `json:"session_date"`         // YYYY-MM-DD, used for session checks
	StartTime         string    `json:"start_time" validate:"required"`
	EndTime           string    `json:"end_time" validate:"required"`
	ExcludeScheduleID *uuid.UUID `json:"exclude_schedule_id"` // for schedule update checks
	ExcludeSessionID  *uuid.UUID `json:"exclude_session_id"`  // for session update checks
}

type CollisionResult struct {
	HasConflict bool                     `json:"has_conflict"`
	Conflicts   []services.ConflictDetail `json:"conflicts"`
}

// ── Session mutations ─────────────────────────────────────────────────────────

type DelaySessionRequest struct {
	Minutes int     `json:"minutes" validate:"required,min=1,max=480"`
	Reason  *string `json:"reason"`
}

type RescheduleSessionRequest struct {
	NewDate      string  `json:"new_date" validate:"required"` // YYYY-MM-DD
	NewStartTime string  `json:"new_start_time" validate:"required"`
	NewEndTime   string  `json:"new_end_time" validate:"required"`
	Reason       *string `json:"reason"`
}

type ExtendSessionRequest struct {
	ExtraMinutes int     `json:"extra_minutes" validate:"required,min=1,max=480"`
	Reason       *string `json:"reason"`
}

type RoomChangeRequest struct {
	SessionID uuid.UUID `json:"session_id" validate:"required"`
	NewRoomID uuid.UUID `json:"new_room_id" validate:"required"`
	Reason    *string   `json:"reason"`
}

// ── Override history response ─────────────────────────────────────────────────

type OverrideResponse struct {
	ID        uuid.UUID  `json:"id"`
	SessionID uuid.UUID  `json:"session_id"`
	Type      string     `json:"type"`

	OldDate      *time.Time `json:"old_date,omitempty"`
	NewDate      *time.Time `json:"new_date,omitempty"`
	OldStartTime *string    `json:"old_start_time,omitempty"`
	NewStartTime *string    `json:"new_start_time,omitempty"`
	OldEndTime   *string    `json:"old_end_time,omitempty"`
	NewEndTime   *string    `json:"new_end_time,omitempty"`
	OldRoomName  *string    `json:"old_room_name,omitempty"`
	NewRoomName  *string    `json:"new_room_name,omitempty"`

	Reason        *string   `json:"reason,omitempty"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedByName string    `json:"created_by_name,omitempty"`
	CreatedAt     time.Time `json:"created_at"`

	// Session context
	ClassName   string `json:"class_name,omitempty"`
	SessionDate string `json:"session_date,omitempty"`
}
