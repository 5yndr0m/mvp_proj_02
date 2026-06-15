package middleware

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func setupRoleTestApp(role string) *fiber.App {
	app := fiber.New()
	// Simulate what JWTMiddleware would set
	app.Use(func(c fiber.Ctx) error {
		if role != "" {
			c.Locals("role", role)
		}
		return c.Next()
	})
	app.Get("/admin", AdminOnly, func(c fiber.Ctx) error {
		return c.SendString("admin access granted")
	})
	return app
}

func TestAdminOnly_WithAdminRole(t *testing.T) {
	app := setupRoleTestApp("ADMIN")

	req := httptest.NewRequest("GET", "/admin", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200 for ADMIN role, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "admin access granted" {
		t.Errorf("Unexpected response body: %s", body)
	}
}

func TestAdminOnly_WithStaffRole(t *testing.T) {
	app := setupRoleTestApp("STAFF")

	req := httptest.NewRequest("GET", "/admin", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 403 {
		t.Errorf("Expected 403 for STAFF role, got %d", resp.StatusCode)
	}
}

func TestAdminOnly_NoRoleSet(t *testing.T) {
	app := setupRoleTestApp("") // role not set in locals

	req := httptest.NewRequest("GET", "/admin", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 403 {
		t.Errorf("Expected 403 when role is not set, got %d", resp.StatusCode)
	}
}

func TestAdminOnly_InvalidRole(t *testing.T) {
	for _, role := range []string{"SUPERUSER", "ROOT", "MODERATOR", "admin"} {
		app := setupRoleTestApp(role)

		req := httptest.NewRequest("GET", "/admin", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 403 {
			t.Errorf("Expected 403 for role %q, got %d", role, resp.StatusCode)
		}
	}
}

func TestAdminOnly_LowercaseAdmin(t *testing.T) {
	// Role check is case-sensitive — "admin" must not grant access
	app := setupRoleTestApp("admin")

	req := httptest.NewRequest("GET", "/admin", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 403 {
		t.Errorf("Expected 403 for lowercase 'admin' role (case-sensitive check), got %d", resp.StatusCode)
	}
}
