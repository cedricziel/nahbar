package api

import "slices"

// maxBelowWeeklyHoursMessage is what the form shows when the maximum hours
// are below the contractual weekly hours.
const maxBelowWeeklyHoursMessage = "Höchststunden dürfen nicht unter den Wochenstunden liegen"

// planningNoteMaxLength is the longest planning note, like the database check.
const planningNoteMaxLength = 80

// validateAvailability checks what the planning board reads per carer:
// distinct weekdays from 1 (Monday) to 7 (Sunday), a short note, and optional
// maximum weekly hours that do not undercut the contractual weekly hours.
func validateAvailability(errs fieldErrors, req employeeRequest) {
	seen := map[int]bool{}
	for _, day := range req.UnavailableWeekdays {
		errs.ensure(day >= 1 && day <= 7 && !seen[day], "unavailableWeekdays", "invalid")
		seen[day] = true
	}
	errs.ensure(len([]rune(req.PlanningNote)) <= planningNoteMaxLength, "planningNote", "too_long")
	if req.MaxWeeklyHours == nil {
		return
	}
	errs.ensure(*req.MaxWeeklyHours > 0 && *req.MaxWeeklyHours <= 999, "maxWeeklyHours", "out_of_range")
	errs.ensure(*req.MaxWeeklyHours <= 0 || *req.MaxWeeklyHours >= req.WeeklyHours, "maxWeeklyHours", "below_weekly_hours")
}

// weekdayList is the stored form of the weekdays: sorted, never null.
func weekdayList(days []int) []int {
	out := slices.Clone(days)
	if out == nil {
		out = []int{}
	}
	slices.Sort(out)
	return out
}
