package dto

import "time"

// ClassPayoutStatus describes how much of the expected teacher payout
// has been recorded for a given class in the given month.
type ClassPayoutStatus string

const (
	ClassPayoutStatusPaid    ClassPayoutStatus = "PAID"
	ClassPayoutStatusPartial ClassPayoutStatus = "PARTIAL"
	ClassPayoutStatusUnpaid  ClassPayoutStatus = "UNPAID"
)

// payoutTolerance is the LKR tolerance used when determining PAID vs PARTIAL
// to avoid floating-point noise creating false PARTIAL results.
const PayoutTolerance = 1.0

// ClassBreakdownItem holds per-class financial data for a month.
type ClassBreakdownItem struct {
	ClassID          string            `json:"class_id"`
	ClassName        string            `json:"class_name"`
	TeacherID        string            `json:"teacher_id"`
	TeacherName      string            `json:"teacher_name"`
	PayoutPercentage float64           `json:"payout_percentage"`
	StudentCount     int               `json:"student_count"`    // distinct students who paid
	TotalRevenue     float64           `json:"total_revenue"`    // sum of CLASS_PAYMENT for this class/month
	ExpectedPayout   float64           `json:"expected_payout"`  // TotalRevenue * PayoutPercentage / 100
	ActualPayout     float64           `json:"actual_payout"`    // sum of TeacherPayoutRecord.amount for this class/month
	PayoutStatus     ClassPayoutStatus `json:"payout_status"`
}

// MonthlyOverviewResponse is the full aggregate for GET /api/finance/monthly-overview.
type MonthlyOverviewResponse struct {
	Month                 string               `json:"month"`                   // YYYY-MM
	TotalStudentRevenue   float64              `json:"total_student_revenue"`   // CLASS_PAYMENT only
	TotalAdmissionFees    float64              `json:"total_admission_fees"`    // ADMISSION_FEE only
	TotalCollected        float64              `json:"total_collected"`         // all student payments
	TotalTeacherPayouts   float64              `json:"total_teacher_payouts"`
	NetRevenue            float64              `json:"net_revenue"`             // total_student_revenue - total_teacher_payouts
	TotalStaffCommissions float64              `json:"total_staff_commissions"`
	TotalExpenses         float64              `json:"total_expenses"`
	InstituteIncome       float64              `json:"institute_income"`        // net_revenue - commissions - expenses
	ClassBreakdown        []ClassBreakdownItem `json:"class_breakdown"`
	ExpenseByCategory     map[string]float64   `json:"expense_by_category"`
	GeneratedAt           time.Time            `json:"generated_at"`
}

// ClassRevenueResponse is the lightweight response for GET /api/finance/class-revenue.
// Used by the teacher payout form to auto-fill revenue details.
type ClassRevenueResponse struct {
	ClassID          string  `json:"class_id"`
	ClassName        string  `json:"class_name"`
	TeacherID        string  `json:"teacher_id"`
	TeacherName      string  `json:"teacher_name"`
	PayoutPercentage float64 `json:"payout_percentage"`
	StudentCount     int     `json:"student_count"`   // distinct students who paid
	TotalRevenue     float64 `json:"total_revenue"`
	ExpectedPayout   float64 `json:"expected_payout"` // TotalRevenue * PayoutPercentage / 100
	ActualPayout     float64 `json:"actual_payout"`   // already-recorded payouts for this class/month
	NetRemaining     float64 `json:"net_remaining"`   // TotalRevenue - ActualPayout
}
