package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserName             string  `gorm:"type:varchar(255);not null;unique" json:"username"`
	PasswordHash         string  `gorm:"type:varchar(255);not null" json:"-"` // never expose in JSON
	Role                 string  `gorm:"type:varchar(50);not null;default:'STAFF'" json:"role"`
	Name                 string  `gorm:"type:varchar(255);not null" json:"name"`
	Email                string  `gorm:"type:varchar(255);unique;not null" json:"email"`
	ContactNumber        string  `gorm:"type:varchar(20);not null" json:"contact_number"`
	CommissionPercentage float64 `gorm:"type:decimal(10,2);not null;default:0" json:"commission_percentage"`
	Status               string  `gorm:"type:varchar(50);not null;default:'ACTIVE'" json:"status"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
