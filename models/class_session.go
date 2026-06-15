package models

import (
	"time"

	"github.com/google/uuid"
)

// ClassSession represents a single actual occurrence of a class on a specific date.
//
// ScheduleID links back to the recurring ClassSchedule this session was generated from.
// If ScheduleID is nil, this is a manually created one-off session
// (e.g. teacher C adds an extra class on a day not in their normal schedule,
// or is assigned a different classroom due to a conflict).
type ClassSession struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	SessionDate time.Time `gorm:"type:date;not null" json:"session_date"`
	StartTime   string    `gorm:"type:varchar(5);not null" json:"start_time"`
	EndTime     string    `gorm:"type:varchar(5);not null" json:"end_time"`

	// Session status management
	Status      string     `gorm:"type:varchar(20);not null;default:'SCHEDULED'" json:"status"` // SCHEDULED, ACTIVE, COMPLETED, CANCELLED
	ActualStart *time.Time `gorm:"type:timestamp" json:"actual_start"`
	ActualEnd   *time.Time `gorm:"type:timestamp" json:"actual_end"`

	ClassID     uuid.UUID  `gorm:"type:uuid;not null" json:"class_id"`
	ClassroomID uuid.UUID  `gorm:"type:uuid;not null" json:"classroom_id"`
	ScheduleID  *uuid.UUID `gorm:"type:uuid" json:"schedule_id"` // null = one-off session
	CreatedBy   uuid.UUID  `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Class         *Class         `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	Classroom     *Classroom     `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
	Schedule      *ClassSchedule `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	CreatedByUser *User          `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}

// Session status constants
const (
	SessionStatusScheduled = "SCHEDULED"
	SessionStatusActive    = "ACTIVE"
	SessionStatusCompleted = "COMPLETED"
	SessionStatusCancelled = "CANCELLED"
)
