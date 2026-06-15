package handlers

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
)

// GetMonthlyOverview returns an aggregated financial snapshot for a given month.
// All four transaction types (student payments, teacher payouts, staff commissions,
// expenses) are aggregated from their respective tables — nothing is pre-computed.
//
// GET /api/finance/monthly-overview?month=YYYY-MM
func GetMonthlyOverview(c fiber.Ctx) error {
	month := c.Query("month", "")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid month format, use YYYY-MM",
		})
	}

	// ── 1. CLASS_PAYMENT revenue grouped by class ─────────────────────────────
	type classRevenueRow struct {
		ClassID      uuid.UUID `gorm:"column:class_id"`
		TotalRevenue float64   `gorm:"column:total_revenue"`
		StudentCount int       `gorm:"column:student_count"`
	}
	var revenueRows []classRevenueRow
	if err := database.DB.Raw(`
		SELECT
			class_id,
			COALESCE(SUM(amount), 0)                AS total_revenue,
			COALESCE(COUNT(DISTINCT student_id), 0) AS student_count
		FROM student_payment_records
		WHERE payment_type = 'CLASS_PAYMENT'
		  AND class_id IS NOT NULL
		  AND TO_CHAR(payment_month, 'YYYY-MM') = ?
		GROUP BY class_id
	`, month).Scan(&revenueRows).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to aggregate class revenue"})
	}

	// ── 2. ADMISSION_FEE total ────────────────────────────────────────────────
	var totalAdmissionFees float64
	database.DB.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM student_payment_records
		WHERE payment_type = 'ADMISSION_FEE'
		  AND TO_CHAR(payment_date, 'YYYY-MM') = ?
	`, month).Scan(&totalAdmissionFees)

	// ── 3. Teacher payout actuals grouped by class ────────────────────────────
	type payoutRow struct {
		ClassID      uuid.UUID `gorm:"column:class_id"`
		ActualPayout float64   `gorm:"column:actual_payout"`
	}
	var payoutRows []payoutRow
	if err := database.DB.Raw(`
		SELECT
			class_id,
			COALESCE(SUM(amount), 0) AS actual_payout
		FROM teacher_payout_records
		WHERE TO_CHAR(payout_month, 'YYYY-MM') = ?
		GROUP BY class_id
	`, month).Scan(&payoutRows).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to aggregate teacher payouts"})
	}

	// ── 4. Staff commissions total ────────────────────────────────────────────
	var totalStaffCommissions float64
	database.DB.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM staff_commission_records
		WHERE TO_CHAR(payment_month, 'YYYY-MM') = ?
	`, month).Scan(&totalStaffCommissions)

	// ── 5. Expenses by category ───────────────────────────────────────────────
	type categoryRow struct {
		Category string  `gorm:"column:category"`
		Total    float64 `gorm:"column:total"`
	}
	var categoryRows []categoryRow
	database.DB.Raw(`
		SELECT
			category,
			COALESCE(SUM(amount), 0) AS total
		FROM expense_records
		WHERE TO_CHAR(expense_date, 'YYYY-MM') = ?
		GROUP BY category
	`, month).Scan(&categoryRows)

	// ── 6. Collect all class IDs that appear in revenue or payouts ─────────────
	classIDSet := make(map[string]bool)
	revenueMap := make(map[string]classRevenueRow)
	for _, r := range revenueRows {
		key := r.ClassID.String()
		classIDSet[key] = true
		revenueMap[key] = r
	}
	payoutMap := make(map[string]float64)
	for _, p := range payoutRows {
		key := p.ClassID.String()
		classIDSet[key] = true
		payoutMap[key] = p.ActualPayout
	}

	// ── 7. Load class + teacher metadata for all involved classes ──────────────
	type classMetaRow struct {
		ClassID          uuid.UUID `gorm:"column:class_id"`
		ClassName        string    `gorm:"column:class_name"`
		PayoutPercentage float64   `gorm:"column:payout_percentage"`
		TeacherID        uuid.UUID `gorm:"column:teacher_id"`
		TeacherName      string    `gorm:"column:teacher_name"`
	}
	classMeta := make(map[string]classMetaRow)

	if len(classIDSet) > 0 {
		classIDs := make([]string, 0, len(classIDSet))
		for id := range classIDSet {
			classIDs = append(classIDs, id)
		}
		var metaRows []classMetaRow
		if err := database.DB.Raw(`
			SELECT
				c.id              AS class_id,
				c.name            AS class_name,
				c.payout_percentage,
				c.teacher_id,
				t.full_name       AS teacher_name
			FROM classes c
			JOIN teachers t ON t.id = c.teacher_id
			WHERE c.id IN (?)
		`, classIDs).Scan(&metaRows).Error; err == nil {
			for _, m := range metaRows {
				classMeta[m.ClassID.String()] = m
			}
		}
	}

	// ── 8. Assemble class breakdown ────────────────────────────────────────────
	breakdown := make([]dto.ClassBreakdownItem, 0, len(classIDSet))
	var totalStudentRevenue float64
	var totalTeacherPayouts float64

	for classID := range classIDSet {
		rev := revenueMap[classID]
		actualPayout := payoutMap[classID]
		meta := classMeta[classID]

		expectedPayout := rev.TotalRevenue * (meta.PayoutPercentage / 100.0)

		var status dto.ClassPayoutStatus
		switch {
		case actualPayout <= 0:
			status = dto.ClassPayoutStatusUnpaid
		case actualPayout >= expectedPayout-dto.PayoutTolerance:
			status = dto.ClassPayoutStatusPaid
		default:
			status = dto.ClassPayoutStatusPartial
		}

		breakdown = append(breakdown, dto.ClassBreakdownItem{
			ClassID:          classID,
			ClassName:        meta.ClassName,
			TeacherID:        meta.TeacherID.String(),
			TeacherName:      meta.TeacherName,
			PayoutPercentage: meta.PayoutPercentage,
			StudentCount:     rev.StudentCount,
			TotalRevenue:     rev.TotalRevenue,
			ExpectedPayout:   expectedPayout,
			ActualPayout:     actualPayout,
			PayoutStatus:     status,
		})

		totalStudentRevenue += rev.TotalRevenue
		totalTeacherPayouts += actualPayout
	}

	// ── 9. Build expense category map ─────────────────────────────────────────
	expenseByCategory := make(map[string]float64)
	var totalExpenses float64
	for _, c := range categoryRows {
		expenseByCategory[c.Category] = c.Total
		totalExpenses += c.Total
	}

	// ── 10. Compute derived totals ────────────────────────────────────────────
	netRevenue := totalStudentRevenue - totalTeacherPayouts
	instituteIncome := netRevenue - totalStaffCommissions - totalExpenses

	resp := dto.MonthlyOverviewResponse{
		Month:                 month,
		TotalStudentRevenue:   totalStudentRevenue,
		TotalAdmissionFees:    totalAdmissionFees,
		TotalCollected:        totalStudentRevenue + totalAdmissionFees,
		TotalTeacherPayouts:   totalTeacherPayouts,
		NetRevenue:            netRevenue,
		TotalStaffCommissions: totalStaffCommissions,
		TotalExpenses:         totalExpenses,
		InstituteIncome:       instituteIncome,
		ClassBreakdown:        breakdown,
		ExpenseByCategory:     expenseByCategory,
		GeneratedAt:           time.Now(),
	}

	return c.JSON(resp)
}

// GetClassRevenue returns revenue details for a specific class in a month.
// Used by the teacher payout form to auto-fill total_revenue_collected.
//
// GET /api/finance/class-revenue?month=YYYY-MM&class_id=UUID
func GetClassRevenue(c fiber.Ctx) error {
	month := c.Query("month", "")
	classIDStr := c.Query("class_id", "")

	if month == "" || classIDStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "month (YYYY-MM) and class_id are required",
		})
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid month format, use YYYY-MM",
		})
	}
	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid class_id format",
		})
	}

	// Load class + teacher metadata
	type classMeta struct {
		ClassID          uuid.UUID `gorm:"column:class_id"`
		ClassName        string    `gorm:"column:class_name"`
		PayoutPercentage float64   `gorm:"column:payout_percentage"`
		TeacherID        uuid.UUID `gorm:"column:teacher_id"`
		TeacherName      string    `gorm:"column:teacher_name"`
	}
	var meta classMeta
	if err := database.DB.Raw(`
		SELECT
			c.id              AS class_id,
			c.name            AS class_name,
			c.payout_percentage,
			c.teacher_id,
			t.full_name       AS teacher_name
		FROM classes c
		JOIN teachers t ON t.id = c.teacher_id
		WHERE c.id = ?
		LIMIT 1
	`, classID).Scan(&meta).Error; err != nil || meta.ClassName == "" {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Class not found",
		})
	}

	// Revenue from student payments
	var totalRevenue float64
	var studentCount int
	type revenueResult struct {
		TotalRevenue float64 `gorm:"column:total_revenue"`
		StudentCount int     `gorm:"column:student_count"`
	}
	var rv revenueResult
	database.DB.Raw(`
		SELECT
			COALESCE(SUM(amount), 0)                AS total_revenue,
			COALESCE(COUNT(DISTINCT student_id), 0) AS student_count
		FROM student_payment_records
		WHERE payment_type = 'CLASS_PAYMENT'
		  AND class_id = ?
		  AND TO_CHAR(payment_month, 'YYYY-MM') = ?
	`, classID, month).Scan(&rv)
	totalRevenue = rv.TotalRevenue
	studentCount = rv.StudentCount

	// Already-recorded teacher payouts for this class/month
	var actualPayout float64
	database.DB.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM teacher_payout_records
		WHERE class_id = ?
		  AND TO_CHAR(payout_month, 'YYYY-MM') = ?
	`, classID, month).Scan(&actualPayout)

	expectedPayout := totalRevenue * (meta.PayoutPercentage / 100.0)
	netRemaining := totalRevenue - actualPayout

	resp := dto.ClassRevenueResponse{
		ClassID:          meta.ClassID.String(),
		ClassName:        meta.ClassName,
		TeacherID:        meta.TeacherID.String(),
		TeacherName:      meta.TeacherName,
		PayoutPercentage: meta.PayoutPercentage,
		StudentCount:     studentCount,
		TotalRevenue:     totalRevenue,
		ExpectedPayout:   expectedPayout,
		ActualPayout:     actualPayout,
		NetRemaining:     netRemaining,
	}

	return c.JSON(resp)
}
