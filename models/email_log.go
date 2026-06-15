package models

import (
	"time"

	"github.com/google/uuid"
)

type EmailLog struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Recipient information
	RecipientEmail string     `gorm:"type:varchar(255);not null" json:"recipient_email"`
	RecipientType  string     `gorm:"type:varchar(20);not null" json:"recipient_type"` // STUDENT_GUARDIAN, TEACHER, STAFF, BULK
	RecipientID    *uuid.UUID `gorm:"type:uuid" json:"recipient_id,omitempty"`         // student_id, teacher_id, etc.

	// Email content
	Subject     string `gorm:"type:varchar(500);not null" json:"subject"`
	Body        string `gorm:"type:text;not null" json:"body"`
	IsHTML      bool   `gorm:"type:boolean;default:false" json:"is_html"`
	Attachments string `gorm:"type:text" json:"attachments"` // JSON array of attachment filenames

	// Email type and purpose
	EmailType string `gorm:"type:varchar(50);not null" json:"email_type"` // PAYMENT_RECEIPT, CLASS_CANCELLATION, MONTHLY_SUMMARY, CUSTOM, etc.
	Purpose   string `gorm:"type:varchar(255)" json:"purpose"`            // Free text description

	// Delivery tracking
	Status       string     `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"` // PENDING, SENT, DELIVERED, FAILED
	SentAt       *time.Time `gorm:"type:timestamp" json:"sent_at,omitempty"`
	DeliveredAt  *time.Time `gorm:"type:timestamp" json:"delivered_at,omitempty"`
	ErrorMessage string     `gorm:"type:text" json:"error_message,omitempty"`
	RetryCount   int        `gorm:"type:integer;default:0" json:"retry_count"`

	// Audit information
	SentBy    uuid.UUID `gorm:"type:uuid;not null" json:"sent_by"` // User who triggered the email
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	SentByUser *User `gorm:"foreignKey:SentBy" json:"sent_by_user,omitempty"`
}

// Email status constants
const (
	EmailStatusPending   = "PENDING"
	EmailStatusSent      = "SENT"
	EmailStatusDelivered = "DELIVERED"
	EmailStatusFailed    = "FAILED"
)

// Email type constants
const (
	EmailTypePaymentReceipt      = "PAYMENT_RECEIPT"
	EmailTypeClassCancellation   = "CLASS_CANCELLATION"
	EmailTypeMonthlySummary      = "MONTHLY_SUMMARY"
	EmailTypeClassScheduleChange = "SCHEDULE_CHANGE"
	EmailTypeEnrollmentConfirm   = "ENROLLMENT_CONFIRMATION"
	EmailTypeCustomMessage       = "CUSTOM"
	EmailTypeSystemTest          = "SYSTEM_TEST"
	EmailTypeBulkAnnouncement    = "BULK_ANNOUNCEMENT"
	EmailTypeWelcome             = "WELCOME"
)

// Recipient type constants
const (
	RecipientTypeStudentGuardian = "STUDENT_GUARDIAN"
	RecipientTypeTeacher         = "TEACHER"
	RecipientTypeStaff           = "STAFF"
	RecipientTypeBulk            = "BULK"
	RecipientTypeSystem          = "SYSTEM"
)

// TableName returns the table name for GORM
func (EmailLog) TableName() string {
	return "email_logs"
}
