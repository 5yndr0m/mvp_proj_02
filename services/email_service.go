package services

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/resend/resend-go/v3"
	"github.com/syetalabs/CMS-Backend/utils"
)

type EmailService struct {
	client      *resend.Client
	fromName    string
	academyName string
}

type EmailAttachment struct {
	Filename string
	Content  []byte
	MimeType string
}

type EmailRequest struct {
	To          []string
	Subject     string
	Body        string
	IsHTML      bool
	Attachments []EmailAttachment
}

func NewEmailService() *EmailService {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		log.Fatal("RESEND_API_KEY environment variable is not set")
	}

	client := resend.NewClient(apiKey)

	return &EmailService{
		client:   client,
		fromName:    getEnvOrDefault("SMTP_FROM_NAME", utils.AcademyName()),
		academyName: utils.AcademyName(),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// withAcademyName replaces hardcoded academy name placeholders with the configured name.
func (e *EmailService) withAcademyName(s string) string {
	return strings.ReplaceAll(s, "International College of Business and Technology", e.academyName)
}

// SendEmail sends an email with optional attachments using Resend v3
func (e *EmailService) SendEmail(req EmailRequest) error {
	// Prepare email parameters
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", e.fromName, os.Getenv("RESEND_FROM_EMAIL")),
		To:      req.To,
		Subject: req.Subject,
	}

	// Set body content
	if req.IsHTML {
		params.Html = req.Body
	} else {
		params.Text = req.Body
	}

	// Add attachments if any
	if len(req.Attachments) > 0 {
		attachments := make([]*resend.Attachment, len(req.Attachments))
		for i, att := range req.Attachments {
			attachments[i] = &resend.Attachment{
				Filename: att.Filename,
				Content:  att.Content,
			}
		}
		params.Attachments = attachments
	}

	// Send email
	_, err := e.client.Emails.Send(params)
	if err != nil {
		return fmt.Errorf("failed to send email via Resend v3: %w", err)
	}

	return nil
}

// SendPaymentReceipt sends a payment receipt to guardian
func (e *EmailService) SendPaymentReceipt(guardianEmail, studentName string, amount float64, pdfContent []byte) error {
	subject := fmt.Sprintf("Payment Receipt - %s", studentName)

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
	<div style="max-width: 600px; margin: 0 auto; padding: 20px;">
		<h2 style="color: #2c3e50;">Payment Receipt</h2>

		<p>Dear Guardian,</p>

		<p>We have successfully received the payment for <strong>%s</strong>.</p>

		<div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin: 20px 0;">
			<p><strong>Amount Paid:</strong> LKR %.2f</p>
			<p><strong>Date:</strong> %s</p>
		</div>

		<p>Please find the detailed receipt attached to this email.</p>

		<p>Thank you for your payment.</p>

		<hr style="margin: 30px 0; border: none; border-top: 1px solid #ddd;">

		<p style="font-size: 12px; color: #666;">
			<strong>International College of Business and Technology</strong><br>
			This is an automated message. Please do not reply to this email.
		</p>
	</div>
</body>
</html>
	`, studentName, amount, time.Now().Format("02 January 2006"))
	body = e.withAcademyName(body)

	req := EmailRequest{
		To:      []string{guardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  true,
		Attachments: []EmailAttachment{
			{
				Filename: fmt.Sprintf("payment_receipt_%s_%s.pdf",
					strings.ReplaceAll(studentName, " ", "_"),
					time.Now().Format("2006-01-02")),
				Content:  pdfContent,
				MimeType: "application/pdf",
			},
		},
	}

	return e.SendEmail(req)
}

// SendClassCancellation sends class cancellation notification
func (e *EmailService) SendClassCancellation(guardianEmail, studentName, className, cancellationDate, reason string) error {
	subject := fmt.Sprintf("Class Cancellation Notice - %s", className)

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
	<div style="max-width: 600px; margin: 0 auto; padding: 20px;">
		<h2 style="color: #e74c3c;">Class Cancellation Notice</h2>

		<p>Dear Guardian,</p>

		<p>We regret to inform you that the following class has been cancelled:</p>

		<div style="background-color: #fff3cd; padding: 15px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #ffc107;">
			<p><strong>Student:</strong> %s</p>
			<p><strong>Class:</strong> %s</p>
			<p><strong>Cancelled Date:</strong> %s</p>
			<p><strong>Reason:</strong> %s</p>
		</div>

		<p>We apologize for any inconvenience caused. If you have any questions, please contact the academy.</p>

		<p>Thank you for your understanding.</p>

		<hr style="margin: 30px 0; border: none; border-top: 1px solid #ddd;">

		<p style="font-size: 12px; color: #666;">
			<strong>International College of Business and Technology</strong><br>
			This is an automated message. Please do not reply to this email.
		</p>
	</div>
</body>
</html>
	`, studentName, className, cancellationDate, reason)
	body = e.withAcademyName(body)

	req := EmailRequest{
		To:      []string{guardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  true,
	}

	return e.SendEmail(req)
}

// SendBulkEmail sends the same email to multiple recipients
func (e *EmailService) SendBulkEmail(recipients []string, subject, body string, isHTML bool, attachments []EmailAttachment) error {
	// Send emails in batches to avoid overwhelming the API
	batchSize := 50

	for i := 0; i < len(recipients); i += batchSize {
		end := min(i+batchSize, len(recipients))

		batch := recipients[i:end]

		req := EmailRequest{
			To:          batch,
			Subject:     subject,
			Body:        body,
			IsHTML:      isHTML,
			Attachments: attachments,
		}

		if err := e.SendEmail(req); err != nil {
			return fmt.Errorf("failed to send bulk email batch %d: %w", i/batchSize+1, err)
		}

		// Small delay between batches
		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

// SendMonthlyPaymentSummary sends monthly payment summary to guardian
func (e *EmailService) SendMonthlyPaymentSummary(guardianEmail, studentName, month string, payments []PaymentSummaryItem, totalAmount float64, pdfContent []byte) error {
	subject := fmt.Sprintf("Monthly Payment Summary - %s (%s)", studentName, month)

	var sb strings.Builder
	for _, payment := range payments {
		fmt.Fprintf(&sb, `
			<tr>
				<td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
				<td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
				<td style="padding: 8px; border-bottom: 1px solid #ddd; text-align: right;">LKR %.2f</td>
			</tr>
		`, payment.Date, payment.Class, payment.Amount)
	}
	paymentRows := sb.String()

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
	<div style="max-width: 600px; margin: 0 auto; padding: 20px;">
		<h2 style="color: #2c3e50;">Monthly Payment Summary</h2>

		<p>Dear Guardian,</p>

		<p>Please find below the payment summary for <strong>%s</strong> for the month of <strong>%s</strong>:</p>

		<table style="width: 100%%; border-collapse: collapse; margin: 20px 0;">
			<thead>
				<tr style="background-color: #f8f9fa;">
					<th style="padding: 10px; border-bottom: 2px solid #ddd; text-align: left;">Date</th>
					<th style="padding: 10px; border-bottom: 2px solid #ddd; text-align: left;">Class</th>
					<th style="padding: 10px; border-bottom: 2px solid #ddd; text-align: right;">Amount</th>
				</tr>
			</thead>
			<tbody>
				%s
			</tbody>
			<tfoot>
				<tr style="background-color: #f8f9fa; font-weight: bold;">
					<td colspan="2" style="padding: 10px; border-top: 2px solid #ddd;">Total</td>
					<td style="padding: 10px; border-top: 2px solid #ddd; text-align: right;">LKR %.2f</td>
				</tr>
			</tfoot>
		</table>

		<p>A detailed PDF summary is attached to this email.</p>

		<p>Thank you.</p>

		<hr style="margin: 30px 0; border: none; border-top: 1px solid #ddd;">

		<p style="font-size: 12px; color: #666;">
			<strong>International College of Business and Technology</strong><br>
			This is an automated message. Please do not reply to this email.
		</p>
	</div>
</body>
</html>
	`, studentName, month, paymentRows, totalAmount)
	body = e.withAcademyName(body)

	req := EmailRequest{
		To:      []string{guardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  true,
		Attachments: []EmailAttachment{
			{
				Filename: fmt.Sprintf("payment_summary_%s_%s.pdf",
					strings.ReplaceAll(studentName, " ", "_"),
					strings.ReplaceAll(month, " ", "_")),
				Content:  pdfContent,
				MimeType: "application/pdf",
			},
		},
	}

	return e.SendEmail(req)
}

// TestEmailConnection tests the email service configuration with enhanced Resend v3 template
func (e *EmailService) TestEmailConnection() error {
	body := `
<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Email Service Test</title>
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
		.container { max-width: 600px; margin: 0 auto; padding: 20px; }
		.header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; text-align: center; border-radius: 8px 8px 0 0; }
		.content { background: #f8f9fa; padding: 30px; border-radius: 0 0 8px 8px; }
		.success-badge { background: #28a745; color: white; padding: 8px 16px; border-radius: 20px; font-weight: bold; display: inline-block; margin-bottom: 20px; }
		.info-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 15px; margin: 20px 0; }
		.info-item { background: white; padding: 15px; border-radius: 5px; border-left: 4px solid #667eea; }
		.footer { text-align: center; margin-top: 30px; padding-top: 20px; border-top: 1px solid #ddd; color: #666; font-size: 12px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>International College of Business and Technology</h1>
			<p>Email Service Test - Resend v3</p>
		</div>
		<div class="content">
			<div class="success-badge">Service Active</div>
			<p>This is a test email to verify that the Resend v3 email service is working correctly for the CMS Academy system.</p>

			<div class="info-grid">
				<div class="info-item">
					<strong>Service Version</strong><br>
					Resend API v3
				</div>
				<div class="info-item">
					<strong>Test Time</strong><br>
					` + time.Now().Format("02 January 2006, 15:04:05") + `
				</div>
				<div class="info-item">
					<strong>System</strong><br>
					CMS Academy Backend
				</div>
				<div class="info-item">
					<strong>Features</strong><br>
					PDF Attachments, Templates, Tracking
				</div>
			</div>

			<p><strong>Available Email Features:</strong></p>
			<ul>
				<li>Payment Receipt Generation with PDF</li>
				<li>Class Cancellation Notifications</li>
				<li>Custom Email Campaigns</li>
				<li>Email Delivery Tracking</li>
				<li>Guardian Consent Management</li>
			</ul>
		</div>
		<div class="footer">
			<p>Powered by Resend v3 | International College of Business and Technology<br>
			This is an automated test message.</p>
		</div>
	</div>
</body>
</html>`
	body = e.withAcademyName(body)
	req := EmailRequest{
		To:      []string{"sdilanjana18@gmail.com"},
		Subject: "Email Service Test - CMS Academy (Resend v3)",
		Body:    body,
		IsHTML:  true,
	}

	return e.SendEmail(req)
}

// SendEnhancedPaymentReceipt sends a beautifully designed payment receipt using Resend v3 capabilities
func (e *EmailService) SendEnhancedPaymentReceipt(guardianEmail, studentName, className string, amount float64, paymentDate, paymentMethod string, pdfContent []byte) error {
	subject := fmt.Sprintf("Payment Receipt - %s", studentName)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Payment Receipt</title>
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; }
		.container { max-width: 600px; margin: 0 auto; }
		.header { background: linear-gradient(135deg, #28a745 0%%, #20c997 100%%); color: white; padding: 40px 30px; text-align: center; }
		.header h1 { margin: 0; font-size: 28px; }
		.header p { margin: 10px 0 0 0; opacity: 0.9; }
		.content { padding: 40px 30px; background: #f8f9fa; }
		.receipt-card { background: white; border-radius: 12px; padding: 30px; box-shadow: 0 4px 6px rgba(0,0,0,0.07); }
		.amount-highlight { background: #28a745; color: white; padding: 20px; border-radius: 8px; text-align: center; margin: 20px 0; }
		.amount-highlight .currency { font-size: 24px; font-weight: bold; }
		.amount-highlight .amount { font-size: 36px; font-weight: bold; margin-left: 8px; }
		.details-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin: 25px 0; }
		.detail-item { padding: 15px; background: #f8f9fa; border-radius: 6px; border-left: 4px solid #28a745; }
		.detail-label { font-weight: 600; color: #666; font-size: 12px; text-transform: uppercase; margin-bottom: 5px; }
		.detail-value { font-size: 16px; color: #333; }
		.attachment-notice { background: #e7f3ff; border: 1px solid #b8daff; border-radius: 8px; padding: 20px; margin: 20px 0; text-align: center; }
		.footer { background: #343a40; color: white; padding: 30px; text-align: center; }
		.footer h3 { margin: 0 0 10px 0; color: #ffc107; }
		.footer p { margin: 5px 0; opacity: 0.8; }
		.checkmark { width: 60px; height: 60px; background: #28a745; border-radius: 50%%; display: inline-flex; align-items: center; justify-content: center; font-size: 30px; margin-bottom: 20px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<div class="checkmark">✓</div>
			<h1>Payment Received</h1>
			<p>Thank you for your payment</p>
		</div>

		<div class="content">
			<div class="receipt-card">
				<div class="amount-highlight">
					<span class="currency">LKR</span>
					<span class="amount">%.2f</span>
				</div>

				<div class="details-grid">
					<div class="detail-item">
						<div class="detail-label">Student Name</div>
						<div class="detail-value">%s</div>
					</div>
					<div class="detail-item">
						<div class="detail-label">Class</div>
						<div class="detail-value">%s</div>
					</div>
					<div class="detail-item">
						<div class="detail-label">Payment Date</div>
						<div class="detail-value">%s</div>
					</div>
					<div class="detail-item">
						<div class="detail-label">Payment Method</div>
						<div class="detail-value">%s</div>
					</div>
				</div>

				<div class="attachment-notice">
					<strong>Receipt Details</strong><br>
					A detailed PDF receipt has been attached to this email for your records.
				</div>
			</div>
		</div>

		<div class="footer">
			<h3>International College of Business and Technology</h3>
			<p>Empowering professionals since inception</p>
			<p>Thank you for being part of the ICBT family!</p>
			<p style="margin-top: 20px; font-size: 12px;">
				This is an automated receipt. Please save this email and the attached PDF for your records.
			</p>
		</div>
	</div>
</body>
</html>
	`, amount, studentName, className, paymentDate, paymentMethod)
	body = e.withAcademyName(body)

	req := EmailRequest{
		To:      []string{guardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  true,
		Attachments: []EmailAttachment{
			{
				Filename: fmt.Sprintf("payment_receipt_%s_%s.pdf",
					strings.ReplaceAll(studentName, " ", "_"),
					time.Now().Format("2006-01-02")),
				Content:  pdfContent,
				MimeType: "application/pdf",
			},
		},
	}

	return e.SendEmail(req)
}

// SendSimpleEmail sends a simple email without templates
func (e *EmailService) SendSimpleEmail(to []string, subject, body string, isHTML bool) error {
	req := EmailRequest{
		To:      to,
		Subject: subject,
		Body:    body,
		IsHTML:  isHTML,
	}

	return e.SendEmail(req)
}

// SendWelcomeEmail sends a welcome email to new students
func (e *EmailService) SendWelcomeEmail(guardianEmail, studentName, className string) error {
	subject := fmt.Sprintf("Welcome to %s - %s", e.academyName, studentName)

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
	<div style="max-width: 600px; margin: 0 auto; padding: 20px;">
		<h2 style="color: #2c3e50;">Welcome to International College of Business and Technology!</h2>

		<p>Dear Guardian,</p>

		<p>We are delighted to welcome <strong>%s</strong> to our academy!</p>

		<div style="background-color: #e8f5e8; padding: 15px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #28a745;">
			<p><strong>Student:</strong> %s</p>
			<p><strong>Enrolled Class:</strong> %s</p>
			<p><strong>Registration Date:</strong> %s</p>
		</div>

		<p>We look forward to supporting your journey with us. If you have any questions, please don't hesitate to contact us.</p>

		<p>Welcome to the ICBT family!</p>

		<hr style="margin: 30px 0; border: none; border-top: 1px solid #ddd;">

		<p style="font-size: 12px; color: #666;">
			<strong>International College of Business and Technology</strong><br>
			This is an automated message. Please do not reply to this email.
		</p>
	</div>
</body>
</html>
	`, studentName, studentName, className, time.Now().Format("02 January 2006"))
	body = e.withAcademyName(body)

	req := EmailRequest{
		To:      []string{guardianEmail},
		Subject: subject,
		Body:    body,
		IsHTML:  true,
	}

	return e.SendEmail(req)
}

// PaymentSummaryItem represents a payment item for monthly summaries
type PaymentSummaryItem struct {
	Date   string
	Class  string
	Amount float64
}
