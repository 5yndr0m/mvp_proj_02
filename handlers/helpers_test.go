package handlers

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testJWTSecret = "test-jwt-secret-for-handlers"

// connectTestDB connects to a PostgreSQL DB for integration tests.
// Tests are skipped if DB_HOST is not set in the environment.
func connectTestDB(t *testing.T) {
	t.Helper()

	host := os.Getenv("DB_HOST")
	if host == "" {
		t.Skip("DB_HOST not set — skipping handler integration tests")
	}

	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("Could not connect to test database: %v", err)
	}

	database.DB = db

	if err := db.AutoMigrate(
		&models.User{},
		&models.SystemAuditLog{},
		&models.Subject{},
		&models.Teacher{},
		&models.TeacherSubject{},
		&models.Classroom{},
		&models.Class{},
		&models.ClassSchedule{},
		&models.ClassSession{},
		&models.Student{},
		&models.DraftStudent{},
		&models.Enrollment{},
		&models.Attendance{},
		&models.StudentPaymentRecord{},
		&models.TeacherPayoutRecord{},
		&models.StaffCommissionRecord{},
		&models.ExpenseRecord{},
		&models.MonthlyFinancialSummary{},
		&models.EmailLog{},
	); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	os.Setenv("JWT_SECRET", testJWTSecret)
}

// testReq runs app.Test with a 30-second timeout and fails the test on error.
// Always use this instead of app.Test directly to avoid nil-resp panics.
func testReq(t *testing.T, app *fiber.App, req *http.Request) *http.Response {
	t.Helper()
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	return resp
}

// makeAdminToken creates a JWT with ADMIN role.
func makeAdminToken(userID string) string {
	return makeRoleToken(userID, "ADMIN")
}

// makeStaffToken creates a JWT with STAFF role.
func makeStaffToken(userID string) string {
	return makeRoleToken(userID, "STAFF")
}

func makeRoleToken(userID, role string) string {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}
