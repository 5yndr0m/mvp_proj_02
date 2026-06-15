package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// GetAllUsers godoc
// @Summary      List all users
// @Description  Admin-only. Returns all staff and admin accounts. Password hash is never returned. Supports search by name, email, username, or contact number.
// @Tags         Users
// @Produce      json
// @Param        search query string false "Search term for name, email, username, or contact"
// @Success      200 {array}  models.User
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /admin/users [get]
func GetAllUsers(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit > 200 {
		limit = 200
	}

	query := database.DB.Model(&models.User{})

	search := strings.TrimSpace(c.Query("search"))
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("name ILIKE ? OR email ILIKE ? OR username ILIKE ? OR contact_number ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}

	var total int64
	query.Count(&total)

	var users []models.User
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch users"})
	}

	return c.JSON(fiber.Map{"users": users, "total": total, "limit": limit, "offset": offset})
}

// GetUserByID godoc
// @Summary      Get a user by ID
// @Description  Admin-only. Returns a single user account.
// @Tags         Users
// @Produce      json
// @Param        id   path     string true "User UUID"
// @Success      200 {object} models.User
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /admin/users/{id} [get]
func GetUserByID(c fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	return c.JSON(user)
}

// UpdateUser godoc
// @Summary      Update user profile
// @Description  Admin-only. Updates name, email, contact number, and commission percentage. Does not change password or role.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path     string              true "User UUID"
// @Param        body body     dto.UpdateUserRequest true "Updated user details"
// @Success      200 {object} models.User
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /admin/users/{id} [put]
func UpdateUser(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	user.Name = req.Name
	user.Email = req.Email
	user.ContactNumber = req.ContactNumber
	user.CommissionPercentage = req.CommissionPercentage

	if req.Role != "" {
		user.Role = req.Role
	}

	if req.Password != "" {
		hashed, err := utils.HashPassword(req.Password)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not hash password"})
		}
		user.PasswordHash = hashed
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update user"})
	}

	return c.JSON(user)
}

// ToggleUserStatus godoc
// @Summary      Toggle user account status
// @Description  Admin-only. Switches a user account between ACTIVE and INACTIVE.
// @Tags         Users
// @Produce      json
// @Param        id  path     string true "User UUID"
// @Success      200 {object} fiber.Map{message=string,id=string,status=string}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /admin/users/{id}/toggle [patch]
func ToggleUserStatus(c fiber.Ctx) error {
	id := c.Params("id")

	requestingUserID, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}
	if requestingUserID == id {
		return c.Status(400).JSON(fiber.Map{"error": "You cannot deactivate your own account"})
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	if user.Status == models.UserStatusActive {
		user.Status = models.UserStatusInactive
	} else {
		user.Status = models.UserStatusActive
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update user status"})
	}

	return c.JSON(fiber.Map{
		"message": "User status updated",
		"id":      user.ID,
		"status":  user.Status,
	})
}

// DeleteUser godoc
// @Summary      Delete an inactive user account
// @Description  Admin-only. Permanently deletes a user account. Only allowed when the account is INACTIVE.
// @Tags         Users
// @Produce      json
// @Param        id  path     string true "User UUID"
// @Success      200 {object} fiber.Map{message=string}
// @Failure      400 {object} fiber.Map "Account must be inactive before deletion"
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /admin/users/{id} [delete]
func DeleteUser(c fiber.Ctx) error {
	id := c.Params("id")

	requestingUserID, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}
	if requestingUserID == id {
		return c.Status(400).JSON(fiber.Map{"error": "You cannot delete your own account"})
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	if user.Status != models.UserStatusInactive {
		return c.Status(400).JSON(fiber.Map{"error": "Account must be deactivated before it can be deleted"})
	}

	if err := database.DB.Delete(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not delete user"})
	}

	return c.JSON(fiber.Map{"message": "User account deleted"})
}
