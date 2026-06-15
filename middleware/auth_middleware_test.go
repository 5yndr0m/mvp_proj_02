package middleware

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func setupAuthTestApp() *fiber.App {
	app := fiber.New()
	app.Use(JWTMiddleware)
	app.Get("/test", func(c fiber.Ctx) error {
		userID := c.Locals("user_id").(string)
		role := c.Locals("role").(string)
		return c.JSON(fiber.Map{"user_id": userID, "role": role})
	})
	return app
}

func makeTestToken(secret, userID, role string, exp time.Time) string {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     exp.Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

func TestJWTMiddleware_MissingHeader(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	app := setupAuthTestApp()

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for missing header, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware_InvalidHeaderFormat(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	app := setupAuthTestApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Token some-token-here")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for invalid header format, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware_MalformedToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	app := setupAuthTestApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer this.is.not.a.valid.token")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for malformed token, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware_ExpiredToken(t *testing.T) {
	secret := "test-secret"
	os.Setenv("JWT_SECRET", secret)
	app := setupAuthTestApp()

	token := makeTestToken(secret, uuid.New().String(), "ADMIN", time.Now().Add(-time.Hour))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for expired token, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware_WrongSecret(t *testing.T) {
	os.Setenv("JWT_SECRET", "correct-secret")
	app := setupAuthTestApp()

	token := makeTestToken("wrong-secret", uuid.New().String(), "ADMIN", time.Now().Add(time.Hour))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for wrong signing secret, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware_ValidToken(t *testing.T) {
	secret := "test-secret"
	os.Setenv("JWT_SECRET", secret)
	app := setupAuthTestApp()

	userID := uuid.New().String()
	token := makeTestToken(secret, userID, "ADMIN", time.Now().Add(time.Hour))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200 for valid token, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["user_id"] != userID {
		t.Errorf("Expected user_id %s in locals, got %s", userID, body["user_id"])
	}
	if body["role"] != "ADMIN" {
		t.Errorf("Expected role ADMIN in locals, got %s", body["role"])
	}
}

func TestJWTMiddleware_ValidToken_StaffRole(t *testing.T) {
	secret := "test-secret"
	os.Setenv("JWT_SECRET", secret)
	app := setupAuthTestApp()

	token := makeTestToken(secret, uuid.New().String(), "STAFF", time.Now().Add(time.Hour))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200 for valid STAFF token, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["role"] != "STAFF" {
		t.Errorf("Expected role STAFF, got %s", body["role"])
	}
}

func TestJWTMiddleware_EmptyBearerValue(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	app := setupAuthTestApp()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer ")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("Expected 401 for empty Bearer value, got %d", resp.StatusCode)
	}
}
