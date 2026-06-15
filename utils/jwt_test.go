package utils

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateToken_Success(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-123")
	defer os.Unsetenv("JWT_SECRET")

	userID := uuid.New()
	role := "ADMIN"

	token, err := GenerateToken(userID, role)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Error("Expected non-empty token string")
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte("test-secret-key-123"), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("Token is invalid: %v", err)
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("Expected MapClaims")
	}
	if claims["user_id"] != userID.String() {
		t.Errorf("Expected user_id %s, got %v", userID.String(), claims["user_id"])
	}
	if claims["role"] != role {
		t.Errorf("Expected role %s, got %v", role, claims["role"])
	}
}

func TestGenerateToken_NoSecret(t *testing.T) {
	os.Unsetenv("JWT_SECRET")

	_, err := GenerateToken(uuid.New(), "STAFF")
	if err == nil {
		t.Error("Expected error when JWT_SECRET is not set")
	}
}

func TestGenerateToken_StaffRole(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	token, err := GenerateToken(uuid.New(), "STAFF")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	parsed, _ := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte("test-secret"), nil
	})
	claims := parsed.Claims.(jwt.MapClaims)
	if claims["role"] != "STAFF" {
		t.Errorf("Expected role STAFF, got %v", claims["role"])
	}
}

func TestGenerateToken_UserIDStoredAsString(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	userID := uuid.New()
	token, _ := GenerateToken(userID, "ADMIN")

	parsed, _ := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte("test-secret"), nil
	})
	claims := parsed.Claims.(jwt.MapClaims)

	// user_id must be a string, not a uuid.UUID, so type assertion works in handlers
	if _, ok := claims["user_id"].(string); !ok {
		t.Error("Expected user_id claim to be a string type")
	}
}

func TestGenerateToken_ExpiryClaim(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	before := time.Now().Add(71 * time.Hour).Unix()
	token, _ := GenerateToken(uuid.New(), "ADMIN")
	after := time.Now().Add(73 * time.Hour).Unix()

	parsed, _ := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte("test-secret"), nil
	})
	claims := parsed.Claims.(jwt.MapClaims)
	exp := int64(claims["exp"].(float64))

	if exp < before || exp > after {
		t.Errorf("Token expiry %d not within expected range [%d, %d]", exp, before, after)
	}
}

func TestGenerateToken_SigningMethodIsHMAC(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	token, _ := GenerateToken(uuid.New(), "ADMIN")

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte("test-secret"), nil
	})
	if err != nil || !parsed.Valid {
		t.Errorf("Expected token with HMAC signing method, got error: %v", err)
	}
}
