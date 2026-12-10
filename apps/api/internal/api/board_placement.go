package api

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// The weekdays as the board words a carer who is not available on them.
var germanWeekdayAdverbs = [...]string{"sonntags", "montags", "dienstags", "mittwochs", "donnerstags", "freitags", "samstags"}

// absenceWarningWeeks is how far ahead an absence warns: a series that meets
// an absence in its first eight weeks warns, a later one does not.
const absenceWarningWeeks = 8

// placementChecks judges a series put on the planning board. A conflict
// blocks it, a warning needs the confirmation "Trotzdem anlegen". It judges
// like validateAssignment, with these differences: an overlap names the carer
// and the start, and an absence is a warning that names the period, because
// the office may plan a carer back from leave.
func (s *Server) placementChecks(r *http.Request, req assignmentRequest, client careClient) (conflicts, warnings []string, err error) {
	found, soft, err := s.validateAssignment(r, req, "")
	if err != nil {
		return nil, nil, err
	}
	first, unavailable, maxHours, err := s.placementFacts(r, req.EmployeeID)
	if err != nil {
		return nil, nil, err
	}
	conflicts, warnings = []string{}, append([]string{}, soft...)
	pattern, _ := req.pattern()
	validFrom := parseDateOrToday(req.ValidFrom)
	for _, conflict := range found {
		switch {
		case strings.HasPrefix(conflict, "Mitarbeiter:in hat bereits einen überschneidenden Einsatz"):
			conflicts = append(conflicts, first+" ist um "+req.StartTime+" schon eingeplant")
		case strings.HasPrefix(conflict, "Mitarbeiter:in ist am ") && strings.HasSuffix(conflict, " abwesend"):
			validTo, _ := parseOptionalDate(req.ValidTo)
			day, err := s.absenceInSeries(r, req, pattern, validFrom, validTo)
			if err != nil {
				return nil, nil, err
			}
			if period, ok, err := s.absencePeriodOn(r, req.EmployeeID, day); err != nil {
				return nil, nil, err
			} else if ok && day.Before(validFrom.AddDate(0, 0, 7*absenceWarningWeeks)) {
				warnings = append(warnings, first+" ist vom "+period.start.Format("02.01.")+" bis "+period.end.Format("02.01.2006")+" abwesend")
			}
		default:
			conflicts = append(conflicts, conflict)
		}
	}
	if slices.Contains(client.exclude, req.EmployeeID) {
		warnings = append(warnings, "Der Kunde möchte diese Betreuungskraft nicht")
	}
	for _, day := range pattern.weekdaysList() {
		if slices.Contains(unavailable, day) {
			warnings = append(warnings, first+" ist "+germanWeekdayAdverbs[day%7]+" nicht verfügbar")
		}
	}
	if maxHours != nil {
		monday, days := firstWeekRunning(pattern, truncateDay(time.Now()))
		start, _ := time.Parse("15:04", req.StartTime)
		end, _ := time.Parse("15:04", req.EndTime)
		planned, err := s.env(r).seriesWeekHours(req.EmployeeID, monday, end.Sub(start).Hours()*float64(days), "")
		if err != nil {
			return nil, nil, err
		}
		if planned > *maxHours {
			warnings = append(warnings, fmt.Sprintf("%s hätte %s Std. in der Woche ab %s, erlaubt sind höchstens %s Std.",
				first, germanHours(planned), monday.Format("02.01.2006"), germanHours(*maxHours)))
		}
	}
	return conflicts, dedupe(warnings), nil
}

// dedupe drops repeated strings, keeping the first of each.
func dedupe(in []string) []string {
	out := make([]string, 0, len(in))
	for _, item := range in {
		if !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	return out
}

// placementFacts reads what the checks need of a carer: the first name, the
// weekdays they are not available on and their maximum weekly hours.
func (s *Server) placementFacts(r *http.Request, employeeID string) (first string, unavailable []int, maxHours *float64, err error) {
	err = s.q(r).QueryRow(r.Context(), `
		SELECT first_name, unavailable_weekdays::int[], max_weekly_hours::float8
		FROM employees WHERE tenant_id=$1 AND id=$2`, claimsFrom(r.Context()).TenantID, employeeID).
		Scan(&first, &unavailable, &maxHours)
	return first, unavailable, maxHours, err
}

// absencePeriodOn is the approved or requested absence of the employee that
// covers day.
func (s *Server) absencePeriodOn(r *http.Request, employeeID string, day time.Time) (period, bool, error) {
	var p period
	err := s.q(r).QueryRow(r.Context(), `
		SELECT start_date, end_date FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('approved','requested') AND start_date <= $3::date AND end_date >= $3::date
		ORDER BY start_date LIMIT 1`, claimsFrom(r.Context()).TenantID, employeeID, day.Format(dayLayout)).Scan(&p.start, &p.end)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, false, nil
	}
	if err != nil {
		return p, false, err
	}
	return p, true, nil
}
