package middleware

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/example/cms-backend/database"
	"github.com/example/cms-backend/models"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// routeAuditMap maps "METHOD /path/pattern" to an audit action type and the table it affects.
// The path pattern should match Fiber's route format, e.g. /api/students/:id.
// Only state-changing routes are listed — GET requests are not audited.
var routeAuditMap = map[string]struct {
	ActionType    string
	TableAffected string
}{
	// Auth
	"POST /api/auth/login": {models.AuditLogin, "users"},

	// Admin user management
	"POST /api/admin/register":          {models.AuditUserAdded, "users"},
	"PUT /api/admin/users/:id":          {models.AuditUserUpdated, "users"},
	"PATCH /api/admin/users/:id/toggle": {models.AuditUserToggled, "users"},
	"DELETE /api/admin/users/:id":       {models.AuditUserDeleted, "users"},

	// Students
	"POST /api/students":                                {models.AuditStudentAdmission, "students"},
	"PUT /api/students/:id":                             {models.AuditStudentUpdated, "students"},
	"PATCH /api/students/:id/admission-fee":             {models.AuditStudentUpdated, "students"},
	"PATCH /api/students/:id/communication-preferences": {models.AuditStudentUpdated, "students"},

	// Teachers
	"POST /api/teachers":             {models.AuditTeacherAdded, "teachers"},
	"PUT /api/teachers/:id":          {models.AuditTeacherUpdated, "teachers"},
	"PUT /api/teachers/:id/subjects": {models.AuditTeacherUpdated, "teachers"},
	"PATCH /api/teachers/:id/toggle": {models.AuditTeacherToggled, "teachers"},

	// Subjects
	"POST /api/subjects":              {models.AuditSubjectAdded, "subjects"},
	"PATCH /api/subjects/:id/archive": {models.AuditSubjectArchived, "subjects"},
	"PATCH /api/subjects/:id/restore": {models.AuditSubjectRestored, "subjects"},
	"DELETE /api/subjects/:id/force":  {models.AuditSubjectDeleted, "subjects"},

	// Classrooms
	"POST /api/classrooms":             {models.AuditClassroomAdded, "classrooms"},
	"PUT /api/classrooms/:id":          {models.AuditClassroomUpdated, "classrooms"},
	"PATCH /api/classrooms/:id/usable": {models.AuditClassroomUpdated, "classrooms"},

	// Classes
	"POST /api/classes":             {models.AuditClassAdded, "classes"},
	"PUT /api/classes/:id":          {models.AuditClassUpdated, "classes"},
	"PATCH /api/classes/:id/status": {models.AuditClassUpdated, "classes"},

	// Schedules
	"POST /api/schedules":       {models.AuditScheduleCreated, "class_schedules"},
	"PUT /api/schedules/:id":    {models.AuditScheduleUpdated, "class_schedules"},
	"DELETE /api/schedules/:id": {models.AuditScheduleDeleted, "class_schedules"},

	// Sessions
	"POST /api/sessions":              {models.AuditSessionCreated, "class_sessions"},
	"POST /api/sessions/generate":     {models.AuditSessionsGenerated, "class_sessions"},
	"PATCH /api/sessions/:id/start":   {models.AuditSessionStarted, "class_sessions"},
	"PATCH /api/sessions/:id/end":     {models.AuditSessionEnded, "class_sessions"},
	"DELETE /api/sessions/:id/cancel": {models.AuditSessionCancelled, "class_sessions"},

	// Enrollments
	"POST /api/enrollments":                 {models.AuditEnrollmentCreated, "enrollments"},
	"PATCH /api/enrollments/:id/drop":       {models.AuditEnrollmentDropped, "enrollments"},
	"PATCH /api/enrollments/:id/reactivate": {models.AuditEnrollmentUpdated, "enrollments"},
	"PATCH /api/enrollments/:id/complete":   {models.AuditEnrollmentCompleted, "enrollments"},
	"PATCH /api/enrollments/bulk/complete":  {models.AuditEnrollmentCompleted, "enrollments"},

	// Attendance
	"POST /api/attendance":      {models.AuditAttendanceMarked, "attendances"},
	"POST /api/attendance/bulk": {models.AuditAttendanceMarked, "attendances"},

	// Draft student registration
	"POST /api/draft-students/:id/approve": {models.AuditDraftApproved, "draft_students"},
	"POST /api/draft-students/:id/reject":  {models.AuditDraftRejected, "draft_students"},

	// Financial Records
	"POST /api/student-payments":       {models.AuditPaymentRecorded, "student_payment_records"},
	"PUT /api/student-payments/:id":    {models.AuditPaymentRecorded, "student_payment_records"},
	"DELETE /api/student-payments/:id": {models.AuditPaymentDeleted, "student_payment_records"},

	"POST /api/teacher-payouts":       {models.AuditPayoutProcessed, "teacher_payout_records"},
	"PUT /api/teacher-payouts/:id":    {models.AuditPayoutProcessed, "teacher_payout_records"},
	"DELETE /api/teacher-payouts/:id": {models.AuditPayoutDeleted, "teacher_payout_records"},

	"POST /api/staff-commissions":       {models.AuditPayoutProcessed, "staff_commission_records"},
	"PUT /api/staff-commissions/:id":    {models.AuditPayoutProcessed, "staff_commission_records"},
	"DELETE /api/staff-commissions/:id": {models.AuditPayoutDeleted, "staff_commission_records"},

	"POST /api/expense-records":       {models.AuditExpenseAdded, "expense_records"},
	"PUT /api/expense-records/:id":    {models.AuditExpenseUpdated, "expense_records"},
	"DELETE /api/expense-records/:id": {models.AuditExpenseDeleted, "expense_records"},
}

// AuditLogger is a middleware that writes a SystemAuditLog entry after every
// state-changing request (POST, PUT, PATCH, DELETE) made by an authenticated user.
//
// It logs both successful and failed (>= 400) responses so that attempted
// unauthorized or invalid operations are also recorded.
//
// Place this middleware AFTER JWTMiddleware so user_id and role are available in Locals.
func AuditLogger(c fiber.Ctx) error {
	// Pass through to the handler first
	err := c.Next()

	// Only audit state-changing methods
	method := c.Method()
	if method == "GET" || method == "HEAD" || method == "OPTIONS" {
		return err
	}

	// Only audit authenticated requests
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return err
	}

	userID, parseErr := uuid.Parse(userIDStr)
	if parseErr != nil {
		return err
	}

	// Resolve the route pattern (e.g. /api/students/:id) and look it up.
	// Strip trailing slash so the map works regardless of how Fiber formats the path.
	routePattern := strings.TrimRight(c.Route().Path, "/")
	if routePattern == "" {
		routePattern = "/"
	}
	lookupKey := method + " " + routePattern
	meta, found := routeAuditMap[lookupKey]
	if !found {
		// Route is not mapped — skip silently rather than failing the request
		return err
	}

	// Extract the record ID from the route param if present (:id)
	// Falls back to a nil UUID for creation endpoints where ID is not in the URL
	recordID := uuid.Nil
	if idParam := c.Params("id"); idParam != "" {
		if parsed, parseErr := uuid.Parse(idParam); parseErr == nil {
			recordID = parsed
		}
	}

	// Build a human-readable description
	description := buildDescription(meta.ActionType, c)

	// Capture request body as NewValues for audit trail
	// We store raw body JSON so reviewers can see what was submitted
	var newValues *string
	if v := sanitiseBody(c.Body()); v != "" {
		newValues = &v
	}

	// Get client IP, respecting proxy headers
	ipAddress := c.Get("X-Forwarded-For")
	if ipAddress == "" {
		ipAddress = c.IP()
	}
	// X-Forwarded-For can be a comma-separated list — take the first (original client)
	if idx := strings.Index(ipAddress, ","); idx != -1 {
		ipAddress = strings.TrimSpace(ipAddress[:idx])
	}

	auditLog := models.SystemAuditLog{
		ActionType:    meta.ActionType,
		TableAffected: meta.TableAffected,
		RecordID:      recordID,
		Description:   description,
		NewValues:     newValues,
		IPAddress:     ipAddress,
		UserID:        userID,
	}

	// Write asynchronously so audit logging never slows down the response
	go func() {
		if dbErr := database.DB.Create(&auditLog).Error; dbErr != nil {
			log.Printf("[AUDIT ERROR] Failed to write audit log for %s %s: %v", method, c.Path(), dbErr)
		}
	}()

	return err
}

// buildDescription returns a plain-English summary of the action for the audit log.
func buildDescription(actionType string, c fiber.Ctx) string {
	descriptions := map[string]string{
		models.AuditLogin:               "User logged in",
		models.AuditLogout:              "User logged out",
		models.AuditUserAdded:           "New user account created",
		models.AuditUserUpdated:         "User account updated",
		models.AuditUserToggled:         "User account status toggled",
		models.AuditUserDeleted:         "User account deleted",
		models.AuditStudentAdmission:    "New student admitted",
		models.AuditStudentUpdated:      "Student record updated",
		models.AuditTeacherAdded:        "New teacher added",
		models.AuditTeacherUpdated:      "Teacher record updated",
		models.AuditTeacherToggled:      "Teacher status toggled",
		models.AuditSubjectAdded:        "New subject added",
		models.AuditSubjectArchived:     "Subject archived",
		models.AuditSubjectRestored:     "Subject restored",
		models.AuditSubjectDeleted:      "Subject permanently deleted",
		models.AuditClassroomAdded:      "New classroom added",
		models.AuditClassroomUpdated:    "Classroom updated",
		models.AuditClassAdded:          "New class created",
		models.AuditClassUpdated:        "Class updated",
		models.AuditScheduleCreated:     "Class schedule created",
		models.AuditScheduleUpdated:     "Class schedule updated",
		models.AuditScheduleDeleted:     "Class schedule deleted",
		models.AuditSessionCreated:      "Class session created",
		models.AuditSessionUpdated:      "Class session updated",
		models.AuditSessionsGenerated:   "Sessions generated from schedules",
		models.AuditSessionStarted:      "Class session started",
		models.AuditSessionEnded:        "Class session ended",
		models.AuditSessionCancelled:    "Class session cancelled",
		models.AuditEnrollmentCreated:   "Student enrolled in class",
		models.AuditEnrollmentUpdated:   "Enrollment updated",
		models.AuditEnrollmentDropped:   "Student dropped from class",
		models.AuditEnrollmentCompleted: "Enrollment marked complete",
		models.AuditAttendanceMarked:    "Attendance marked",
		models.AuditPaymentRecorded:     "Payment recorded",
		models.AuditPaymentDeleted:      "Payment record deleted",
		models.AuditPayoutProcessed:     "Payout processed",
		models.AuditPayoutDeleted:       "Payout record deleted",
		models.AuditExpenseAdded:        "Expense recorded",
		models.AuditExpenseUpdated:      "Expense record updated",
		models.AuditExpenseDeleted:      "Expense record deleted",
		models.AuditDraftApproved:       "Draft student registration approved",
		models.AuditDraftRejected:       "Draft student registration rejected",
	}

	if desc, ok := descriptions[actionType]; ok {
		return desc
	}
	return actionType
}

// sanitiseBody takes the raw request body and removes sensitive fields
// (passwords, tokens) before storing in the audit log.
func sanitiseBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		// Not valid JSON — don't store it
		return ""
	}

	// Remove sensitive fields before storing
	sensitiveFields := []string{"password", "password_hash", "token"}
	for _, field := range sensitiveFields {
		delete(data, field)
	}

	sanitised, err := json.Marshal(data)
	if err != nil {
		return ""
	}
	return string(sanitised)
}
