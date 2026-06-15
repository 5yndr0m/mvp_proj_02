package dto

import "time"

// Email sending request DTOs

type SendPaymentReceiptEmailRequest struct {
	StudentID     string  `json:"student_id" validate:"required,uuid"`
	Amount        float64 `json:"amount" validate:"required,min=0"`
	PaymentDate   string  `json:"payment_date" validate:"required"` // YYYY-MM-DD
	PaymentMethod string  `json:"payment_method" validate:"required"`
	ClassName     string  `json:"class_name,omitempty"`
}

type SendClassCancellationEmailRequest struct {
	ClassID          string `json:"class_id" validate:"required,uuid"`
	CancellationDate string `json:"cancellation_date" validate:"required"` // YYYY-MM-DD
	Reason           string `json:"reason" validate:"required"`
}

type SendCustomEmailRequest struct {
	Recipients []string `json:"recipients" validate:"required,min=1"`
	Subject    string   `json:"subject" validate:"required,max=500"`
	Body       string   `json:"body" validate:"required"`
	IsHTML     bool     `json:"is_html"`
}

type SendMonthlySummaryEmailRequest struct {
	StudentID string `json:"student_id" validate:"required,uuid"`
	Month     string `json:"month" validate:"required"` // YYYY-MM
}

type SendBulkAnnouncementRequest struct {
	Subject       string   `json:"subject" validate:"required,max=500"`
	Body          string   `json:"body" validate:"required"`
	IsHTML        bool     `json:"is_html"`
	Recipients    []string `json:"recipients,omitempty"` // If empty, send to all with consent
	ClassIDs      []string `json:"class_ids,omitempty"`  // Send to specific classes
	OnlyWithEmail bool     `json:"only_with_email"`      // Only send to guardians with email consent
}

// Email log response DTOs

type EmailLogResponse struct {
	ID             string    `json:"id"`
	RecipientEmail string    `json:"recipient_email"`
	RecipientType  string    `json:"recipient_type"`
	RecipientID    *string   `json:"recipient_id,omitempty"`
	Subject        string    `json:"subject"`
	EmailType      string    `json:"email_type"`
	Purpose        string    `json:"purpose"`
	Status         string    `json:"status"`
	SentAt         *string   `json:"sent_at,omitempty"`
	DeliveredAt    *string   `json:"delivered_at,omitempty"`
	ErrorMessage   string    `json:"error_message,omitempty"`
	RetryCount     int       `json:"retry_count"`
	SentByName     string    `json:"sent_by_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type EmailStatsResponse struct {
	TotalEmails    int64   `json:"total_emails"`
	SentEmails     int64   `json:"sent_emails"`
	FailedEmails   int64   `json:"failed_emails"`
	PendingEmails  int64   `json:"pending_emails"`
	SuccessRate    float64 `json:"success_rate"`
	LastWeekCount  int64   `json:"last_week_count"`
	LastMonthCount int64   `json:"last_month_count"`
}

// Guardian communication preferences

type GuardianCommunicationResponse struct {
	StudentID         string  `json:"student_id"`
	StudentName       string  `json:"student_name"`
	GuardianName      string  `json:"guardian_name"`
	GuardianEmail     string  `json:"guardian_email"`
	GuardianContact   string  `json:"guardian_contact"`
	EmailConsent      bool    `json:"email_consent"`
	WhatsAppConsent   bool    `json:"whatsapp_consent"`
	LastEmailSent     *string `json:"last_email_sent,omitempty"`
	LastWhatsAppSent  *string `json:"last_whatsapp_sent,omitempty"`
	TotalEmailsSent   int64   `json:"total_emails_sent"`
	TotalWhatsAppSent int64   `json:"total_whatsapp_sent"`
}

type UpdateCommunicationPreferencesRequest struct {
	StudentID       string `json:"student_id" validate:"required,uuid"`
	EmailConsent    *bool  `json:"email_consent,omitempty"`
	WhatsAppConsent *bool  `json:"whatsapp_consent,omitempty"`
}

// Bulk email management

type BulkEmailJob struct {
	ID              string    `json:"id"`
	Subject         string    `json:"subject"`
	Body            string    `json:"body"`
	IsHTML          bool      `json:"is_html"`
	TotalRecipients int       `json:"total_recipients"`
	EmailsSent      int       `json:"emails_sent"`
	EmailsFailed    int       `json:"emails_failed"`
	Status          string    `json:"status"` // QUEUED, PROCESSING, COMPLETED, FAILED
	CreatedBy       string    `json:"created_by"`
	CreatedByName   string    `json:"created_by_name"`
	CreatedAt       time.Time `json:"created_at"`
	CompletedAt     *string   `json:"completed_at,omitempty"`
	ErrorMessage    string    `json:"error_message,omitempty"`
}

// Email template DTOs

type EmailTemplate struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`  // payment_receipt, class_cancellation, monthly_summary, etc.
	Subject   string    `json:"subject"`   // Template for email subject
	Body      string    `json:"body"`      // Template for email body (markdown/html)
	Variables []string  `json:"variables"` // Available variables for substitution
	IsHTML    bool      `json:"is_html"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateEmailTemplateRequest struct {
	Name      string   `json:"name" validate:"required,max=255"`
	Category  string   `json:"category" validate:"required"`
	Subject   string   `json:"subject" validate:"required,max=500"`
	Body      string   `json:"body" validate:"required"`
	Variables []string `json:"variables,omitempty"`
	IsHTML    bool     `json:"is_html"`
}

type UpdateEmailTemplateRequest struct {
	Name      *string  `json:"name,omitempty"`
	Category  *string  `json:"category,omitempty"`
	Subject   *string  `json:"subject,omitempty"`
	Body      *string  `json:"body,omitempty"`
	Variables []string `json:"variables,omitempty"`
	IsHTML    *bool    `json:"is_html,omitempty"`
	IsActive  *bool    `json:"is_active,omitempty"`
}

// Email preview and testing

type PreviewEmailRequest struct {
	Subject   string                 `json:"subject" validate:"required"`
	Body      string                 `json:"body" validate:"required"`
	IsHTML    bool                   `json:"is_html"`
	Variables map[string]interface{} `json:"variables,omitempty"` // Sample data for preview
}

type PreviewEmailResponse struct {
	Subject       string   `json:"subject"`
	Body          string   `json:"body"`
	RenderedAt    string   `json:"rendered_at"`
	VariablesUsed []string `json:"variables_used"`
}

type TestEmailRequest struct {
	TestEmail string                 `json:"test_email" validate:"required,email"`
	Subject   string                 `json:"subject" validate:"required"`
	Body      string                 `json:"body" validate:"required"`
	IsHTML    bool                   `json:"is_html"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}
