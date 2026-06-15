package dto

type GenerateFinancialSummaryRequest struct {
	BillingMonth string `json:"billing_month" validate:"required"` // YYYY-MM
}
