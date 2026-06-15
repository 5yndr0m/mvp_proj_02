package models

import (
	"time"

	"github.com/google/uuid"
)

type Student struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	AdmissionNo     string    `gorm:"type:varchar(20);not null;unique" json:"admission_no"`
	FullName        string    `gorm:"type:varchar(255);not null" json:"fullname"`
	NICNo           *string   `gorm:"type:varchar(20)" json:"nic_no,omitempty"`
	Occupation      *string   `gorm:"type:varchar(255)" json:"occupation,omitempty"`
	Gender          string    `gorm:"type:char(1);not null" json:"gender"` // M or F
	DateOfBirth     time.Time `gorm:"type:date;not null" json:"date_of_birth"`
	Address         string    `gorm:"type:text;not null" json:"address"`
	HomeContact     string    `gorm:"type:varchar(20);not null" json:"home_contact"`
	GuardianName    string    `gorm:"type:varchar(255);not null" json:"guardian_name"`
	GuardianContact string    `gorm:"type:varchar(20);not null" json:"guardian_contact"`
	GuardianEmail   string    `gorm:"type:varchar(255);not null" json:"guardian_email"`

	// Guardian communication permissions
	GuardianEmailConsent    bool `gorm:"type:boolean;not null;default:false" json:"guardian_email_consent"`
	GuardianWhatsAppConsent bool `gorm:"type:boolean;not null;default:false" json:"guardian_whatsapp_consent"`

	AdmissionFeePaid bool      `gorm:"type:boolean;not null;default:false" json:"admission_fee_paid"`
	RegistrationDate time.Time `gorm:"type:date;not null" json:"registration_date"`

	AdmissionFeeAmount        *float64 `gorm:"type:decimal(10,2)" json:"admission_fee_amount,omitempty"`
	AdmissionFeePaymentMethod *string  `gorm:"type:varchar(50)" json:"admission_fee_payment_method,omitempty"`
	AdmissionFeeNotes         *string  `gorm:"type:text" json:"admission_fee_notes,omitempty"`

	// The staff member who reviewed and authorized the admission form
	AuthorizedBy uuid.UUID `gorm:"type:uuid;not null" json:"authorized_by"`
	CreatedBy    uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	AuthorizedByUser *User `gorm:"foreignKey:AuthorizedBy" json:"authorized_by_user,omitempty"`
	CreatedByUser    *User `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
