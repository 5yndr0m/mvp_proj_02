package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Business Logic:
// - Institute pays staff a pre-agreed percentage from net revenue
// - Net revenue = Total student fees collected - Teacher payouts
// - Staff manually records these cash commission payments in the system
// - Each record represents a completed cash transaction
// - No complex pending/processing workflows - either paid or not paid
type StaffCommissionRecord struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Core commission details
	StaffID uuid.UUID `gorm:"type:uuid;not null;index" json:"staff_id"`
	Amount  float64   `gorm:"type:decimal(10,2);not null;check:chk_scr_amount,amount > 0" json:"amount"`

	TotalRevenueCollected float64 `gorm:"type:decimal(10,2);not null" json:"total_revenue_collected"`
	TotalTeacherPayouts   float64 `gorm:"type:decimal(10,2);not null" json:"total_teacher_payouts"`
	NetRevenue            float64 `gorm:"type:decimal(10,2);not null" json:"net_revenue"`
	CommissionPercentage  float64 `gorm:"type:decimal(5,2);not null;check:chk_scr_pct,commission_percentage > 0 AND commission_percentage <= 100" json:"commission_percentage"`

	// Payment timing
	PaymentDate  time.Time `gorm:"type:date;not null" json:"payment_date"`  // When cash was paid to staff
	PaymentMonth time.Time `gorm:"type:date;not null" json:"payment_month"` // Which month this commission covers (YYYY-MM-01)

	// Payment method
	PaymentMethod string `gorm:"type:varchar(20);not null;default:'CASH'" json:"payment_method"` // CASH, BANK_TRANSFER, CHEQUE

	// Staff tracking
	RecordedBy uuid.UUID `gorm:"type:uuid;not null" json:"recorded_by"` // Staff member who recorded this commission

	// Optional details
	Notes string `gorm:"type:text" json:"notes"` // Any additional notes about the commission

	// Audit trail
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Staff          *User `gorm:"foreignKey:StaffID" json:"staff,omitempty"`
	RecordedByUser *User `gorm:"foreignKey:RecordedBy" json:"recorded_by_user,omitempty"`
}

// Payment method constants are defined in the legacy staff_commission.go file
// We'll use those constants to avoid duplication

// TableName returns the table name for GORM
func (StaffCommissionRecord) TableName() string {
	return "staff_commission_records"
}

// BeforeCreate hook to set defaults and validate
func (scr *StaffCommissionRecord) BeforeCreate(tx *gorm.DB) error {
	if scr.PaymentMethod == "" {
		scr.PaymentMethod = "CASH"
	}

	// Calculate net revenue if not provided
	if scr.NetRevenue == 0 {
		scr.NetRevenue = scr.TotalRevenueCollected - scr.TotalTeacherPayouts
	}

	// Calculate commission amount if not provided (safety check)
	if scr.Amount == 0 && scr.NetRevenue > 0 && scr.CommissionPercentage > 0 {
		scr.Amount = (scr.NetRevenue * scr.CommissionPercentage) / 100
	}

	return nil
}

// CalculateCommission is a helper method to calculate staff commission amount
func (scr *StaffCommissionRecord) CalculateCommission() float64 {
	if scr.NetRevenue <= 0 || scr.CommissionPercentage <= 0 {
		return 0
	}
	return (scr.NetRevenue * scr.CommissionPercentage) / 100
}

// CalculateNetRevenue is a helper method to calculate net revenue
func (scr *StaffCommissionRecord) CalculateNetRevenue() float64 {
	return scr.TotalRevenueCollected - scr.TotalTeacherPayouts
}
