package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Business Logic:
// - Students pay cash for classes they are enrolled in or admission fees
// - Staff manually records these payments in the system
// - Each record represents a completed cash transaction
// - No delivery tracking, PDF generation, or complex status workflows needed
type StudentPaymentRecord struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Core payment details
	StudentID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"student_id"`
	ClassID     *uuid.UUID `gorm:"type:uuid;index" json:"class_id,omitempty"`
	PaymentType string     `gorm:"type:varchar(20);not null;check:chk_spr_type,payment_type IN ('CLASS_PAYMENT','ADMISSION_FEE')" json:"payment_type"`
	Amount      float64    `gorm:"type:decimal(10,2);not null;check:chk_spr_amount,amount > 0" json:"amount"`

	// Payment timing
	PaymentDate  time.Time  `gorm:"type:date;not null" json:"payment_date"`   // When cash was received
	PaymentMonth *time.Time `gorm:"type:date" json:"payment_month,omitempty"` // Which month this payment covers (NULL for admission fees)

	// Payment method (all cash-based)
	PaymentMethod string `gorm:"type:varchar(20);not null;default:'CASH'" json:"payment_method"` // CASH, BANK_TRANSFER, CHEQUE

	// Staff tracking
	RecordedBy uuid.UUID `gorm:"type:uuid;not null" json:"recorded_by"` // Staff member who recorded this payment

	// Optional details
	Notes string `gorm:"type:text" json:"notes"` // Any additional notes about the payment

	// Audit trail
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Student        *Student `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Class          *Class   `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	RecordedByUser *User    `gorm:"foreignKey:RecordedBy" json:"recorded_by_user,omitempty"`
}

// Payment method constants
const (
	StudentPaymentMethodCash         = "CASH"
	StudentPaymentMethodBankTransfer = "BANK_TRANSFER"
	StudentPaymentMethodCheque       = "CHEQUE"
)

// Payment type constants
const (
	StudentPaymentTypeClass     = "CLASS_PAYMENT"
	StudentPaymentTypeAdmission = "ADMISSION_FEE"
)

// TableName returns the table name for GORM
func (StudentPaymentRecord) TableName() string {
	return "student_payment_records"
}

// BeforeCreate hook to set default payment method
func (spr *StudentPaymentRecord) BeforeCreate(tx *gorm.DB) error {
	if spr.PaymentMethod == "" {
		spr.PaymentMethod = StudentPaymentMethodCash
	}
	return nil
}
