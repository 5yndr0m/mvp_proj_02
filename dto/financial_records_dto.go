package dto

import (
	"time"

	"github.com/google/uuid"
)

// STUDENT PAYMENT RECORD DTOs

type CreateStudentPaymentRequest struct {
	StudentID     uuid.UUID  `json:"student_id" validate:"required"`
	ClassID       *uuid.UUID `json:"class_id,omitempty"`                                                 // NULL for admission fees
	PaymentType   string     `json:"payment_type" validate:"required,oneof=CLASS_PAYMENT ADMISSION_FEE"` // Payment type
	Amount        float64    `json:"amount" validate:"required,gt=0"`
	PaymentDate   string     `json:"payment_date" validate:"required"` // YYYY-MM-DD format
	PaymentMonth  *string    `json:"payment_month,omitempty"`          // YYYY-MM format, NULL for admission fees
	PaymentMethod string     `json:"payment_method" validate:"required,oneof=CASH BANK_TRANSFER CHEQUE"`
	Notes         string     `json:"notes"`
}

type UpdateStudentPaymentRequest struct {
	Amount        *float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	PaymentDate   *string  `json:"payment_date,omitempty"`  // YYYY-MM-DD format
	PaymentMonth  *string  `json:"payment_month,omitempty"` // YYYY-MM format
	PaymentMethod *string  `json:"payment_method,omitempty" validate:"omitempty,oneof=CASH BANK_TRANSFER CHEQUE"`
	Notes         *string  `json:"notes,omitempty"`
}

type StudentPaymentResponse struct {
	ID             string                      `json:"id"`
	StudentID      string                      `json:"student_id"`
	StudentName    string                      `json:"student_name"`
	ClassID        *string                     `json:"class_id,omitempty"`
	ClassName      *string                     `json:"class_name,omitempty"`
	PaymentType    string                      `json:"payment_type"`
	Amount         float64                     `json:"amount"`
	PaymentDate    string                      `json:"payment_date"`            // YYYY-MM-DD format
	PaymentMonth   *string                     `json:"payment_month,omitempty"` // YYYY-MM format
	PaymentMethod  string                      `json:"payment_method"`
	RecordedBy     string                      `json:"recorded_by"`
	RecordedByName string                      `json:"recorded_by_name"`
	RecordedByUser *UserSummaryForFinancialDTO `json:"recorded_by_user,omitempty"`
	Notes          string                      `json:"notes"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

// UserSummaryForFinancialDTO represents user data for financial records
type UserSummaryForFinancialDTO struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

// TEACHER PAYOUT RECORD DTOs

type CreateTeacherPayoutRequest struct {
	TeacherID             uuid.UUID `json:"teacher_id" validate:"required"`
	ClassID               uuid.UUID `json:"class_id" validate:"required"`
	Amount                float64   `json:"amount" validate:"required,gt=0"`
	TotalRevenueCollected float64   `json:"total_revenue_collected" validate:"required,gte=0"`
	PayoutPercentage      float64   `json:"payout_percentage" validate:"required,gt=0,lte=100"`
	PayoutDate            string    `json:"payout_date" validate:"required"`  // YYYY-MM-DD format
	PayoutMonth           string    `json:"payout_month" validate:"required"` // YYYY-MM format
	PaymentMethod         string    `json:"payment_method" validate:"required,oneof=CASH BANK_TRANSFER CHEQUE"`
	StudentCount          int       `json:"student_count" validate:"gte=0"`
	Notes                 string    `json:"notes"`
}

type UpdateTeacherPayoutRequest struct {
	Amount                *float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	TotalRevenueCollected *float64 `json:"total_revenue_collected,omitempty" validate:"omitempty,gte=0"`
	PayoutPercentage      *float64 `json:"payout_percentage,omitempty" validate:"omitempty,gt=0,lte=100"`
	PayoutDate            *string  `json:"payout_date,omitempty"`  // YYYY-MM-DD format
	PayoutMonth           *string  `json:"payout_month,omitempty"` // YYYY-MM format
	PaymentMethod         *string  `json:"payment_method,omitempty" validate:"omitempty,oneof=CASH BANK_TRANSFER CHEQUE"`
	StudentCount          *int     `json:"student_count,omitempty" validate:"omitempty,gte=0"`
	Notes                 *string  `json:"notes,omitempty"`
}

type TeacherPayoutResponse struct {
	ID                    string                      `json:"id"`
	TeacherID             string                      `json:"teacher_id"`
	TeacherName           string                      `json:"teacher_name"`
	ClassID               string                      `json:"class_id"`
	ClassName             string                      `json:"class_name"`
	Amount                float64                     `json:"amount"`
	TotalRevenueCollected float64                     `json:"total_revenue_collected"`
	PayoutPercentage      float64                     `json:"payout_percentage"`
	PayoutDate            string                      `json:"payout_date"`  // YYYY-MM-DD format
	PayoutMonth           string                      `json:"payout_month"` // YYYY-MM format
	PaymentMethod         string                      `json:"payment_method"`
	RecordedBy            string                      `json:"recorded_by"`
	RecordedByName        string                      `json:"recorded_by_name"`
	RecordedByUser        *UserSummaryForFinancialDTO `json:"recorded_by_user,omitempty"`
	StudentCount          int                         `json:"student_count"`
	Notes                 string                      `json:"notes"`
	CreatedAt             time.Time                   `json:"created_at"`
	UpdatedAt             time.Time                   `json:"updated_at"`
}

// STAFF COMMISSION RECORD DTOs

type CreateStaffCommissionRequest struct {
	StaffID              uuid.UUID `json:"staff_id" validate:"required"`
	Amount               float64   `json:"amount" validate:"required,gt=0"`
	CommissionPercentage float64   `json:"commission_percentage" validate:"required,gt=0,lte=100"`
	PaymentDate          string    `json:"payment_date" validate:"required"`  // YYYY-MM-DD format
	PaymentMonth         string    `json:"payment_month" validate:"required"` // YYYY-MM format
	PaymentMethod        string    `json:"payment_method" validate:"required,oneof=CASH BANK_TRANSFER CHEQUE"`
	Notes                string    `json:"notes"`
}

type UpdateStaffCommissionRequest struct {
	Amount               *float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	CommissionPercentage *float64 `json:"commission_percentage,omitempty" validate:"omitempty,gt=0,lte=100"`
	PaymentDate          *string  `json:"payment_date,omitempty"`  // YYYY-MM-DD format
	PaymentMonth         *string  `json:"payment_month,omitempty"` // YYYY-MM format
	PaymentMethod        *string  `json:"payment_method,omitempty" validate:"omitempty,oneof=CASH BANK_TRANSFER CHEQUE"`
	Notes                *string  `json:"notes,omitempty"`
}

type StaffCommissionResponse struct {
	ID                   string                      `json:"id"`
	StaffID              string                      `json:"staff_id"`
	StaffName            string                      `json:"staff_name"`
	Amount               float64                     `json:"amount"`
	CommissionPercentage float64                     `json:"commission_percentage"`
	PaymentDate          string                      `json:"payment_date"`  // YYYY-MM-DD format
	PaymentMonth         string                      `json:"payment_month"` // YYYY-MM format
	PaymentMethod        string                      `json:"payment_method"`
	RecordedBy           string                      `json:"recorded_by"`
	RecordedByName       string                      `json:"recorded_by_name"`
	RecordedByUser       *UserSummaryForFinancialDTO `json:"recorded_by_user,omitempty"`
	Notes                string                      `json:"notes"`
	CreatedAt            time.Time                   `json:"created_at"`
	UpdatedAt            time.Time                   `json:"updated_at"`
}

// EXPENSE RECORD DTOs

type CreateExpenseRequest struct {
	Category      string  `json:"category" validate:"required,oneof=UTILITIES MAINTENANCE SUPPLIES RENT INSURANCE MARKETING SALARY OTHER"`
	Description   string  `json:"description" validate:"required"`
	Amount        float64 `json:"amount" validate:"required,gt=0"`
	Vendor        string  `json:"vendor"`
	ExpenseDate   string  `json:"expense_date" validate:"required"` // YYYY-MM-DD format
	PaymentMethod string  `json:"payment_method" validate:"required,oneof=CASH BANK_TRANSFER CHEQUE CARD"`
	ReceiptRef    string  `json:"receipt_ref"`
	Notes         string  `json:"notes"`
}

type UpdateExpenseRequest struct {
	Category      *string  `json:"category,omitempty" validate:"omitempty,oneof=UTILITIES MAINTENANCE SUPPLIES RENT INSURANCE MARKETING SALARY OTHER"`
	Description   *string  `json:"description,omitempty"`
	Amount        *float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Vendor        *string  `json:"vendor,omitempty"`
	ExpenseDate   *string  `json:"expense_date,omitempty"` // YYYY-MM-DD format
	PaymentMethod *string  `json:"payment_method,omitempty" validate:"omitempty,oneof=CASH BANK_TRANSFER CHEQUE CARD"`
	ReceiptRef    *string  `json:"receipt_ref,omitempty"`
	Notes         *string  `json:"notes,omitempty"`
}

type ExpenseResponse struct {
	ID             string                      `json:"id"`
	Category       string                      `json:"category"`
	Description    string                      `json:"description"`
	Amount         float64                     `json:"amount"`
	Vendor         string                      `json:"vendor"`
	ExpenseDate    string                      `json:"expense_date"` // YYYY-MM-DD format
	PaymentMethod  string                      `json:"payment_method"`
	RecordedBy     string                      `json:"recorded_by"`
	RecordedByName string                      `json:"recorded_by_name"`
	RecordedByUser *UserSummaryForFinancialDTO `json:"recorded_by_user,omitempty"`
	ReceiptRef     string                      `json:"receipt_ref"`
	Notes          string                      `json:"notes"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

// COMMON FILTER AND LISTING DTOs

type FinancialRecordFilters struct {
	// Date filters
	FromDate string `json:"from_date"` // YYYY-MM-DD format
	ToDate   string `json:"to_date"`   // YYYY-MM-DD format
	Month    string `json:"month"`     // YYYY-MM format

	// Entity filters
	StudentID string `json:"student_id"`
	TeacherID string `json:"teacher_id"`
	StaffID   string `json:"staff_id"`
	ClassID   string `json:"class_id"`

	// Type-specific filters
	Category      string `json:"category"`       // For expenses
	PaymentMethod string `json:"payment_method"` // For all types

	// Pagination
	Page  int `json:"page" validate:"min=1"`
	Limit int `json:"limit" validate:"min=1,max=100"`
}

type FinancialRecordStats struct {
	TotalCount         int64   `json:"total_count"`
	TotalAmount        float64 `json:"total_amount"`
	AverageAmount      float64 `json:"average_amount"`
	PaymentMethodCash  int64   `json:"payment_method_cash"`
	PaymentMethodBank  int64   `json:"payment_method_bank"`
	PaymentMethodOther int64   `json:"payment_method_other"`
}

type PaginatedResponse struct {
	Data       interface{}           `json:"data"`
	TotalCount int64                 `json:"total_count"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
	Stats      *FinancialRecordStats `json:"stats,omitempty"`
}

// CALCULATION HELPER DTOs

type PayoutCalculationRequest struct {
	TotalRevenue     float64 `json:"total_revenue" validate:"required,gte=0"`
	PayoutPercentage float64 `json:"payout_percentage" validate:"required,gt=0,lte=100"`
}

type CommissionCalculationRequest struct {
	TotalRevenue         float64 `json:"total_revenue" validate:"required,gte=0"`
	TotalTeacherPayouts  float64 `json:"total_teacher_payouts" validate:"required,gte=0"`
	CommissionPercentage float64 `json:"commission_percentage" validate:"required,gt=0,lte=100"`
}

type CalculationResponse struct {
	Amount     float64 `json:"amount"`
	NetRevenue float64 `json:"net_revenue,omitempty"` // For commission calculations
}
