package handlers

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/middleware"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

func setupAuthApp() *fiber.App {
	app := fiber.New()
	app.Post("/api/auth/login", Login)
	app.Post("/api/admin/register", middleware.JWTMiddleware, middleware.AdminOnly, Register)
	return app
}

func seedUser(t *testing.T, username, password, role, status string) models.User {
	t.Helper()
	hash, err := utils.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}
	user := models.User{
		UserName:      username,
		PasswordHash:  hash,
		Name:          "Test " + username,
		Email:         username + "@testdomain.com",
		Role:          role,
		ContactNumber: "0771234567",
		Status:        status,
	}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("Failed to seed user %q: %v", username, err)
	}
	t.Cleanup(func() {
		database.DB.Unscoped().Delete(&user)
	})
	return user
}

// --- Login tests ---

func TestLogin_Success(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	user := seedUser(t, "login_ok_user", "Password123!", "STAFF", models.UserStatusActive)

	body, _ := json.Marshal(dto.LoginRequest{Username: user.UserName, Password: "Password123!"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result dto.LoginResponse
	json.NewDecoder(resp.Body).Decode(&result)
	if result.Token == "" {
		t.Error("Expected non-empty token in response")
	}
	if result.Username != user.UserName {
		t.Errorf("Expected username %q, got %q", user.UserName, result.Username)
	}
	if result.Role != "STAFF" {
		t.Errorf("Expected role STAFF, got %q", result.Role)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	user := seedUser(t, "login_badpass_user", "Password123!", "STAFF", models.UserStatusActive)

	body, _ := json.Marshal(dto.LoginRequest{Username: user.UserName, Password: "WrongPassword"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for wrong password, got %d", resp.StatusCode)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	body, _ := json.Marshal(dto.LoginRequest{Username: "nonexistent_xyz_user", Password: "Password123!"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for non-existent user, got %d", resp.StatusCode)
	}
}

func TestLogin_InactiveUser(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	user := seedUser(t, "login_inactive_user", "Password123!", "STAFF", models.UserStatusInactive)

	body, _ := json.Marshal(dto.LoginRequest{Username: user.UserName, Password: "Password123!"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 403 {
		t.Errorf("Expected 403 for inactive user, got %d", resp.StatusCode)
	}
}

func TestLogin_MissingUsername(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	body, _ := json.Marshal(map[string]string{"password": "Password123!"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing username, got %d", resp.StatusCode)
	}
}

func TestLogin_MissingPassword(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	body, _ := json.Marshal(map[string]string{"username": "someuser"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing password, got %d", resp.StatusCode)
	}
}

func TestLogin_ResponseDoesNotExposePasswordHash(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	user := seedUser(t, "login_nohash_user", "Password123!", "ADMIN", models.UserStatusActive)

	body, _ := json.Marshal(dto.LoginRequest{Username: user.UserName, Password: "Password123!"})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)

	var raw map[string]any
	json.NewDecoder(resp.Body).Decode(&raw)
	if _, exposed := raw["password_hash"]; exposed {
		t.Error("Response must not contain password_hash")
	}
}

// --- Register tests ---

func TestRegister_WithoutAuth(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	body, _ := json.Marshal(dto.RegisterRequest{
		Username: "noauth_user", Password: "Password123!", Name: "No Auth",
		Email: "noauth@test.com", Role: "STAFF", ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 without auth header, got %d", resp.StatusCode)
	}
}

func TestRegister_WithStaffAuth(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	staffUser := seedUser(t, "staff_reg_test", "Password123!", "STAFF", models.UserStatusActive)
	token := makeStaffToken(staffUser.ID.String())

	body, _ := json.Marshal(dto.RegisterRequest{
		Username: "new_by_staff", Password: "Password123!", Name: "New User",
		Email: "newbystaff@test.com", Role: "STAFF", ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp := testReq(t, app, req)
	if resp.StatusCode != 403 {
		t.Errorf("Expected 403 for STAFF attempting register, got %d", resp.StatusCode)
	}
}

func TestRegister_Success(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	admin := seedUser(t, "admin_for_register", "Admin123!", "ADMIN", models.UserStatusActive)
	token := makeAdminToken(admin.ID.String())

	uniqueUsername := "new_staff_" + admin.ID.String()[:8]
	body, _ := json.Marshal(dto.RegisterRequest{
		Username:      uniqueUsername,
		Password:      "Password123!",
		Name:          "New Staff Member",
		Email:         uniqueUsername + "@test.com",
		Role:          "STAFF",
		ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp := testReq(t, app, req)
	if resp.StatusCode != 201 {
		t.Errorf("Expected 201, got %d", resp.StatusCode)
	}

	t.Cleanup(func() {
		database.DB.Unscoped().Where("user_name = ?", uniqueUsername).Delete(&models.User{})
	})
}

func TestRegister_DuplicateUsername(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	admin := seedUser(t, "admin_for_dup", "Admin123!", "ADMIN", models.UserStatusActive)
	existing := seedUser(t, "dup_username_target", "Password123!", "STAFF", models.UserStatusActive)
	token := makeAdminToken(admin.ID.String())

	body, _ := json.Marshal(dto.RegisterRequest{
		Username:      existing.UserName,
		Password:      "Password123!",
		Name:          "Duplicate",
		Email:         "unique_dup_email@test.com",
		Role:          "STAFF",
		ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp := testReq(t, app, req)
	if resp.StatusCode != 409 {
		t.Errorf("Expected 409 for duplicate username, got %d", resp.StatusCode)
	}
}

func TestRegister_InvalidRole(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	admin := seedUser(t, "admin_for_badrole", "Admin123!", "ADMIN", models.UserStatusActive)
	token := makeAdminToken(admin.ID.String())

	body, _ := json.Marshal(dto.RegisterRequest{
		Username:      "badrole_user",
		Password:      "Password123!",
		Name:          "Bad Role",
		Email:         "badrole@test.com",
		Role:          "SUPERUSER", // not a valid role
		ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for invalid role, got %d", resp.StatusCode)
	}
}

func TestRegister_PasswordNotReturnedInResponse(t *testing.T) {
	connectTestDB(t)
	app := setupAuthApp()

	admin := seedUser(t, "admin_nopw_check", "Admin123!", "ADMIN", models.UserStatusActive)
	token := makeAdminToken(admin.ID.String())

	uniqueUsername := "nopw_" + admin.ID.String()[:8]
	body, _ := json.Marshal(dto.RegisterRequest{
		Username:      uniqueUsername,
		Password:      "Password123!",
		Name:          "No PW Expose",
		Email:         uniqueUsername + "@test.com",
		Role:          "STAFF",
		ContactNumber: "0771234567",
	})
	req := httptest.NewRequest("POST", "/api/admin/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp := testReq(t, app, req)

	var raw map[string]any
	json.NewDecoder(resp.Body).Decode(&raw)
	if _, exposed := raw["password_hash"]; exposed {
		t.Error("Register response must not expose password_hash")
	}

	t.Cleanup(func() {
		database.DB.Unscoped().Where("user_name = ?", uniqueUsername).Delete(&models.User{})
	})
}
