package api

import (
	"net/http"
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

var employmentTypes = map[string]bool{"full_time": true, "part_time": true, "minijob": true, "honorary": true}

// utilization lists target, planned and actual hours per active employee for a
// month. Team leads only see their own team; team, employmentType and location
// narrow the list further. The filter option lists ignore those filters.
func (s *Server) utilization(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	q := r.URL.Query()
	month := parseMonth(q.Get("month"))
	monthEnd := month.AddDate(0, 1, 0)
	employmentType := q.Get("employmentType")
	if employmentType != "" && !employmentTypes[employmentType] {
		fail(w, http.StatusBadRequest, "invalid employmentType")
		return
	}

	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date,
		       COALESCE(SUM(CASE WHEN v.status IN ('planned','in_progress','completed')
		                    THEN EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0 END),0) AS planned,
		       COALESCE(SUM(CASE WHEN v.status='completed' AND v.actual_end IS NOT NULL
		                    THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0 END),0) AS actual
		FROM employees e
		LEFT JOIN visits v ON v.employee_id=e.id AND v.tenant_id=e.tenant_id
		     AND v.planned_start >= $2 AND v.planned_start < $3
		WHERE e.tenant_id=$1 AND e.active=true AND `+teamScopeCond("e.team", 4)+`
		  AND ($6 = '' OR e.team=$6) AND ($7 = '' OR e.employment_type=$7) AND ($8 = '' OR e.location=$8)
		GROUP BY e.id, e.first_name, e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date
		ORDER BY e.last_name, e.first_name`,
		append([]any{c.TenantID, month, monthEnd}, append(teamScopeParams(c), q.Get("team"), employmentType, q.Get("location"))...)...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	defer rows.Close()

	resp := UtilizationResponse{Month: month.Format("2006-01"), Items: make([]UtilizationItem, 0, 32), CalculatedAt: time.Now()}
	for rows.Next() {
		var item UtilizationItem
		var weekly float64
		var start time.Time
		if err := rows.Scan(&item.EmployeeID, &item.Name, &item.Team, &item.Location, &item.EmploymentType,
			&weekly, &start, &item.PlannedHours, &item.ActualHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read utilization")
			return
		}
		item.TargetHours = round2(monthlyTarget(weekly, s.targetFactor(), start, month))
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

	resp.Teams, resp.Locations, err = s.employeeFilterOptions(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// employeeFilterOptions returns the distinct non-empty teams and locations of
// the active employees the caller may see.
func (s *Server) employeeFilterOptions(r *http.Request) (teams, locations []string, err error) {
	c := claimsFrom(r.Context())
	for _, col := range []struct {
		column string
		into   *[]string
	}{{"team", &teams}, {"location", &locations}} {
		*col.into = []string{}
		rows, qerr := s.q(r).Query(r.Context(), `
			SELECT DISTINCT `+col.column+` FROM employees
			WHERE tenant_id=$1 AND active=true AND `+col.column+` <> '' AND `+teamScopeCond("team", 2)+`
			ORDER BY 1`, append([]any{c.TenantID}, teamScopeParams(c)...)...)
		if qerr != nil {
			return nil, nil, qerr
		}
		for rows.Next() {
			var v string
			if err = rows.Scan(&v); err != nil {
				rows.Close()
				return nil, nil, err
			}
			*col.into = append(*col.into, v)
		}
		rows.Close()
	}
	return teams, locations, nil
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
	if err != nil || !canManageTeam(c, team) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}

	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.id::text, cl.first_name || ' ' || cl.last_name, st.name, v.planned_start, v.planned_end, v.status,
		       COALESCE(EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0, 0)
		FROM visits v JOIN clients cl ON cl.id=v.client_id JOIN service_types st ON st.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.planned_start >= $3 AND v.planned_start < $4 AND v.status <> 'cancelled'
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
