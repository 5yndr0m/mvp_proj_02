package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// Register godoc
// @Summary      Create a new user account
// @Description  Admin-only. Creates a new STAFF or ADMIN user account.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "New user details"
// @Success      201 {object} models.User
// @Failure      400 {object} fiber.Map "Validation error"
// @Failure      409 {object} fiber.Map "Username or email already in use"
// @Failure      500 {object} fiber.Map "Server error"
// @Security     BearerAuth
// @Router       /admin/register [post]
func Register(c fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Check for duplicate username or email before attempting insert
	var existing models.User
	if err := database.DB.Where("user_name = ? OR email = ?", req.Username, req.Email).First(&existing).Error; err == nil {
		return c.Status(409).JSON(fiber.Map{"error": "Username or email already in use"})
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not hash password"})
	}

	user := models.User{
		UserName:             req.Username,
		PasswordHash:         hashedPassword,
		Name:                 req.Name,
		Email:                req.Email,
		Role:                 req.Role,
		ContactNumber:        req.ContactNumber,
		CommissionPercentage: req.CommissionPercentage,
		Status:               models.UserStatusActive,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create user"})
	}

	// Return user without password hash
	user.PasswordHash = ""
	return c.Status(201).JSON(user)
}

// Login godoc
// @Summary      Authenticate a user
// @Description  Validates credentials and returns a signed JWT token. Include the token as "Bearer <token>" in the Authorization header for all subsequent requests.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Login credentials"
// @Success      200 {object} dto.LoginResponse
// @Failure      400 {object} fiber.Map "Invalid request"
// @Failure      401 {object} fiber.Map "Invalid credentials"
// @Failure      403 {object} fiber.Map "Account inactive"
// @Failure      500 {object} fiber.Map "Server error"
// @Router       /auth/login [post]
func Login(c fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var user models.User
	if err := database.DB.Where("user_name = ?", req.Username).First(&user).Error; err != nil {
		// Intentionally vague — don't reveal whether the username exists
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if user.Status == models.UserStatusInactive {
		return c.Status(403).JSON(fiber.Map{"error": "Account is inactive. Contact an administrator."})
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.JSON(dto.LoginResponse{
		Token:    token,
		Role:     user.Role,
		Username: user.UserName,
		UserID:   user.ID.String(),
	})
}
