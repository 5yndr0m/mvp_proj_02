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
	"github.com/syetalabs/CMS-Backend/models"
)

func setupTeacherApp(userID string) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		c.Locals("role", "ADMIN")
		return c.Next()
	})
	app.Post("/api/teachers", CreateTeacher)
	app.Get("/api/teachers", GetTeachers)
	app.Get("/api/teachers/:id", GetTeacherByID)
	app.Put("/api/teachers/:id", UpdateTeacher)
	app.Patch("/api/teachers/:id/toggle", ToggleTeacherStatus)
	app.Put("/api/teachers/:id/subjects", UpdateTeacherSubjects)
	return app
}

// seedSubject creates a subject in the DB using a real user as creator.
func seedSubject(t *testing.T, name string, createdBy uuid.UUID) models.Subject {
	t.Helper()
	subject := models.Subject{
		Name:      name,
		Status:    models.SubjectStatusActive,
		CreatedBy: createdBy,
	}
	if err := database.DB.Create(&subject).Error; err != nil {
		t.Fatalf("Failed to seed subject %q: %v", name, err)
	}
	t.Cleanup(func() {
		database.DB.Unscoped().Where("id = ?", subject.ID).Delete(&models.Subject{})
	})
	return subject
}

// seedTeacher creates a teacher in the DB using a real user as creator.
func seedTeacher(t *testing.T, name string, createdBy uuid.UUID) models.Teacher {
	t.Helper()
	teacher := models.Teacher{
		FullName:      name,
		ContactNumber: "0771234567",
		Status:        models.TeacherStatusActive,
		CreatedBy:     createdBy,
	}
	if err := database.DB.Create(&teacher).Error; err != nil {
		t.Fatalf("Failed to seed teacher %q: %v", name, err)
	}
	t.Cleanup(func() {
		database.DB.Unscoped().Where("teacher_id = ?", teacher.ID).Delete(&models.TeacherSubject{})
		database.DB.Unscoped().Where("id = ?", teacher.ID).Delete(&models.Teacher{})
	})
	return teacher
}

// newCreator creates a unique ADMIN user to satisfy FK constraints on created_by.
func newCreator(t *testing.T) models.User {
	t.Helper()
	return seedUser(t, "creator_"+uuid.New().String()[:8], "Password123!", "ADMIN", models.UserStatusActive)
}

// --- CreateTeacher tests ---

func TestCreateTeacher_Success(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	subject := seedSubject(t, "Math_"+uuid.New().String()[:8], creator.ID)

	body, _ := json.Marshal(map[string]any{
		"full_name":      "Teacher Alice",
		"contact_number": "0771234567",
		"subject_ids":    []string{subject.ID.String()},
	})
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 201 {
		t.Errorf("Expected 201, got %d", resp.StatusCode)
	}

	var result models.Teacher
	json.NewDecoder(resp.Body).Decode(&result)
	if result.FullName != "Teacher Alice" {
		t.Errorf("Expected full_name 'Teacher Alice', got %q", result.FullName)
	}
	t.Cleanup(func() {
		database.DB.Unscoped().Where("teacher_id = ?", result.ID).Delete(&models.TeacherSubject{})
		database.DB.Unscoped().Where("id = ?", result.ID).Delete(&models.Teacher{})
	})
}

func TestCreateTeacher_MissingFullName(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	subject := seedSubject(t, "Science_"+uuid.New().String()[:8], creator.ID)
	body, _ := json.Marshal(map[string]any{
		"contact_number": "0771234567",
		"subject_ids":    []string{subject.ID.String()},
	})
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing full_name, got %d", resp.StatusCode)
	}
}

func TestCreateTeacher_MissingContactNumber(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	subject := seedSubject(t, "English_"+uuid.New().String()[:8], creator.ID)
	body, _ := json.Marshal(map[string]any{
		"full_name":   "No Contact",
		"subject_ids": []string{subject.ID.String()},
	})
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing contact_number, got %d", resp.StatusCode)
	}
}

func TestCreateTeacher_NoSubjectIDs(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	body, _ := json.Marshal(map[string]any{
		"full_name":      "No Subjects",
		"contact_number": "0771234567",
		"subject_ids":    []string{},
	})
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for empty subject_ids, got %d", resp.StatusCode)
	}
}

func TestCreateTeacher_NonExistentSubjectID(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	body, _ := json.Marshal(map[string]any{
		"full_name":      "Ghost Subject Teacher",
		"contact_number": "0771234567",
		"subject_ids":    []string{uuid.New().String()},
	})
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for non-existent subject ID, got %d", resp.StatusCode)
	}
}

// --- GetTeachers tests ---

func TestGetTeachers_ReturnsOK(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	seedTeacher(t, "Listed_Teacher_"+uuid.New().String()[:8], creator.ID)

	req := httptest.NewRequest("GET", "/api/teachers", nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestGetTeachers_SearchFilter(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	unique := "Unique_" + uuid.New().String()[:8]
	seedTeacher(t, unique, creator.ID)

	req := httptest.NewRequest("GET", "/api/teachers?search="+unique, nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestGetTeachers_ActiveOnlyFilter(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	req := httptest.NewRequest("GET", "/api/teachers?active_only=true", nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200 for active_only=true, got %d", resp.StatusCode)
	}
}

// --- GetTeacherByID tests ---

func TestGetTeacherByID_Found(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "GetByID_"+uuid.New().String()[:8], creator.ID)

	req := httptest.NewRequest("GET", fmt.Sprintf("/api/teachers/%s", teacher.ID.String()), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestGetTeacherByID_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	req := httptest.NewRequest("GET", "/api/teachers/"+uuid.New().String(), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404, got %d", resp.StatusCode)
	}
}

// --- UpdateTeacher tests ---

func TestUpdateTeacher_Success(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "UpdateMe_"+uuid.New().String()[:8], creator.ID)

	body, _ := json.Marshal(map[string]any{
		"full_name":      "Updated Name",
		"contact_number": "0779999999",
	})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/teachers/%s", teacher.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result models.Teacher
	json.NewDecoder(resp.Body).Decode(&result)
	if result.FullName != "Updated Name" {
		t.Errorf("Expected full_name 'Updated Name', got %q", result.FullName)
	}
}

func TestUpdateTeacher_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	body, _ := json.Marshal(map[string]any{
		"full_name":      "Ghost",
		"contact_number": "0771234567",
	})
	req := httptest.NewRequest("PUT", "/api/teachers/"+uuid.New().String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404 for non-existent teacher, got %d", resp.StatusCode)
	}
}

func TestUpdateTeacher_MissingRequiredFields(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "Update_Invalid_"+uuid.New().String()[:8], creator.ID)

	body, _ := json.Marshal(map[string]any{})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/teachers/%s", teacher.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for missing required fields, got %d", resp.StatusCode)
	}
}

// --- ToggleTeacherStatus tests ---

func TestToggleTeacherStatus_ActiveToInactive(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "Toggle_"+uuid.New().String()[:8], creator.ID)

	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/teachers/%s/toggle", teacher.ID.String()), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	if result["status"] != string(models.TeacherStatusInactive) {
		t.Errorf("Expected status INACTIVE after toggle, got %v", result["status"])
	}
}

func TestToggleTeacherStatus_InactiveToActive(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "ToggleBack_"+uuid.New().String()[:8], creator.ID)
	database.DB.Model(&teacher).Update("status", models.TeacherStatusInactive)

	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/teachers/%s/toggle", teacher.ID.String()), nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	if result["status"] != string(models.TeacherStatusActive) {
		t.Errorf("Expected status ACTIVE after toggle, got %v", result["status"])
	}
}

func TestToggleTeacherStatus_NotFound(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	req := httptest.NewRequest("PATCH", "/api/teachers/"+uuid.New().String()+"/toggle", nil)
	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404 for non-existent teacher, got %d", resp.StatusCode)
	}
}

// --- UpdateTeacherSubjects tests ---

func TestUpdateTeacherSubjects_Success(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "SubjUpdate_"+uuid.New().String()[:8], creator.ID)
	newSubject := seedSubject(t, "NewSubj_"+uuid.New().String()[:8], creator.ID)

	body, _ := json.Marshal(map[string]any{
		"subject_ids": []string{newSubject.ID.String()},
	})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/teachers/%s/subjects", teacher.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}

func TestUpdateTeacherSubjects_TeacherNotFound(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	body, _ := json.Marshal(map[string]any{
		"subject_ids": []string{uuid.New().String()},
	})
	req := httptest.NewRequest("PUT", "/api/teachers/"+uuid.New().String()+"/subjects", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 404 {
		t.Errorf("Expected 404 for non-existent teacher, got %d", resp.StatusCode)
	}
}

func TestUpdateTeacherSubjects_InactiveSubject(t *testing.T) {
	connectTestDB(t)
	creator := newCreator(t)
	app := setupTeacherApp(creator.ID.String())

	teacher := seedTeacher(t, "SubjInactive_"+uuid.New().String()[:8], creator.ID)

	archivedSubj := models.Subject{
		Name:      "Archived_" + uuid.New().String()[:8],
		Status:    models.SubjectStatusArchived,
		CreatedBy: creator.ID,
	}
	database.DB.Create(&archivedSubj)
	t.Cleanup(func() {
		database.DB.Unscoped().Where("id = ?", archivedSubj.ID).Delete(&models.Subject{})
	})

	body, _ := json.Marshal(map[string]any{
		"subject_ids": []string{archivedSubj.ID.String()},
	})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/teachers/%s/subjects", teacher.ID.String()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := testReq(t, app, req)
	if resp.StatusCode != 400 {
		t.Errorf("Expected 400 for archived subject, got %d", resp.StatusCode)
	}
}
