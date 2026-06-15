package models

import (
	"time"

	"github.com/google/uuid"
)

// LectureDailyReport records what topics were covered in a session.
// SessionID is optional — staff can file a report without linking to a specific session.
type LectureDailyReport struct {
	ID        uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TeacherID uuid.UUID  `gorm:"type:uuid;not null" json:"teacher_id"`
	SessionID *uuid.UUID `gorm:"type:uuid" json:"session_id,omitempty"`

	TopicsCovered string  `gorm:"type:text;not null" json:"topics_covered"`
	Notes         *string `gorm:"type:text" json:"notes,omitempty"`

	SubmittedAt time.Time `gorm:"autoCreateTime" json:"submitted_at"`
	CreatedBy   uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Teacher       *Teacher      `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Session       *ClassSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	CreatedByUser *User         `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
