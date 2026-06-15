package database

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/syetalabs/CMS-Backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// global variable with db connction instance
var DB *gorm.DB

// initialize connection to postgresSQL database
func ConnectDB() {
	// read environment varibles
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// construct data source name
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Colombo",
		host, user, password, dbname, port, sslmode)

	var err error

	// Use Silent log level in production, Info in development
	logLevel := logger.Silent
	if os.Getenv("APP_ENV") == "development" {
		logLevel = logger.Info
	}

	// open the connection
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})

	if err != nil {
		log.Fatal("Failed to connect to the database! \n", err)
	}

	log.Println("Successfully connected to the database!")

	// configure connection pooling
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to get database instance for pooling! \n", err)
	}

	maxIdleConns := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	maxOpenConns := getEnvInt("DB_MAX_OPEN_CONNS", 100)
	connMaxLifetimeMin := getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 60)

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(connMaxLifetimeMin) * time.Minute)
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

// MigrateDB runs database migrations.
func MigrateDB() {
	log.Println("Running Database Migrations...")

	err := DB.AutoMigrate(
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
		&models.DraftStudent{}, // Draft student registrations
		&models.Enrollment{},
		&models.Attendance{},

		&models.StudentPaymentRecord{},    // Student cash payments
		&models.TeacherPayoutRecord{},     // Teacher payout records
		&models.StaffCommissionRecord{},   // Staff commission records
		&models.ExpenseRecord{},           // Expense records
		&models.MonthlyFinancialSummary{}, // Monthly summaries
		&models.EmailLog{},                // Email communication logs

		// Phase 1 — Classroom management
		&models.ClassroomUtility{},           // Equipment inventory per classroom
		&models.ClassroomMaintenanceRecord{}, // Maintenance tracking

		// Phase 2 — Scheduling engine
		&models.Semester{},         // Time-bounded schedule containers
		&models.ScheduleOverride{}, // Per-session deviations (delay, reschedule, etc.)
		&models.ConflictRecord{},   // First-class tracked scheduling conflicts

		// Phase 3 — Lecturer management
		&models.LecturerSubjectAllocation{}, // Teacher → subject → semester assignment
		&models.CurriculumItem{},            // Weekly teaching goals per allocation
		&models.LectureDailyReport{},        // Per-session topic reports
		&models.StudentResult{},             // Assessment scores per student/subject/semester

		// Phase 4 — QR attendance
		&models.SessionQRToken{}, // Short-lived projector QR tokens
	)

	if err != nil {
		log.Fatal("Migration Failed: ", err)
	}

	log.Println("Database Migration Completed Successfully!")
}
