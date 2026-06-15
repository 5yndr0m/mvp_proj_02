package models

import (
	"time"

	"github.com/google/uuid"
)

type DraftStudent struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Basic student information
	FullName        string    `gorm:"type:varchar(255);not null" json:"full_name"`
	NICNo           *string   `gorm:"type:varchar(20)" json:"nic_no,omitempty"`
	Occupation      *string   `gorm:"type:varchar(255)" json:"occupation,omitempty"`
	Gender          string    `gorm:"type:char(1);not null" json:"gender"` // M or F
	DateOfBirth     time.Time `gorm:"type:date;not null" json:"date_of_birth"`
	Address         string    `gorm:"type:text;not null" json:"address"`
	HomeContact     string    `gorm:"type:varchar(20);not null" json:"home_contact"`
	GuardianName    string    `gorm:"type:varchar(255);not null" json:"guardian_name"`
	GuardianContact string    `gorm:"type:varchar(20);not null" json:"guardian_contact"`
	GuardianEmail   string    `gorm:"type:varchar(255);not null" json:"guardian_email"`

	// Guardian communication permissions
	GuardianEmailConsent    bool `gorm:"type:boolean;not null;default:false" json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool `gorm:"type:boolean;not null;default:false" json:"guardian_whatsapp_consent"`

	// Additional fields for guardian submission
	PreferredClassType *string `gorm:"type:varchar(255)" json:"preferred_class_type,omitempty"` // E.g., "Music Theory", "Piano", etc.
	AdditionalNotes    *string `gorm:"type:text" json:"additional_notes,omitempty"`

	// Status tracking
	Status         string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending, approved, rejected
	SubmissionDate time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"submission_date"`
	ReviewedAt     *time.Time `gorm:"type:timestamp" json:"reviewed_at,omitempty"`
	ReviewedBy     *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewNotes    *string    `gorm:"type:text" json:"review_notes,omitempty"`

	// Reference to the created student (if approved)
	CreatedStudentID *uuid.UUID `gorm:"type:uuid" json:"created_student_id,omitempty"`

	// Metadata
	IPAddress         *string `gorm:"type:inet" json:"ip_address,omitempty"`
	UserAgent         *string `gorm:"type:text" json:"user_agent,omitempty"`
	RegistrationToken *string `gorm:"type:varchar(255);unique" json:"registration_token,omitempty"` // For tracking registration link source

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	ReviewedByUser *User    `gorm:"foreignKey:ReviewedBy" json:"reviewed_by_user,omitempty"`
	CreatedStudent *Student `gorm:"foreignKey:CreatedStudentID" json:"created_student,omitempty"`
}
