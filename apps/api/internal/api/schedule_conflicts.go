package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// hoursStrongPercent is where a weekly overrun is reported as "deutlich".
// Both levels stay soft warnings; they never block saving.
const hoursStrongPercent = 120

// writeConflict answers a refused change with the hard conflicts and any soft
// warnings found alongside them. "error" carries the first conflict for clients
// that only show a single message.
func writeConflict(w http.ResponseWriter, conflicts, warnings []string) {
	writeGerman(w, http.StatusConflict, map[string]any{"error": conflicts[0], "conflicts": conflicts, "warnings": warnings})
}

// weeklyHoursWarning returns the German warning for an employee planned above
// the contracted weekly hours, or "" while the plan fits. No contracted hours
// (honorary staff) never warn.
func weeklyHoursWarning(planned, contracted float64, week time.Time) string {
	if contracted <= 0 || planned <= contracted {
		return ""
	}
	_, kw := week.ISOWeek()
	detail := fmt.Sprintf("%s h geplant bei %s h Vertrag (KW %d)", germanHours(planned), germanHours(contracted), kw)
	if planned*100 > contracted*hoursStrongPercent {
		return fmt.Sprintf("Wochenstunden deutlich überschritten (%.0f %%): %s", math.Round(planned/contracted*100), detail)
	}
	return "Wochenstunden überschritten: " + detail
}

func germanHours(h float64) string {
	return strings.Replace(strconv.FormatFloat(round1(h), 'f', -1, 64), ".", ",", 1)
}

// weekHoursWarning compares the contracted hours of an employee with the
// planned ones of the ISO week starting at week plus extraHours for the change
// being checked. plannedSQL is a scalar subquery over the employee alias e with
// $3 as the week start and the given args from $4 on.
func (e actionEnv) weekHoursWarning(employeeID string, week time.Time, extraHours float64, plannedSQL string, args ...any) (string, error) {
	var contracted, planned float64
	err := e.Q.QueryRow(e.Ctx,
		`SELECT e.weekly_hours, COALESCE(`+plannedSQL+`, 0) FROM employees e WHERE e.tenant_id=$1 AND e.id=$2`,
		append([]any{e.Claims.TenantID, employeeID, week.Format("2006-01-02")}, args...)...).Scan(&contracted, &planned)
	if err != nil {
		return "", err
	}
	return weeklyHoursWarning(planned+extraHours, contracted, week), nil
}

// otherSeriesSQL lists the active series of an employee ($2) that overlap a
// time of day ($4 to $5) and a validity ($6 to $7, open-ended when NULL), with
// the fields their pattern needs. $3 is the series being edited, if any.
const otherSeriesSQL = `
	SELECT a.weekday, to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''), a.interval_weeks,
	       COALESCE(to_char(a.anchor_week,'YYYY-MM-DD'),''), ` + patternColumnsSQL + `,
	       EXTRACT(EPOCH FROM (a.end_time-a.start_time))/3600.0
	FROM assignments a
	WHERE a.tenant_id=$1 AND a.employee_id=$2 AND a.active AND a.id IS DISTINCT FROM $3::uuid
	  AND a.start_time < $5::time AND a.end_time > $4::time
	  AND a.valid_from <= COALESCE($7::date, 'infinity'::date) AND COALESCE(a.valid_to, 'infinity'::date) >= $6::date`

// overlappingSeries finds the first day on which another series of the
// employee, at an overlapping time of day, runs together with the new one.
func (s *Server) overlappingSeries(r *http.Request, req assignmentRequest, pattern seriesPattern, excludeID string) (time.Time, bool, error) {
	var validTo any
	if pattern.ValidTo != nil {
		validTo = pattern.ValidTo.Format(dayLayout)
	}
	rows, err := s.q(r).Query(r.Context(), otherSeriesSQL, claimsFrom(r.Context()).TenantID, req.EmployeeID, nilIfEmpty(excludeID),
		req.StartTime, req.EndTime, pattern.ValidFrom.Format(dayLayout), validTo)
	if err != nil {
		return time.Time{}, false, err
	}
	defer rows.Close()
	var (
		first time.Time
		found bool
	)
	for rows.Next() {
		other, _, err := scanOtherSeries(rows)
		if err != nil {
			return time.Time{}, false, err
		}
		if day, ok := firstSharedDay(pattern, other); ok && (!found || day.Before(first)) {
			first, found = day, true
		}
	}
	return first, found, rows.Err()
}

// scanOtherSeries reads a row of otherSeriesSQL: the pattern and the hours of
// the series.
func scanOtherSeries(row interface{ Scan(...any) error }) (seriesPattern, float64, error) {
	var (
		a     Assignment
		hours float64
	)
	targets := append([]any{&a.Weekday, &a.ValidFrom, &a.ValidTo, &a.IntervalWeeks, &a.AnchorWeek}, a.PatternFields.targets()...)
	if err := row.Scan(append(targets, &hours)...); err != nil {
		return seriesPattern{}, 0, err
	}
	return patternOf(a), hours, nil
}

// seriesWeekHoursWarning compares the contracted hours of an employee with the
// hours their series run in the week starting on monday, plus extraHours for
// the series being checked; excludeID is the series being edited, if any.
func (e actionEnv) seriesWeekHoursWarning(employeeID string, monday time.Time, extraHours float64, excludeID string) (string, error) {
	var contracted float64
	if err := e.Q.QueryRow(e.Ctx, `SELECT weekly_hours FROM employees WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, employeeID).Scan(&contracted); err != nil {
		return "", err
	}
	planned, err := e.seriesWeekHours(employeeID, monday, extraHours, excludeID)
	if err != nil {
		return "", err
	}
	return weeklyHoursWarning(planned, contracted, monday), nil
}

// seriesWeekHours is the hours the series of the employee run in the week
// starting on monday, plus extraHours; excludeID is a series left out.
func (e actionEnv) seriesWeekHours(employeeID string, monday time.Time, extraHours float64, excludeID string) (float64, error) {
	rows, err := e.Q.Query(e.Ctx, otherSeriesSQL, e.Claims.TenantID, employeeID, nilIfEmpty(excludeID),
		"00:00", "24:00", monday.Format(dayLayout), monday.AddDate(0, 0, 6).Format(dayLayout))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	planned := extraHours
	for rows.Next() {
		other, hours, err := scanOtherSeries(rows)
		if err != nil {
			return 0, err
		}
		planned += hours * float64(seriesDaysInWeek(other, monday))
	}
	return planned, rows.Err()
}

// visitWeekHoursSQL sums the live visits planned in the week ($4 is the visit
// being moved, whose hours the caller adds itself).
const visitWeekHoursSQL = `(SELECT SUM(EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0) FROM visits v
	WHERE v.tenant_id=e.tenant_id AND v.employee_id=e.id AND v.status IN ('planned','in_progress','completed')
	  AND ` + boundVisitSQL + ` AND v.id <> $4::uuid
	  AND v.planned_start >= $3::date AND v.planned_start < $3::date + 7)`

// clientConflicts blocks series for clients that are not active or whose care
// period does not cover the whole series (validTo nil means open-ended).
func (s *Server) clientConflicts(r *http.Request, clientID string, validFrom time.Time, validTo *time.Time) ([]string, error) {
	c := claimsFrom(r.Context())
	var (
		status string
		start  time.Time
		end    *time.Time
	)
	err := s.q(r).QueryRow(r.Context(),
		`SELECT status, start_date, end_date FROM clients WHERE tenant_id=$1 AND id=$2`, c.TenantID, clientID).
		Scan(&status, &start, &end)
	if errors.Is(err, pgx.ErrNoRows) {
		return []string{"Kunde nicht gefunden"}, nil
	}
	if err != nil {
		return nil, err
	}
	const iso, german = "2006-01-02", "02.01.2006"
	labels := map[string]string{"paused": "pausiert", "ended": "beendet"}
	out := []string{}
	if status != "active" {
		out = append(out, "Kunde ist nicht aktiv (Status: "+labels[status]+")")
	}
	if validFrom.Format(iso) < start.Format(iso) {
		out = append(out, "Einsatz beginnt vor dem Kundenstart am "+start.Format(german))
	}
	if end != nil && (validTo == nil || validTo.Format(iso) > end.Format(iso)) {
		out = append(out, "Einsatz endet nach dem Kundenende am "+end.Format(german))
	}
	return out, nil
}

// employeeExit returns the employee's exit date, nil when none is planned.
func (e actionEnv) employeeExit(employeeID string) (*time.Time, error) {
	var exit *time.Time
	err := e.Q.QueryRow(e.Ctx, `SELECT exit_date FROM employees WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, employeeID).Scan(&exit)
	return exit, err
}

// seriesExitConflict blocks series that start after the employee's exit or
// run past it (validTo nil means open-ended).
func seriesExitConflict(exit *time.Time, validFrom time.Time, validTo *time.Time) string {
	switch {
	case exit == nil:
		return ""
	case validFrom.After(*exit):
		return "Mitarbeiter:in ist nach dem Austritt am " + exit.Format("02.01.2006") + " nicht mehr einplanbar"
	case validTo == nil || validTo.After(*exit):
		return "Mitarbeiter:in scheidet am " + exit.Format("02.01.2006") + " aus – die Serie muss spätestens an diesem Tag enden"
	}
	return ""
}

// contractEndWarning warns when planning runs past the end of the employee's
// fixed-term contract; lastDay is the last day planned, nil for an open-ended
// series. Unlike the exit date the contract end never blocks: such contracts
// are often extended.
func (e actionEnv) contractEndWarning(employeeID string, lastDay *time.Time) (string, error) {
	var (
		firstName string
		end       *time.Time
	)
	if err := e.Q.QueryRow(e.Ctx, `SELECT first_name, contract_end FROM employees WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, employeeID).Scan(&firstName, &end); err != nil {
		return "", err
	}
	if end == nil || (lastDay != nil && !lastDay.After(*end)) {
		return "", nil
	}
	return "Die Befristung von " + firstName + " endet am " + end.Format("02.01.2006"), nil
}
