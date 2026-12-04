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
func (s *Server) weekHoursWarning(r *http.Request, employeeID string, week time.Time, extraHours float64, plannedSQL string, args ...any) (string, error) {
	c := claimsFrom(r.Context())
	var contracted, planned float64
	err := s.q(r).QueryRow(r.Context(),
		`SELECT e.weekly_hours, COALESCE(`+plannedSQL+`, 0) FROM employees e WHERE e.tenant_id=$1 AND e.id=$2`,
		append([]any{c.TenantID, employeeID, week.Format("2006-01-02")}, args...)...).Scan(&contracted, &planned)
	if err != nil {
		return "", err
	}
	return weeklyHoursWarning(planned+extraHours, contracted, week), nil
}

// seriesWeekHoursSQL sums the other active series valid in the week ($4 is the
// series being edited, if any).
const seriesWeekHoursSQL = `(SELECT SUM(EXTRACT(EPOCH FROM (a.end_time-a.start_time))/3600.0) FROM assignments a
	WHERE a.tenant_id=e.tenant_id AND a.employee_id=e.id AND a.active AND a.id IS DISTINCT FROM $4::uuid
	  AND a.valid_from <= $3::date + 6 AND (a.valid_to IS NULL OR a.valid_to >= $3::date))`

// visitWeekHoursSQL sums the live visits planned in the week ($4 is the visit
// being moved, whose hours the caller adds itself).
const visitWeekHoursSQL = `(SELECT SUM(EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0) FROM visits v
	WHERE v.tenant_id=e.tenant_id AND v.employee_id=e.id AND v.status IN ('planned','in_progress','completed')
	  AND v.id <> $4::uuid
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
func (s *Server) employeeExit(r *http.Request, employeeID string) (*time.Time, error) {
	var exit *time.Time
	err := s.q(r).QueryRow(r.Context(), `SELECT exit_date FROM employees WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, employeeID).Scan(&exit)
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
