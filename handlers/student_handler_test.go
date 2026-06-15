package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

func setupStudentApp(userID string) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		c.Locals("role", "STAFF")
		return c.Next()
	})
	app.Post("/api/students", RegisterStudent)
	app.Get("/api/students", GetStudents)
	app.Get("/api/students/:id", GetStudentByID)
	app.Put("/api/students/:id", UpdateStudent)
	app.Patch("/api/students/:id/admission-fee", UpdateAdmissionFee)
	return app
}

func validStudentRequest(admissionNo string, authorizedBy uuid.UUID) dto.StudentRegisterRequest {
	return dto.StudentRegisterRequest{
		AdmissionNo:     admissionNo,
		FullName:        "Test Student",
		Gender:          "M",
		DateOfBirth:     "2000-06-15",
		Address:         "123 Test Street",
		HomeContact:     "0771234567",
		GuardianName:    "Test Guardian",
		GuardianContact: "0779876543",
		GuardianEmail:   "guardian@testdomain.com",
		AuthorizedBy:    authorizedBy,
	}
}

// createStudent POSTs a student registration and returns the created student.
// Both the app's user_id local and authorized_by must be valid user UUIDs.
func createStudent(t *testing.T, app *fiber.App, admissionNo string, authorizedBy uuid.UUID) models.Student {
	t.Helper()
	body, _ := json.Marshal(validStudentRequest(admissionNo, authorizedBy))
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 201 {
		t.Fatalf("createStudent expected 201, got %d", resp.StatusCode)
	}

	var student models.Student
	json.NewDecoder(resp.Body).Decode(&student)
	t.Cleanup(func() {
		database.DB.Unscoped().Where("admission_no = ?", admissionNo).Delete(&models.Student{})
	})
	return student
}

// --- RegisterStudent tests ---

func TestRegisterStudent_Success(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_creator_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-OK-" + uuid.New().String()[:8]
	student := createStudent(t, app, admNo, creator.ID)

	if student.AdmissionNo != admNo {
		t.Errorf("Expected admission_no %q, got %q", admNo, student.AdmissionNo)
	}
	if student.FullName != "Test Student" {
		t.Errorf("Expected full_name 'Test Student', got %q", student.FullName)
	}
}

func TestRegisterStudent_DuplicateAdmissionNo(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_dup_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-DUP-" + uuid.New().String()[:8]
	createStudent(t, app, admNo, creator.ID)

	// Second request with same admission number
	body, _ := json.Marshal(validStudentRequest(admNo, creator.ID))
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 409 {
		t.Errorf("Expected 409 for duplicate admission_no, got %d", resp.StatusCode)
	}
}

func TestRegisterStudent_InvalidDateOfBirth(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_baddate_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	reqData := dto.StudentRegisterRequest{
		AdmissionNo:     "ST-BADDATE-" + uuid.New().String()[:8],
		FullName:        "Bad Date Student",
		Gender:          "F",
		DateOfBirth:     "15-06-2000", // wrong format — should be YYYY-MM-DD
		Address:         "123 Test St",
		HomeContact:     "0771234567",
		GuardianName:    "Guardian",
		GuardianContact: "0779876543",
		GuardianEmail:   "g@testdomain.com",
		AuthorizedBy:    creator.ID,
	}
	body, _ := json.Marshal(reqData)
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for invalid date format, got %d", resp.StatusCode)
	}
}

func TestRegisterStudent_InvalidGender(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_gender_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	reqData := dto.StudentRegisterRequest{
		AdmissionNo:     "ST-GENDER-" + uuid.New().String()[:8],
		FullName:        "Wrong Gender",
		Gender:          "X", // only M or F allowed
		DateOfBirth:     "2000-06-15",
		Address:         "123 Test St",
		HomeContact:     "0771234567",
		GuardianName:    "Guardian",
		GuardianContact: "0779876543",
		GuardianEmail:   "g@testdomain.com",
		AuthorizedBy:    creator.ID,
	}
	body, _ := json.Marshal(reqData)
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for invalid gender, got %d", resp.StatusCode)
	}
}

func TestRegisterStudent_MissingRequiredFields(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_miss_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	body, _ := json.Marshal(map[string]string{"full_name": "Incomplete"})
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing required fields, got %d", resp.StatusCode)
	}
}

func TestRegisterStudent_InvalidGuardianEmail(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_email_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	reqData := dto.StudentRegisterRequest{
		AdmissionNo:     "ST-EMAIL-" + uuid.New().String()[:8],
		FullName:        "Bad Email Student",
		Gender:          "M",
		DateOfBirth:     "2000-06-15",
		Address:         "123 Test St",
		HomeContact:     "0771234567",
		GuardianName:    "Guardian",
		GuardianContact: "0779876543",
		GuardianEmail:   "not-an-email",
		AuthorizedBy:    creator.ID,
	}
	body, _ := json.Marshal(reqData)
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for invalid guardian email, got %d", resp.StatusCode)
	}
}

func TestRegisterStudent_CustomRegistrationDate(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_regdate_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-REGDATE-" + uuid.New().String()[:8]
	reqData := validStudentRequest(admNo, creator.ID)
	reqData.RegistrationDate = "2025-01-15"

	body, _ := json.Marshal(reqData)
	req := httptest.NewRequest("POST", "/api/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 201 {
		t.Errorf("Expected 201 with custom registration date, got %d", resp.StatusCode)
	}
	t.Cleanup(func() {
		database.DB.Unscoped().Where("admission_no = ?", admNo).Delete(&models.Student{})
	})
}

// --- GetStudents tests ---

func TestGetStudents_ReturnsOK(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_list_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	req := httptest.NewRequest("GET", "/api/students", nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestGetStudents_SearchFilter(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_search_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-SEARCH-" + uuid.New().String()[:8]
	createStudent(t, app, admNo, creator.ID)

	req := httptest.NewRequest("GET", "/api/students?search="+admNo, nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200 for search, got %d", resp.StatusCode)
	}

	var students []models.Student
	json.NewDecoder(resp.Body).Decode(&students)
	if len(students) == 0 {
		t.Errorf("Expected at least 1 result for search term %q", admNo)
	}
}

// --- GetStudentByID tests ---

func TestGetStudentByID_Found(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_getbyid_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-GETBYID-" + uuid.New().String()[:8]
	student := createStudent(t, app, admNo, creator.ID)

	req := httptest.NewRequest("GET", fmt.Sprintf("/api/students/%s", student.ID.String()), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	if result["student"] == nil {
		t.Error("Expected 'student' key in response")
	}
	if result["enrollments"] == nil {
		t.Error("Expected 'enrollments' key in response")
	}
}

func TestGetStudentByID_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_notfound_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	req := httptest.NewRequest("GET", "/api/students/"+uuid.New().String(), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404, got %d", resp.StatusCode)
	}
}

// --- UpdateStudent tests ---

func TestUpdateStudent_Success(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_update_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-UPDATE-" + uuid.New().String()[:8]
	student := createStudent(t, app, admNo, creator.ID)

	body, _ := json.Marshal(dto.UpdateStudentRequest{
		FullName:        "Updated Name",
		Address:         "456 New Street",
		HomeContact:     "0779999999",
		GuardianName:    "New Guardian",
		GuardianContact: "0771111111",
		GuardianEmail:   "newguardian@testdomain.com",
	})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/students/%s", student.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result models.Student
	json.NewDecoder(resp.Body).Decode(&result)
	if result.FullName != "Updated Name" {
		t.Errorf("Expected FullName 'Updated Name', got %q", result.FullName)
	}
}

func TestUpdateStudent_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_upd404_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	body, _ := json.Marshal(dto.UpdateStudentRequest{
		FullName:        "Ghost",
		Address:         "No St",
		HomeContact:     "0771234567",
		GuardianName:    "Ghost Guardian",
		GuardianContact: "0771234567",
		GuardianEmail:   "ghost@testdomain.com",
	})
	req := httptest.NewRequest("PUT", "/api/students/"+uuid.New().String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404 for non-existent student, got %d", resp.StatusCode)
	}
}

func TestUpdateStudent_MissingRequiredFields(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_updmiss_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-UPDMISS-" + uuid.New().String()[:8]
	student := createStudent(t, app, admNo, creator.ID)

	body, _ := json.Marshal(map[string]string{})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/students/%s", student.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing required fields, got %d", resp.StatusCode)
	}
}

// --- UpdateAdmissionFee tests ---

func TestUpdateAdmissionFee_Success(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_admfee_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	admNo := "ST-ADMFEE-" + uuid.New().String()[:8]
	student := createStudent(t, app, admNo, creator.ID)

	amount := 5000.0
	body, _ := json.Marshal(map[string]any{
		"admission_fee_paid":   true,
		"admission_fee_amount": amount,
		"payment_method":       "CASH",
	})
	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/students/%s/admission-fee", student.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestUpdateAdmissionFee_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := seedUser(t, "stu_fee404_"+uuid.New().String()[:8], "Password123!", "STAFF", models.UserStatusActive)
	app := setupStudentApp(creator.ID.String())

	body, _ := json.Marshal(map[string]any{"admission_fee_paid": true})
	req := httptest.NewRequest("PATCH", "/api/students/"+uuid.New().String()+"/admission-fee", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404 for non-existent student, got %d", resp.StatusCode)
	}
}
