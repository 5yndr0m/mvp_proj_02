package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Business Logic:
// - Institute pays for utilities, supplies, maintenance, etc.
// - Staff manually records these expense payments in the system
// - Each record represents a completed cash transaction
// - Categories help organize expenses for financial reporting
// - No complex approval workflows - either paid or not paid
type ExpenseRecord struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	// Core expense details
	Category    string  `gorm:"type:varchar(50);not null" json:"category"` // UTILITIES, MAINTENANCE, SUPPLIES, RENT, OTHER
	Description string  `gorm:"type:text;not null" json:"description"`     // What was purchased/paid for
	Amount      float64 `gorm:"type:decimal(10,2);not null;check:chk_er_amount,amount > 0" json:"amount"`
	Vendor      string  `gorm:"type:varchar(200)" json:"vendor"`           // Who was paid (optional)

	// Payment timing
	ExpenseDate time.Time `gorm:"type:date;not null" json:"expense_date"` // When the expense was paid

	// Payment method
	PaymentMethod string `gorm:"type:varchar(20);not null;default:'CASH'" json:"payment_method"` // CASH, BANK_TRANSFER, CHEQUE

	// Staff tracking
	RecordedBy uuid.UUID `gorm:"type:uuid;not null" json:"recorded_by"` // Staff member who recorded this expense

	// Optional details
	Notes      string `gorm:"type:text" json:"notes"`               // Any additional notes about the expense
	ReceiptRef string `gorm:"type:varchar(100)" json:"receipt_ref"` // Receipt number or reference (optional)

	// Audit trail
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	RecordedByUser *User `gorm:"foreignKey:RecordedBy" json:"recorded_by_user,omitempty"`
}

// Additional expense category constants (base constants are in constants.go)
const (
	ExpenseCategoryRent      = "RENT"
	ExpenseCategoryInsurance = "INSURANCE"
	ExpenseCategoryMarketing = "MARKETING"
)

// Payment method constants
const (
	ExpensePaymentMethodCash         = "CASH"
	ExpensePaymentMethodBankTransfer = "BANK_TRANSFER"
	ExpensePaymentMethodCheque       = "CHEQUE"
	ExpensePaymentMethodCard         = "CARD"
)

// TableName returns the table name for GORM
func (ExpenseRecord) TableName() string {
	return "expense_records"
}

// BeforeCreate hook to set defaults and validate
func (er *ExpenseRecord) BeforeCreate(tx *gorm.DB) error {
	if er.PaymentMethod == "" {
		er.PaymentMethod = ExpensePaymentMethodCash
	}

	if er.Category == "" {
		er.Category = ExpenseCategoryOther
	}

	return nil
}

// GetExpenseCategories returns all available expense categories
func GetExpenseCategories() []string {
	return []string{
		ExpenseCategoryUtilities,
		ExpenseCategoryMaintenance,
		ExpenseCategorySupplies,
		ExpenseCategoryRent,
		ExpenseCategoryInsurance,
		ExpenseCategoryMarketing,
		ExpenseCategorySalary,
		ExpenseCategoryOther,
	}
}
