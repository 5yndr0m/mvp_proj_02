package services

// CalculateTeacherPayout returns the amount owed to a teacher for a class,
// given the total fees collected from students for that class in a month.
//
//	totalCollected: sum of all PAID student invoices for the class in the month
//	payoutPercentage: Class.PayoutPercentage
func CalculateTeacherPayout(totalCollected float64, payoutPercentage float64) float64 {
	return (totalCollected * payoutPercentage) / 100
}

// CalculateStaffCommission returns the commission owed to a staff member,
// given the institute's net after teacher payouts.
//
//	instituteNet: totalCollected - teacherPayout
//	commissionPercentage: User.CommissionPercentage
func CalculateStaffCommission(instituteNet float64, commissionPercentage float64) float64 {
	return (instituteNet * commissionPercentage) / 100
}

// CalculateInstituteNet returns what the institute retains after all payouts.
func CalculateInstituteNet(totalCollected, teacherPayout, staffCommission float64) float64 {
	return totalCollected - teacherPayout - staffCommission
}
