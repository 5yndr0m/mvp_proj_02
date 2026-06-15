package routes

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/syetalabs/CMS-Backend/handlers"
	"github.com/syetalabs/CMS-Backend/middleware"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// ── Public routes (no auth) ───────────────────────────────────────────────
	loginLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(429).JSON(fiber.Map{"error": "Too many login attempts. Please wait a minute and try again."})
		},
	})

	// Rate limiter for write operations on financial endpoints (30 per minute per IP)
	financialWriteLimiter := limiter.New(limiter.Config{
		Max:        30,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(429).JSON(fiber.Map{"error": "Too many financial write requests. Please slow down."})
		},
	})
	// Health check (used by frontend keep-alive cron)
	api.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	auth := api.Group("/auth")
	auth.Post("/login", loginLimiter, handlers.Login)

	// Public student registration endpoints
	api.Post("/register/student", handlers.SubmitDraftStudent)
	api.Get("/draft-students/config/form", handlers.GetRegistrationFormConfig)

	// ── All authenticated routes ──────────────────────────────────────────────
	// JWTMiddleware and AuditLogger apply to everything below
	protected := api.Group("", middleware.JWTMiddleware, middleware.AuditLogger)

	// ── Dashboard ─────────────────────────────────────────────────────────────
	protected.Get("/dashboard", handlers.GetDashboard)
	protected.Get("/search/students", handlers.SearchStudents)
	protected.Get("/search/teachers", handlers.SearchTeachers)

	// ── Admin-only routes ─────────────────────────────────────────────────────
	admin := protected.Group("/admin", middleware.AdminOnly)
	admin.Post("/register", handlers.Register)
	admin.Get("/users", handlers.GetAllUsers)
	admin.Get("/users/:id", handlers.GetUserByID)
	admin.Put("/users/:id", handlers.UpdateUser)
	admin.Patch("/users/:id/toggle", handlers.ToggleUserStatus)
	admin.Delete("/users/:id", handlers.DeleteUser)

	// ── Subjects ──────────────────────────────────────────────────────────────
	subjects := protected.Group("/subjects")
	subjects.Get("/", handlers.GetSubjects)
	subjects.Post("/", handlers.CreateSubject)
	subjects.Get("/:id/dependencies", handlers.GetSubjectDependencies)
	subjects.Patch("/:id/archive", handlers.ArchiveSubject)
	subjects.Patch("/:id/restore", handlers.RestoreSubject)

	// Admin-only subject routes
	subjectsAdmin := subjects.Group("", middleware.AdminOnly)
	subjectsAdmin.Delete("/:id/force", handlers.ForceDeleteSubject)

	// ── Teachers ──────────────────────────────────────────────────────────────
	teachers := protected.Group("/teachers")
	teachers.Get("/", handlers.GetTeachers)
	teachers.Get("/:id", handlers.GetTeacherByID)
	teachers.Post("/", handlers.CreateTeacher)
	teachers.Put("/:id", handlers.UpdateTeacher)
	teachers.Put("/:id/subjects", handlers.UpdateTeacherSubjects)
	teachers.Patch("/:id/toggle", handlers.ToggleTeacherStatus)

	// Teacher financial summary (per-teacher, per-month, optional class filter)
	// Example: GET /api/teachers/{teacherId}/financial-summary?month=2026-01&class_id=<uuid>
	teachers.Get("/:teacherId/financial-summary", handlers.GetTeacherFinancialSummary)

	// ── Classrooms ────────────────────────────────────────────────────────────
	classrooms := protected.Group("/classrooms")
	classrooms.Get("/", handlers.GetClassrooms)
	classrooms.Get("/available", handlers.GetAvailableRooms)           // ?date=YYYY-MM-DD&start_time=HH:mm&end_time=HH:mm
	classrooms.Get("/utilization", handlers.GetClassroomUtilization)   // ?from=YYYY-MM-DD&to=YYYY-MM-DD
	classrooms.Post("/", handlers.CreateClassroom)
	classrooms.Put("/:id", handlers.UpdateClassroom)
	classrooms.Patch("/:id/usable", handlers.ToggleClassroomUsability)

	// Classroom utilities
	classrooms.Get("/:id/utilities", handlers.GetClassroomUtilities)
	classrooms.Post("/:id/utilities", handlers.CreateClassroomUtility)
	classrooms.Patch("/:id/utilities/:utilityId", handlers.UpdateClassroomUtility)
	classrooms.Delete("/:id/utilities/:utilityId", handlers.DeleteClassroomUtility)

	// Classroom maintenance
	classrooms.Get("/:id/maintenance", handlers.GetClassroomMaintenance)   // ?status=REPORTED|IN_PROGRESS|COMPLETED
	classrooms.Post("/:id/maintenance", handlers.CreateMaintenanceRecord)
	classrooms.Patch("/:id/maintenance/:recordId/status", handlers.UpdateMaintenanceStatus)

	// Classroom history
	classrooms.Get("/:id/history", handlers.GetClassroomHistory) // ?from=YYYY-MM-DD&to=YYYY-MM-DD

	// ── Classes ───────────────────────────────────────────────────────────────
	classes := protected.Group("/classes")
	classes.Get("/", handlers.GetClasses)
	classes.Get("/:id", handlers.GetClassByID)
	classes.Post("/", handlers.CreateClass)
	classes.Put("/:id", handlers.UpdateClass)
	classes.Patch("/:id/status", handlers.ToggleClassStatus)

	// ── Schedules ─────────────────────────────────────────────────────────────
	schedules := protected.Group("/schedules")
	schedules.Get("/weekly", handlers.GetWeeklySchedule)
	schedules.Get("/class/:classId", handlers.GetSchedulesByClass)
	schedules.Post("/", handlers.CreateSchedule)
	schedules.Put("/:id", handlers.UpdateSchedule)
	schedules.Delete("/:id", handlers.DeleteSchedule)

	// ── Sessions ──────────────────────────────────────────────────────────────
	sessions := protected.Group("/sessions")
	sessions.Get("/today", handlers.GetTodaySessions)
	sessions.Get("/active", handlers.GetActiveSessions)
	sessions.Get("/range", handlers.GetSessionsByDateRange)
	sessions.Get("/class/:classId", handlers.GetSessionsByClass)
	sessions.Get("/room/:roomId/status", handlers.GetRoomStatus)
	sessions.Post("/", handlers.CreateSession)
	sessions.Post("/generate", handlers.GenerateSessionsFromSchedules)
	sessions.Patch("/:id/start", handlers.StartSessionManually)
	sessions.Patch("/:id/end", handlers.EndSessionManually)
	sessions.Delete("/:id/cancel", handlers.CancelSession)
	sessions.Patch("/:id/delay", handlers.DelaySession)
	sessions.Patch("/:id/reschedule", handlers.RescheduleSession)
	sessions.Patch("/:id/extend", handlers.ExtendSession)

	// Phase 4 — Session QR tokens (projector / SESSION_QR method)
	sessions.Post("/:id/qr-token", handlers.GenerateSessionQRToken)   // generate (or rotate) token
	sessions.Get("/:id/qr-token", handlers.GetSessionQRToken)         // fetch active token
	sessions.Delete("/:id/qr-token", handlers.RevokeSessionQRToken)   // revoke token

	// ── Students ──────────────────────────────────────────────────────────────
	students := protected.Group("/students")
	students.Get("/", handlers.GetStudents) // ?search=...
	students.Get("/:id", handlers.GetStudentByID)

	students.Post("/", handlers.RegisterStudent)
	students.Put("/:id", handlers.UpdateStudent)
	students.Patch("/:id/admission-fee", handlers.UpdateAdmissionFee)
	students.Patch("/:id/communication-preferences", handlers.UpdateCommunicationPreferences)

	// ── Enrollments ───────────────────────────────────────────────────────────
	enrollments := protected.Group("/enrollments")
	enrollments.Post("/", handlers.EnrollStudent)
	enrollments.Get("/student/:studentId", handlers.GetStudentEnrollments)
	enrollments.Get("/class/:classId", handlers.GetClassEnrollments)
	enrollments.Get("/grade-transition-candidates", handlers.GetStudentsNeedingGradeTransition) // ?months_enrolled=12&class_id=...
	enrollments.Patch("/:id/drop", handlers.DropEnrollment)
	enrollments.Patch("/:id/reactivate", handlers.ReactivateEnrollment)
	enrollments.Patch("/:id/complete", handlers.CompleteEnrollment)
	enrollments.Patch("/bulk/complete", handlers.BulkCompleteEnrollments)

	// ── Attendance ────────────────────────────────────────────────────────────
	attendance := protected.Group("/attendance")
	attendance.Post("/", handlers.MarkAttendance)
	attendance.Post("/bulk", handlers.BulkMarkAttendance)
	attendance.Get("/session/:sessionId", handlers.GetAttendanceBySession)
	attendance.Get("/session/:sessionId/students", handlers.GetEnrolledStudentsForSession)
	attendance.Get("/student/:studentId", handlers.GetAttendanceByStudent) // ?class_id=...&month=YYYY-MM
	attendance.Get("/today/classes", handlers.GetTodayClassesForStaff)
	attendance.Get("/weekly/class/:classId", handlers.GetWeeklyAttendanceForClass)       // ?week_start=YYYY-MM-DD
	attendance.Get("/weekly/student/:studentId", handlers.GetStudentWeeklyAttendance)    // ?week_start=YYYY-MM-DD
	attendance.Get("/overview/class/:classId", handlers.GetClassAttendanceOverview)      // ?from_date=YYYY-MM-DD&to_date=YYYY-MM-DD
	attendance.Get("/overview/student/:studentId", handlers.GetStudentAttendanceOverall) // ?from_date=YYYY-MM-DD&to_date=YYYY-MM-DD

	// ================================================================
	// SIMPLIFIED FINANCIAL RECORDS - MATCHING CLIENT REQUIREMENTS
	// ================================================================
	// These endpoints handle the 4 core transaction types:
	// 1. Student cash payments, 2. Teacher payouts, 3. Staff commissions, 4. Expenses

	// ── Student Payment Records ───────────────────────────────────────
	studentPayments := protected.Group("/student-payments")
	studentPayments.Get("/", handlers.GetStudentPayments)                                    // List with filtering
	studentPayments.Get("/:id", handlers.GetStudentPaymentByID)                              // Get single payment
	studentPayments.Post("/", financialWriteLimiter, handlers.CreateStudentPayment)          // Create payment record
	studentPayments.Put("/:id", financialWriteLimiter, handlers.UpdateStudentPayment)        // Update payment
	studentPayments.Delete("/:id", financialWriteLimiter, handlers.DeleteStudentPayment)     // Delete payment

	// ── Teacher Payout Records ────────────────────────────────────────
	teacherPayouts := protected.Group("/teacher-payouts")
	teacherPayouts.Get("/", handlers.GetTeacherPayouts)                                          // List with filtering
	teacherPayouts.Get("/:id", handlers.GetTeacherPayoutByID)                                    // Get single payout
	teacherPayouts.Post("/", financialWriteLimiter, handlers.CreateTeacherPayout)                // Create payout record
	teacherPayouts.Put("/:id", financialWriteLimiter, handlers.UpdateTeacherPayout)              // Update payout
	teacherPayouts.Delete("/:id", financialWriteLimiter, handlers.DeleteTeacherPayout)           // Delete payout
	teacherPayouts.Post("/calculate", handlers.CalculateTeacherPayout)                           // Calculate payout amount

	// ── Staff Commission Records ──────────────────────────────────────
	staffCommissions := protected.Group("/staff-commissions")
	staffCommissions.Get("/", handlers.GetStaffCommissions)                                          // List with filtering
	staffCommissions.Get("/:id", handlers.GetStaffCommissionByID)                                    // Get single commission
	staffCommissions.Post("/", financialWriteLimiter, handlers.CreateStaffCommission)                // Create commission record
	staffCommissions.Put("/:id", financialWriteLimiter, handlers.UpdateStaffCommission)              // Update commission
	staffCommissions.Delete("/:id", financialWriteLimiter, handlers.DeleteStaffCommission)           // Delete commission
	staffCommissions.Post("/calculate", handlers.CalculateStaffCommission)                           // Calculate commission amount

	// ── Expense Records ───────────────────────────────────────────────
	expenseRecords := protected.Group("/expense-records")
	expenseRecords.Get("/", handlers.GetExpenseRecords)                                      // List with filtering
	expenseRecords.Get("/:id", handlers.GetExpenseRecordByID)                                // Get single expense
	expenseRecords.Post("/", financialWriteLimiter, handlers.CreateExpenseRecord)            // Create expense record
	expenseRecords.Put("/:id", financialWriteLimiter, handlers.UpdateExpenseRecord)          // Update expense
	expenseRecords.Delete("/:id", financialWriteLimiter, handlers.DeleteExpenseRecord)       // Delete expense
	expenseRecords.Get("/categories", handlers.GetExpenseCategories)                         // Get available categories

	// ── Financial Overview (aggregate read-only) ─────────────────────
	finance := protected.Group("/finance")
	finance.Get("/monthly-overview", handlers.GetMonthlyOverview) // ?month=YYYY-MM
	finance.Get("/class-revenue", handlers.GetClassRevenue)       // ?month=YYYY-MM&class_id=UUID

	// ── Email Communication ──────────────────────────────────────────
	emails := protected.Group("/emails")
	emails.Post("/payment-receipt", handlers.SendPaymentReceiptEmail)       // Send payment receipt to guardian
	emails.Post("/enhanced-receipt", handlers.SendEnhancedReceiptEmail)    // Send styled HTML payment receipt
	emails.Post("/welcome", handlers.SendWelcomeEmail)                     // Send welcome email to new student
	emails.Post("/class-cancellation", handlers.SendClassCancellationEmail) // Send class cancellation notice
	emails.Post("/custom", handlers.SendCustomEmail)                        // Send custom email to recipients
	emails.Get("/logs", handlers.GetEmailLogs)                              // Get email history with filtering
	emails.Post("/test", handlers.TestEmailService)                         // Test email service configuration
	emails.Get("/stats", handlers.GetEmailStats)                            // Aggregate email statistics
	emails.Get("/guardians", handlers.GetGuardians)                         // List guardians with communication info
	emails.Post("/bulk", handlers.SendBulkAnnouncement)                     // Send bulk announcement

	// ── QR Code Generation ────────────────────────────────────────────
	qr := api.Group("/qr")
	qr.Get("/generate", handlers.GenerateQRCode)                 // Generate QR code as base64
	qr.Get("/image", handlers.ServeQRCode)                       // Serve QR code as PNG image
	qr.Get("/registration", handlers.GenerateRegistrationQRCode) // Generate branded registration QR code

	// ── Phase 4: QR Attendance scan (public — no JWT, students self-check-in) ──
	api.Post("/attendance/scan", handlers.ScanAttendance)

	// ── Draft Student Registration (Protected) ────────────────────────
	// Protected endpoints for staff management
	draftStudents := protected.Group("/draft-students")
	draftStudents.Get("/", handlers.GetDraftStudents)       // List draft students with filtering
	draftStudents.Get("/:id", handlers.GetDraftStudentByID) // Get single draft student
	draftStudents.Post("/:id/approve", handlers.ApproveDraftStudent)      // Approve and create real student
	draftStudents.Post("/:id/reject", handlers.RejectDraftStudent)        // Reject draft student

	// ── Phase 2: Semesters ────────────────────────────────────────────
	semesters := protected.Group("/semesters")
	semesters.Get("/", handlers.GetSemesters)                      // ?active=true to filter
	semesters.Get("/active", handlers.GetActiveSemester)           // Currently active semester
	semesters.Post("/", handlers.CreateSemester)
	semesters.Put("/:id", handlers.UpdateSemester)
	semesters.Get("/:id/schedule", handlers.GetSemesterSchedule)  // All schedules for this semester

	// ── Phase 2: Scheduling engine ────────────────────────────────────
	scheduling := protected.Group("/scheduling")
	scheduling.Post("/check-collision", handlers.CheckCollision)    // Check for conflicts before committing
	scheduling.Post("/room-change", handlers.RoomChange)            // Change room for a session
	scheduling.Get("/override-history", handlers.GetOverrideHistory) // ?session_id=&class_id=&from=&to=

	// ── Phase 2: Conflicts ────────────────────────────────────────────
	conflicts := protected.Group("/conflicts")
	conflicts.Get("/", handlers.GetConflicts)                      // ?status=&type=&from=&to=
	conflicts.Patch("/:id/resolve", handlers.ResolveConflict)
	conflicts.Patch("/:id/ignore", handlers.IgnoreConflict)

	// ── Phase 3: Lecturer enriched profiles ───────────────────────────
	// Lecturer profile (enriched teacher view)
	protected.Get("/lecturers/:id/profile", handlers.GetLecturerProfile)

	// Subject allocations per lecturer
	protected.Get("/lecturers/:id/allocations", handlers.GetLecturerAllocations)  // ?semester_id=
	protected.Post("/lecturers/:id/allocations", handlers.CreateLecturerAllocation)

	// Lecture hours tracking
	protected.Get("/lecturers/:id/hours", handlers.GetLecturerHours)               // ?semester_id=
	protected.Get("/lecturers/:id/effectiveness", handlers.GetLecturerEffectiveness) // ?semester_id=

	// Curriculum items
	protected.Get("/lecturers/:id/curriculum", handlers.GetCurriculumItems) // ?semester_id=&week=
	curriculum := protected.Group("/curriculum")
	curriculum.Post("/", handlers.CreateCurriculumItem)
	curriculum.Put("/:itemId", handlers.UpdateCurriculumItem)
	curriculum.Patch("/:itemId/complete", handlers.CompleteCurriculumItem)
	curriculum.Delete("/:itemId", handlers.DeleteCurriculumItem)

	// Daily lecture reports
	protected.Get("/lecturers/:id/daily-reports", handlers.GetDailyReports) // ?from=&to=&session_id=
	dailyReports := protected.Group("/daily-reports")
	dailyReports.Post("/", handlers.CreateDailyReport)
	dailyReports.Get("/:id", handlers.GetDailyReportByID)

	// ── Phase 5: Reports & Analytics ──────────────────────────────────────────
	reports := protected.Group("/reports")
	reports.Get("/attendance", handlers.GetAttendanceReport)                          // ?from=&to=&class_id=&student_id=&format=json|csv
	reports.Get("/class-performance", handlers.GetClassPerformanceReport)            // ?semester_id=&subject_id=
	reports.Get("/lecturer-summary", handlers.GetLecturerSummaryReport)              // ?semester_id=
	reports.Get("/student-progress/:studentId", handlers.GetStudentProgressReport)
	reports.Get("/institute-summary", handlers.GetInstituteSummary)

	// Student results
	studentResults := protected.Group("/student-results")
	studentResults.Get("/", handlers.GetStudentResults)                // ?student_id=&subject_id=&semester_id=&exam_type=
	studentResults.Post("/", handlers.CreateStudentResult)
	studentResults.Put("/:id", handlers.UpdateStudentResult)
	studentResults.Delete("/:id", handlers.DeleteStudentResult)
	studentResults.Get("/subject/:subjectId", handlers.GetResultsBySubject) // ?semester_id=
}
