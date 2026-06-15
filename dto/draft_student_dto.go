package dto

import (
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/models"
)

type DraftStudentSubmissionRequest struct {
	FullName                string  `json:"full_name" validate:"required,min=2,max=255"`
	NICNo                   *string `json:"nic_no,omitempty" validate:"omitempty,max=20"`
	Occupation              *string `json:"occupation,omitempty" validate:"omitempty,max=255"`
	Gender                  string  `json:"gender" validate:"required,oneof=M F"`
	DateOfBirth             string  `json:"date_of_birth" validate:"required"` // YYYY-MM-DD
	Address                 string  `json:"address" validate:"required,min=10,max=1000"`
	HomeContact             string  `json:"home_contact" validate:"required,min=10,max=20"`
	GuardianName            string  `json:"guardian_name" validate:"required,min=2,max=255"`
	GuardianContact         string  `json:"guardian_contact" validate:"required,min=10,max=20"`
	GuardianEmail           string  `json:"guardian_email" validate:"required,email,max=255"`
	GuardianEmailConsent    bool    `json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool    `json:"guardian_whatsapp_consent"`
	PreferredClassType      *string `json:"preferred_class_type,omitempty" validate:"omitempty,max=255"`
	AdditionalNotes         *string `json:"additional_notes,omitempty" validate:"omitempty,max=2000"`
	RegistrationToken       *string `json:"registration_token,omitempty"`
}

type DraftStudentReviewRequest struct {
	Status      string    `json:"status" validate:"required,oneof=approved rejected"`
	ReviewNotes *string   `json:"review_notes,omitempty" validate:"omitempty,max=1000"`
	AdmissionNo *string   `json:"admission_no,omitempty"` // Required if approving
	ReviewedBy  uuid.UUID `json:"reviewed_by" validate:"required"`
}

type DraftStudentApprovalRequest struct {
	AdmissionNo               string    `json:"admission_no" validate:"required,min=1,max=20"`
	AdmissionFeePaid          bool      `json:"admission_fee_paid"`
	AdmissionFeeAmount        *float64  `json:"admission_fee_amount,omitempty"`
	AdmissionFeePaymentMethod *string   `json:"admission_fee_payment_method,omitempty"`
	AdmissionFeeNotes         *string   `json:"admission_fee_notes,omitempty"`
	RegistrationDate          *string   `json:"registration_date,omitempty"` // YYYY-MM-DD, defaults to today
	AuthorizedBy              uuid.UUID `json:"authorized_by" validate:"required"`
	ReviewNotes               *string   `json:"review_notes,omitempty"`
}

type DraftStudentResponse struct {
	ID                      uuid.UUID       `json:"id"`
	FullName                string          `json:"full_name"`
	NICNo                   *string         `json:"nic_no,omitempty"`
	Occupation              *string         `json:"occupation,omitempty"`
	Gender                  string          `json:"gender"`
	DateOfBirth             string          `json:"date_of_birth"` // YYYY-MM-DD format
	Address                 string          `json:"address"`
	HomeContact             string          `json:"home_contact"`
	GuardianName            string          `json:"guardian_name"`
	GuardianContact         string          `json:"guardian_contact"`
	GuardianEmail           string          `json:"guardian_email"`
	GuardianEmailConsent    bool            `json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool            `json:"guardian_whatsapp_consent"`
	PreferredClassType      *string         `json:"preferred_class_type,omitempty"`
	AdditionalNotes         *string         `json:"additional_notes,omitempty"`
	Status                  string          `json:"status"`
	SubmissionDate          string          `json:"submission_date"` // ISO format
	ReviewedAt              *string         `json:"reviewed_at,omitempty"`
	ReviewNotes             *string         `json:"review_notes,omitempty"`
	CreatedStudentID        *uuid.UUID      `json:"created_student_id,omitempty"`
	ReviewedByUser          *models.User    `json:"reviewed_by_user,omitempty"`
	CreatedStudent          *models.Student `json:"created_student,omitempty"`
}

type RegistrationFormConfigResponse struct {
	PublicFormURL     string        `json:"public_form_url"`
	QRCodeURL         string        `json:"qr_code_url"`
	RegistrationToken string        `json:"registration_token"`
	InstituteInfo     InstituteInfo `json:"institute_info"`
}

type InstituteInfo struct {
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
	Website     *string `json:"website,omitempty"`
	Description *string `json:"description,omitempty"`
}

type DraftStudentListResponse struct {
	DraftStudents []DraftStudentResponse `json:"draft_students"`
	Total         int                    `json:"total"`
	PendingCount  int                    `json:"pending_count"`
	ApprovedCount int                    `json:"approved_count"`
	RejectedCount int                    `json:"rejected_count"`
}
