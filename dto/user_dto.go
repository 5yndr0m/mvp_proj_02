package dto

type UpdateUserRequest struct {
	Name                 string  `json:"name" validate:"required"`
	Email                string  `json:"email" validate:"required,email"`
	ContactNumber        string  `json:"contact_number" validate:"required"`
	CommissionPercentage float64 `json:"commission_percentage" validate:"gte=0,lte=100"`
	Password             string  `json:"password,omitempty" validate:"omitempty,min=8"`
	Role                 string  `json:"role,omitempty" validate:"omitempty,oneof=ADMIN STAFF"`
}
