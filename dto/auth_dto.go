package dto

type RegisterRequest struct {
	Username             string  `json:"username" validate:"required,min=4"`
	Password             string  `json:"password" validate:"required,min=8"`
	Name                 string  `json:"name" validate:"required"`
	Email                string  `json:"email" validate:"required,email"`
	Role                 string  `json:"role" validate:"required,oneof=ADMIN STAFF"`
	ContactNumber        string  `json:"contact_number" validate:"required"`
	CommissionPercentage float64 `json:"commission_percentage" validate:"gte=0,lte=100"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	Role     string `json:"role"`
	Username string `json:"username"`
	UserID   string `json:"user_id"`
}
