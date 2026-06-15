package models

import (
	"time"

	"github.com/google/uuid"
)

// Class represents a course conducted by a teacher for a specific subject.
// A teacher can have multiple classes (e.g. two ballet classes on different days).
// PayoutPercentage is the agreed cut the teacher receives from collected fees for this class.
type Class struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Name             string  `gorm:"type:varchar(255);not null" json:"name"`
	BaseMonthlyFee   float64 `gorm:"type:decimal(10,2);not null;check:chk_class_fee,base_monthly_fee >= 0" json:"base_monthly_fee"`
	PayoutPercentage float64 `gorm:"type:decimal(10,2);not null;check:chk_class_pct,payout_percentage > 0 AND payout_percentage <= 100" json:"payout_percentage"`
	Status           string  `gorm:"type:varchar(50);not null;default:'ACTIVE'" json:"status"`

	TeacherID uuid.UUID `gorm:"type:uuid;not null" json:"teacher_id"`
	SubjectID uuid.UUID `gorm:"type:uuid;not null" json:"subject_id"`
	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Teacher       *Teacher `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Subject       *Subject `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	CreatedByUser *User    `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
