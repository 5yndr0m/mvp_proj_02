package models

import (
	"time"

	"github.com/google/uuid"
)

// ClassSchedule defines the recurring weekly pattern for a class.
// For example: "Ballet class every Monday 9am-11am in Classroom 1".
// DayOfWeek follows Go's time.Weekday: 0=Sunday, 1=Monday ... 6=Saturday.
type ClassSchedule struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	DayOfWeek int    `gorm:"type:integer;not null" json:"day_of_week"`
	StartTime string `gorm:"type:varchar(5);not null" json:"start_time"`
	EndTime   string `gorm:"type:varchar(5);not null" json:"end_time"`

	ClassID     uuid.UUID  `gorm:"type:uuid;not null" json:"class_id"`
	ClassroomID uuid.UUID  `gorm:"type:uuid;not null" json:"classroom_id"`
	SemesterID  *uuid.UUID `gorm:"type:uuid" json:"semester_id,omitempty"` // nullable: schedules without a semester remain valid
	CreatedBy   uuid.UUID  `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Class         *Class     `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	Classroom     *Classroom `gorm:"foreignKey:ClassroomID" json:"classroom,omitempty"`
	Semester      *Semester  `gorm:"foreignKey:SemesterID" json:"semester,omitempty"`
	CreatedByUser *User      `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
