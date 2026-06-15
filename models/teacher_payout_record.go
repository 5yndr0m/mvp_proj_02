package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Business Logic:
// - Institute pays teachers a pre-agreed percentage from class revenue
// - Percentage is calculated from total student fees collected for specific classes
// - Staff manually records these cash payouts in the system
// - Each record represents a completed cash transaction
// - No complex pending/processing workflows - either paid or not paid
type TeacherPayoutRecord struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Core payout details
	TeacherID uuid.UUID `gorm:"type:uuid;not null;index" json:"teacher_id"`
	ClassID   uuid.UUID `gorm:"type:uuid;not null;index" json:"class_id"`
	Amount    float64   `gorm:"type:decimal(10,2);not null;check:chk_tpr_amount,amount > 0" json:"amount"`

	// Calculation details (for transparency)
	TotalRevenueCollected float64 `gorm:"type:decimal(10,2);not null" json:"total_revenue_collected"`
	PayoutPercentage      float64 `gorm:"type:decimal(5,2);not null;check:chk_tpr_pct,payout_percentage > 0 AND payout_percentage <= 100" json:"payout_percentage"`

	// Payment timing
	PayoutDate  time.Time `gorm:"type:date;not null" json:"payout_date"`  // When cash was paid to teacher
	PayoutMonth time.Time `gorm:"type:date;not null" json:"payout_month"` // Which month this payout covers (YYYY-MM-01)

	// Payment method
	PaymentMethod string `gorm:"type:varchar(20);not null;default:'CASH'" json:"payment_method"` // CASH, BANK_TRANSFER, CHEQUE

	// Staff tracking
	RecordedBy uuid.UUID `gorm:"type:uuid;not null" json:"recorded_by"` // Staff member who recorded this payout

	// Optional details
	Notes        string `gorm:"type:text" json:"notes"`                      // Any additional notes about the payout
	StudentCount int    `gorm:"type:integer;default:0" json:"student_count"` // Number of students who paid for this class/month

	// Audit trail
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Teacher        *Teacher `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Class          *Class   `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	RecordedByUser *User    `gorm:"foreignKey:RecordedBy" json:"recorded_by_user,omitempty"`
}

// Payment method constants
const (
	TeacherPayoutMethodCash         = "CASH"
	TeacherPayoutMethodBankTransfer = "BANK_TRANSFER"
	TeacherPayoutMethodCheque       = "CHEQUE"
)

// TableName returns the table name for GORM
func (TeacherPayoutRecord) TableName() string {
	return "teacher_payout_records"
}

// BeforeCreate hook to set defaults and validate
func (tpr *TeacherPayoutRecord) BeforeCreate(tx *gorm.DB) error {
	if tpr.PaymentMethod == "" {
		tpr.PaymentMethod = TeacherPayoutMethodCash
	}

	// Calculate amount if not provided (safety check)
	if tpr.Amount == 0 && tpr.TotalRevenueCollected > 0 && tpr.PayoutPercentage > 0 {
		tpr.Amount = (tpr.TotalRevenueCollected * tpr.PayoutPercentage) / 100
	}

	return nil
}

// CalculatePayout is a helper method to calculate teacher payout amount
func (tpr *TeacherPayoutRecord) CalculatePayout() float64 {
	if tpr.TotalRevenueCollected <= 0 || tpr.PayoutPercentage <= 0 {
		return 0
	}
	return (tpr.TotalRevenueCollected * tpr.PayoutPercentage) / 100
}
