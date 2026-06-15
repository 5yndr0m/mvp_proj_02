package dto

import "github.com/google/uuid"

type StudentRegisterRequest struct {
	AdmissionNo             string    `json:"admission_no" validate:"required"`
	FullName                string    `json:"full_name" validate:"required"`
	NICNo                   *string   `json:"nic_no,omitempty"`
	Occupation              *string   `json:"occupation,omitempty"`
	Gender                  string    `json:"gender" validate:"required,oneof=M F"`
	DateOfBirth             string    `json:"date_of_birth" validate:"required"` // YYYY-MM-DD
	Address                 string    `json:"address" validate:"required"`
	HomeContact             string    `json:"home_contact" validate:"required"`
	GuardianName            string    `json:"guardian_name" validate:"required"`
	GuardianContact         string    `json:"guardian_contact" validate:"required"`
	GuardianEmail           string    `json:"guardian_email" validate:"required,email"`
	GuardianEmailConsent    bool      `json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool      `json:"guardian_whatsapp_consent"`
	AdmissionFeePaid        bool      `json:"admission_fee_paid"`
	AuthorizedBy            uuid.UUID `json:"authorized_by" validate:"required"`
	RegistrationDate        string    `json:"registration_date"` // YYYY-MM-DD, defaults to today
}

type UpdateStudentRequest struct {
	FullName                string  `json:"full_name" validate:"required"`
	NICNo                   *string `json:"nic_no,omitempty"`
	Occupation              *string `json:"occupation,omitempty"`
	Address                 string  `json:"address" validate:"required"`
	HomeContact             string  `json:"home_contact" validate:"required"`
	GuardianName            string  `json:"guardian_name" validate:"required"`
	GuardianContact         string  `json:"guardian_contact" validate:"required"`
	GuardianEmail           string  `json:"guardian_email" validate:"required,email"`
	GuardianEmailConsent    bool    `json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool    `json:"guardian_whatsapp_consent"`
}

type UpdateAdmissionFeeRequest struct {
	AdmissionFeePaid   bool     `json:"admission_fee_paid" validate:"required"`
	AdmissionFeeAmount *float64 `json:"admission_fee_amount,omitempty"`
	PaymentMethod      *string  `json:"payment_method,omitempty"`
	Notes              *string  `json:"notes,omitempty"`
}
