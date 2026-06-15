package dto

import (
	"time"

	"github.com/google/uuid"
)

type ConflictResponse struct {
	ID          uuid.UUID  `json:"id"`
	Type        string     `json:"type"`
	Severity    string     `json:"severity"`
	Status      string     `json:"status"`
	Description string     `json:"description"`

	SessionAID    uuid.UUID  `json:"session_a_id"`
	SessionBID    *uuid.UUID `json:"session_b_id,omitempty"`

	// Populated session summaries
	SessionAClass string `json:"session_a_class,omitempty"`
	SessionADate  string `json:"session_a_date,omitempty"`
	SessionATime  string `json:"session_a_time,omitempty"`
	SessionBClass string `json:"session_b_class,omitempty"`
	SessionBDate  string `json:"session_b_date,omitempty"`
	SessionBTime  string `json:"session_b_time,omitempty"`

	ResolvedBy     *uuid.UUID `json:"resolved_by,omitempty"`
	ResolvedByName string     `json:"resolved_by_name,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type ResolveConflictRequest struct {
	Notes *string `json:"notes"`
}
