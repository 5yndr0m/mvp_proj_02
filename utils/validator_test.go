package utils

import "testing"

// testRequired is used to verify required field validation.
type testRequired struct {
	Name string `validate:"required"`
}

// testEmail is used to verify email format validation.
type testEmail struct {
	Email string `validate:"required,email"`
}

// testOneof is used to verify oneof constraint validation.
type testOneof struct {
	Role string `validate:"required,oneof=ADMIN STAFF"`
}

// testMinLength is used to verify min length constraint validation.
type testMinLength struct {
	Username string `validate:"required,min=4"`
	Password string `validate:"required,min=8"`
}

// testMultiple is used to verify multiple validation errors at once.
type testMultiple struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Role  string `validate:"required,oneof=ADMIN STAFF"`
}

// testRange is used to verify numeric range validation.
type testRange struct {
	Percentage float64 `validate:"gte=0,lte=100"`
}

func TestValidateStruct_Valid(t *testing.T) {
	req := testRequired{Name: "Alice"}
	if errs := ValidateStruct(req); errs != nil {
		t.Errorf("Expected no errors for valid struct, got: %v", errs)
	}
}

func TestValidateStruct_MissingRequired(t *testing.T) {
	req := testRequired{}
	errs := ValidateStruct(req)
	if len(errs) == 0 {
		t.Fatal("Expected validation error for missing required field")
	}
	if errs[0].Field != "Name" {
		t.Errorf("Expected field 'Name', got '%s'", errs[0].Field)
	}
	if errs[0].Tag != "required" {
		t.Errorf("Expected tag 'required', got '%s'", errs[0].Tag)
	}
}

func TestValidateStruct_ValidEmail(t *testing.T) {
	req := testEmail{Email: "user@example.com"}
	if errs := ValidateStruct(req); errs != nil {
		t.Errorf("Expected no errors for valid email, got: %v", errs)
	}
}

func TestValidateStruct_InvalidEmail(t *testing.T) {
	req := testEmail{Email: "not-an-email"}
	errs := ValidateStruct(req)
	if len(errs) == 0 {
		t.Error("Expected validation error for invalid email")
	}
	if errs[0].Tag != "email" {
		t.Errorf("Expected tag 'email', got '%s'", errs[0].Tag)
	}
}

func TestValidateStruct_ValidOneof(t *testing.T) {
	for _, role := range []string{"ADMIN", "STAFF"} {
		if errs := ValidateStruct(testOneof{Role: role}); errs != nil {
			t.Errorf("Expected no errors for role %q, got: %v", role, errs)
		}
	}
}

func TestValidateStruct_InvalidOneof(t *testing.T) {
	req := testOneof{Role: "SUPERUSER"}
	errs := ValidateStruct(req)
	if len(errs) == 0 {
		t.Error("Expected validation error for invalid oneof value")
	}
	if errs[0].Tag != "oneof" {
		t.Errorf("Expected tag 'oneof', got '%s'", errs[0].Tag)
	}
}

func TestValidateStruct_MinLength_TooShort(t *testing.T) {
	req := testMinLength{Username: "ab", Password: "short"}
	errs := ValidateStruct(req)
	if len(errs) == 0 {
		t.Error("Expected errors for too-short fields")
	}
}

func TestValidateStruct_MinLength_Valid(t *testing.T) {
	req := testMinLength{Username: "alice", Password: "password123"}
	if errs := ValidateStruct(req); errs != nil {
		t.Errorf("Expected no errors for valid lengths, got: %v", errs)
	}
}

func TestValidateStruct_MultipleErrors(t *testing.T) {
	req := testMultiple{Name: "", Email: "bad-email", Role: "GOD"}
	errs := ValidateStruct(req)
	if len(errs) < 2 {
		t.Errorf("Expected at least 2 validation errors, got %d", len(errs))
	}
}

func TestValidateStruct_ErrorResponseFields(t *testing.T) {
	req := testRequired{}
	errs := ValidateStruct(req)
	if len(errs) == 0 {
		t.Fatal("Expected errors")
	}
	e := errs[0]
	if e.Field == "" {
		t.Error("ErrorResponse.Field should not be empty")
	}
	if e.Tag == "" {
		t.Error("ErrorResponse.Tag should not be empty")
	}
}

func TestValidateStruct_ValidRange(t *testing.T) {
	for _, pct := range []float64{0, 50, 100} {
		if errs := ValidateStruct(testRange{Percentage: pct}); errs != nil {
			t.Errorf("Expected no errors for percentage %v, got: %v", pct, errs)
		}
	}
}

func TestValidateStruct_InvalidRange(t *testing.T) {
	for _, pct := range []float64{-1, 101} {
		errs := ValidateStruct(testRange{Percentage: pct})
		if len(errs) == 0 {
			t.Errorf("Expected validation error for percentage %v", pct)
		}
	}
}
