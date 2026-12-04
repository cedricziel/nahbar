package api

import "time"

// defaultTargetFactor converts contractual weekly hours into monthly hours.
const defaultTargetFactor = 4.33

// Utilization below underUtilizedBelow percent is flagged as under-utilized,
// above overUtilizedAbove percent as over-utilized.
const (
	underUtilizedBelow = 70.0
	overUtilizedAbove  = 100.0
)

// targetFactor is the configured weeks-per-month factor, 4.33 unless overridden.
func (s *Server) targetFactor() float64 {
	if s.cfg.TargetHoursFactor > 0 {
		return s.cfg.TargetHoursFactor
	}
	return defaultTargetFactor
}

// monthlyTarget derives the monthly target hours from contractual weekly hours.
// An employee who starts within the month gets the target pro-rated by the
// share of working days (Monday to Friday, without NRW holidays) from the
// start date to the month's end; one who starts later gets none.
func monthlyTarget(weeklyHours, factor float64, start, month time.Time) float64 {
	full := weeklyHours * factor
	monthStart := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	monthEnd := monthStart.AddDate(0, 1, -1)
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, month.Location())
	if start.After(monthEnd) {
		return 0
	}
	if !start.After(monthStart) {
		return full
	}
	total := workingDays(monthStart, monthEnd)
	if total == 0 {
		return 0
	}
	return full * workingDays(start, monthEnd) / total
}

// utilizationStatus returns the utilization in percent (one decimal) of hours
// against target together with its warning status.
func utilizationStatus(hours, target float64) (float64, string) {
	if target <= 0 {
		return 0, "informativ"
	}
	percent := round1(hours / target * 100)
	switch {
	case percent < underUtilizedBelow:
		return percent, "unterausgelastet"
	case percent > overUtilizedAbove:
		return percent, "ueberausgelastet"
	}
	return percent, "ok"
}
