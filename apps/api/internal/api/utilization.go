package api

import (
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
)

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

// period is a span of calendar days, both ends inclusive.
type period struct{ start, end time.Time }

// monthlyTarget derives the monthly target hours from contractual weekly hours.
// An employee who starts or leaves within the month gets the target pro-rated
// by the share of working days (Monday to Friday, without NRW holidays) from
// the start date to the exit date, both inclusive; outside that span there is
// none. exit is nil when no exit is planned. Working days within absent, the
// approved vacation and sick leave, are taken out as well.
func monthlyTarget(weeklyHours, factor float64, start time.Time, exit *time.Time, absent []period, month time.Time) float64 {
	loc := month.Location()
	monthStart := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, loc)
	due, total := dueWorkingDays(start, exit, absent, monthStart, monthStart.AddDate(0, 1, -1))
	if total == 0 {
		return 0
	}
	return weeklyHours * factor * due / total
}

// dueWorkingDays counts the working days of first to last, both inclusive, and
// among them those the employee is employed and not absent: from the start
// date to the exit date, minus the days within absent.
func dueWorkingDays(start time.Time, exit *time.Time, absent []period, first, last time.Time) (due, total float64) {
	loc := first.Location()
	from, to := first, last
	if day := inLocation(start, loc); day.After(from) {
		from = day
	}
	if exit != nil {
		if day := inLocation(*exit, loc); day.Before(to) {
			to = day
		}
	}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if isWorkingDay(d) && !absentOn(absent, d) {
			due++
		}
	}
	return due, workingDays(first, last)
}

func absentOn(absent []period, day time.Time) bool {
	for _, p := range absent {
		if !day.Before(inLocation(p.start, day.Location())) && !day.After(inLocation(p.end, day.Location())) {
			return true
		}
	}
	return false
}

// inLocation returns the calendar day of t at midnight in loc.
func inLocation(t time.Time, loc *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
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

// maxUtilizationMonths caps the range of months one utilization request sums up.
const maxUtilizationMonths = 24

var employmentTypes = map[string]bool{"full_time": true, "part_time": true, "minijob": true, "honorary": true}

// utilization lists target, planned and actual hours per active employee for a
// month, leaving out those who left before it. Team leads only see their own team; team, employmentType and location
// narrow the list further. The filter option lists ignore those filters.
func (s *Server) utilization(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	q := r.URL.Query()
	month := parseMonth(q.Get("month"))
	last := month
	if to := q.Get("to"); to != "" {
		parsed, err := time.Parse("2006-01", to)
		if err != nil || parsed.Before(month) || parsed.After(month.AddDate(0, maxUtilizationMonths-1, 0)) {
			fail(w, http.StatusBadRequest, "invalid utilization range")
			return
		}
		last = parsed
	}
	monthEnd := last.AddDate(0, 1, 0)
	employmentType := q.Get("employmentType")
	if employmentType != "" && !employmentTypes[employmentType] {
		fail(w, http.StatusBadRequest, "invalid employmentType")
		return
	}

	var months []time.Time
	absences := map[time.Time]map[string][]period{}
	for m := month; !m.After(last); m = m.AddDate(0, 1, 0) {
		approved, err := s.approvedAbsences(r, m)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load utilization")
			return
		}
		months, absences[m] = append(months, m), approved
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date, e.exit_date,
		       COALESCE(SUM(CASE WHEN v.status IN ('planned','in_progress','completed') AND `+boundVisitSQL+`
		                    THEN EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0 END),0) AS planned,
		       COALESCE(SUM(CASE WHEN v.status='completed' AND v.actual_end IS NOT NULL
		                    THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0 END),0) AS actual
		FROM employees e
		LEFT JOIN visits v ON v.employee_id=e.id AND v.tenant_id=e.tenant_id
		     AND v.planned_start >= $2 AND v.planned_start < $3
		WHERE e.tenant_id=$1 AND e.active=true AND (e.exit_date IS NULL OR e.exit_date >= $2) AND `+employeeFilterCond("e.", "e.id", 4)+`
		  AND ($10 = '' OR e.employment_type=$10)
		GROUP BY e.id, e.first_name, e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date, e.exit_date
		ORDER BY e.last_name, e.first_name`,
		append(append([]any{c.TenantID, month, monthEnd}, employeeFilterArgs(c, q.Get("team"), q.Get("location"), "")...), employmentType)...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	defer rows.Close()

	resp := UtilizationResponse{Month: month.Format("2006-01"), To: last.Format("2006-01"), Items: make([]UtilizationItem, 0, 32), CalculatedAt: time.Now()}
	for rows.Next() {
		var item UtilizationItem
		var weekly float64
		var start time.Time
		var exit *time.Time
		if err := rows.Scan(&item.EmployeeID, &item.Name, &item.Team, &item.Location, &item.EmploymentType,
			&weekly, &start, &exit, &item.PlannedHours, &item.ActualHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read utilization")
			return
		}
		for _, m := range months {
			item.TargetHours += round2(monthlyTarget(weekly, s.targetFactor(), start, exit, absences[m][item.EmployeeID], m))
		}
		item.TargetHours = round2(item.TargetHours)
		item.PlannedHours = round1(item.PlannedHours)
		item.ActualHours = round1(item.ActualHours)
		item.Utilization, item.Status = utilizationStatus(item.ActualHours, item.TargetHours)
		item.PlanPercent, _ = utilizationStatus(item.PlannedHours, item.TargetHours)
		item.Variance = round1(item.ActualHours - item.TargetHours)
		resp.TotalTarget += item.TargetHours
		resp.TotalPlanned += item.PlannedHours
		resp.TotalActual += item.ActualHours
		resp.Items = append(resp.Items, item)
	}
	resp.TotalTarget = round2(resp.TotalTarget)
	resp.TotalPlanned = round1(resp.TotalPlanned)
	resp.TotalActual = round1(resp.TotalActual)
	resp.Average, _ = utilizationStatus(resp.TotalActual, resp.TotalTarget)

	resp.Teams, resp.Locations, err = s.employeeFilterOptions(r, month)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// approvedAbsences returns the approved vacation and sick leave overlapping
// month, keyed by employee id; they reduce the target hours.
func (s *Server) approvedAbsences(r *http.Request, month time.Time) (map[string][]period, error) {
	return s.approvedAbsencesBetween(r, month, month.AddDate(0, 1, 0))
}

// approvedAbsencesBetween is approvedAbsences for the days from to before.
func (s *Server) approvedAbsencesBetween(r *http.Request, from, before time.Time) (map[string][]period, error) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT employee_id::text, start_date, end_date FROM absences
		WHERE tenant_id=$1 AND status='approved' AND type IN ('vacation','sick')
		  AND start_date < $3::date AND end_date >= $2::date`,
		claimsFrom(r.Context()).TenantID, from.Format(dayLayout), before.Format(dayLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]period{}
	for rows.Next() {
		var id string
		var p period
		if err := rows.Scan(&id, &p.start, &p.end); err != nil {
			return nil, err
		}
		out[id] = append(out[id], p)
	}
	return out, rows.Err()
}

// employeeFilterOptions returns the distinct non-empty teams and locations of
// the active employees the caller may see, leaving out those who left before
// month.
func (s *Server) employeeFilterOptions(r *http.Request, month time.Time) (teams, locations []string, err error) {
	c := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), `
		SELECT DISTINCT team, location FROM employees
		WHERE tenant_id=$1 AND active=true AND (exit_date IS NULL OR exit_date >= $2) AND `+teamScopeCond("team", "id", 3),
		append([]any{c.TenantID, month}, teamScopeParams(c, "dienstplan.lesen")...)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	teamSet, locationSet := map[string]bool{}, map[string]bool{}
	for rows.Next() {
		var team, location string
		if err := rows.Scan(&team, &location); err != nil {
			return nil, nil, err
		}
		teamSet[team], locationSet[location] = true, true
	}
	delete(teamSet, "")
	delete(locationSet, "")
	// Non-nil so empty lists encode as [] rather than null.
	return append([]string{}, slices.Sorted(maps.Keys(teamSet))...), append([]string{}, slices.Sorted(maps.Keys(locationSet))...), rows.Err()
}

// utilizationDrilldown lists the visits and the pending or approved absences
// behind one employee's monthly numbers.
func (s *Server) utilizationDrilldown(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	month := parseMonth(r.URL.Query().Get("month"))
	monthEnd := month.AddDate(0, 1, 0)

	resp := UtilizationDetail{EmployeeID: id, Month: month.Format("2006-01"), Visits: []UtilizationVisit{}, Absences: []Absence{}}
	var team string
	err := s.q(r).QueryRow(r.Context(), `SELECT first_name || ' ' || last_name, team FROM employees WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, id).Scan(&resp.Name, &team)
	if err != nil || !canManageTeam(c, "dienstplan.lesen", team, id) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}

	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.id::text, cl.first_name || ' ' || cl.last_name, st.name, v.planned_start, v.planned_end, v.status,
		       COALESCE(EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0, 0)
		FROM visits v JOIN clients cl ON cl.id=v.client_id JOIN service_types st ON st.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.planned_start >= $3 AND v.planned_start < $4 AND v.status <> 'cancelled' AND `+boundVisitSQL+`
		ORDER BY v.planned_start`, c.TenantID, id, month, monthEnd)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var v UtilizationVisit
		if err := rows.Scan(&v.ID, &v.ClientName, &v.ServiceName, &v.PlannedStart, &v.PlannedEnd, &v.Status, &v.ActualHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read visits")
			return
		}
		v.PlannedHours = round1(v.PlannedEnd.Sub(v.PlannedStart).Hours())
		v.ActualHours = round1(v.ActualHours)
		resp.Visits = append(resp.Visits, v)
	}
	rows.Close()

	arows, err := s.q(r).Query(r.Context(), absenceSelect+`
		WHERE a.tenant_id=$1 AND a.employee_id=$2 AND a.status IN ('requested','approved')
		  AND a.start_date < $4 AND a.end_date >= $3
		ORDER BY a.start_date`, c.TenantID, id, month, monthEnd)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load absences")
		return
	}
	defer arows.Close()
	for arows.Next() {
		a, err := scanAbsence(arows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read absences")
			return
		}
		resp.Absences = append(resp.Absences, a)
	}
	writeJSON(w, http.StatusOK, resp)
}
