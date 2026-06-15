package utils

import (
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "Admin@1234"

	// Test password hashing
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf("Failed to hash password: %v", err)
	}

	if hash == password {
		t.Error("Hashed password should not be equal to the original password")
	}

	// Test correct password
	match := CheckPasswordHash(password, hash)
	if !match {
		t.Error("Password should match it's hash")
	}

	// Test incorrect password
	wrongMatch := CheckPasswordHash("WrongPassword", hash)
	if wrongMatch {
		t.Error("Wrong Password should not match the hash")
	}
}
