package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type assignmentRequest struct {
	ClientID      string  `json:"clientId"`
	EmployeeID    string  `json:"employeeId"`
	ServiceTypeID string  `json:"serviceTypeId"`
	Weekday       int     `json:"weekday"`
	StartTime     string  `json:"startTime"`
	EndTime       string  `json:"endTime"`
	ValidFrom     string  `json:"validFrom"`
	ValidTo       *string `json:"validTo"`
	Active        bool    `json:"active"`
	Notes         string  `json:"notes"`
}

// assignmentResponse is a saved series plus the soft warnings found on the way.
type assignmentResponse struct {
	Assignment
	Warnings []string `json:"warnings"`
}

const assignmentSelect = `
	SELECT a.id::text, a.client_id::text, c.first_name || ' ' || c.last_name,
	       a.employee_id::text, e.first_name || ' ' || e.last_name,
	       a.service_type_id::text, s.name, a.weekday,
	       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'),
	       to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''),
	       a.active, a.notes
	FROM assignments a
	JOIN clients c ON c.id=a.client_id
	JOIN employees e ON e.id=a.employee_id
	JOIN service_types s ON s.id=a.service_type_id`

func (s *Server) listAssignments(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	where := []string{"a.tenant_id=$1"}
	args := []any{c.TenantID}
	if c.Role == "teamlead" {
		args = append(args, c.Team)
		where = append(where, "e.team=$"+itoa(len(args)))
	}
	rows, err := s.q(r).Query(r.Context(), assignmentSelect+" WHERE "+strings.Join(where, " AND ")+" ORDER BY a.weekday, a.start_time", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load assignments")
		return
	}
	defer rows.Close()
	items := make([]Assignment, 0, 128)
	for rows.Next() {
		var a Assignment
		if err := rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.EmployeeID, &a.EmployeeName,
			&a.ServiceTypeID, &a.ServiceName, &a.Weekday, &a.StartTime, &a.EndTime,
			&a.ValidFrom, &a.ValidTo, &a.Active, &a.Notes); err != nil {
			fail(w, http.StatusInternalServerError, "could not read assignment")
			return
		}
		items = append(items, a)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) schedule(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	weekStart := parseWeekStart(r.URL.Query().Get("weekStart"))
	weekEnd := weekStart.AddDate(0, 0, 6)

	empWhere := []string{"tenant_id=$1", "active=true"}
	empArgs := []any{c.TenantID}
	if c.Role == "teamlead" {
		empArgs = append(empArgs, c.Team)
		empWhere = append(empWhere, "team=$"+itoa(len(empArgs)))
	}
	empRows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, first_name || ' ' || last_name, team, employment_type, weekly_hours
		FROM employees WHERE `+strings.Join(empWhere, " AND ")+` ORDER BY last_name`, empArgs...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	defer empRows.Close()
	employees := make([]ScheduleEmployee, 0, 32)
	palette := []string{"#0f766e", "#b45309", "#1d4ed8", "#be123c", "#6d28d9", "#047857", "#a16207", "#0e7490"}
	i := 0
	for empRows.Next() {
		var e ScheduleEmployee
		if err := empRows.Scan(&e.ID, &e.Name, &e.Team, &e.EmploymentType, &e.WeeklyHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read employee")
			return
		}
		e.Color = palette[i%len(palette)]
		i++
		employees = append(employees, e)
	}

	args := []any{c.TenantID, weekStart, weekEnd, weekStart.Format("2006-01-02")}
	where := "a.tenant_id=$1 AND a.active=true AND a.valid_from <= $3 AND (a.valid_to IS NULL OR a.valid_to >= $2)"
	if c.Role == "teamlead" {
		args = append(args, c.Team)
		where += " AND e.team=$5"
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT a.id::text, a.client_id::text, c.first_name || ' ' || c.last_name,
		       e.id::text, a.service_type_id::text, s.name, a.weekday,
		       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'), a.notes,
		       to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''),
		       COALESCE(v.id::text,''), CASE WHEN v.id IS NULL THEN '' ELSE `+publishStateSQL+` END,
		       v.original_employee_id::text, v.planned_start, v.planned_end
		FROM assignments a
		JOIN clients c ON c.id=a.client_id
		JOIN service_types s ON s.id=a.service_type_id
		LEFT JOIN visits v ON v.tenant_id=a.tenant_id AND v.assignment_id=a.id AND v.status <> 'cancelled'
		     AND v.planned_start >= $4::date - 1 AND v.planned_start < $4::date + 8
		     AND COALESCE(v.rescheduled_from, v.planned_start::date) = $4::date + a.weekday - 1
		JOIN employees e ON e.id=COALESCE(v.employee_id, a.employee_id)
		WHERE `+where+` ORDER BY a.weekday, a.start_time`, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load schedule")
		return
	}
	defer rows.Close()
	assignments := make([]ScheduleAssignment, 0, 128)
	for rows.Next() {
		var (
			a                        ScheduleAssignment
			plannedStart, plannedEnd *time.Time
		)
		if err := rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.EmployeeID, &a.ServiceTypeID,
			&a.ServiceName, &a.Weekday, &a.StartTime, &a.EndTime, &a.Notes, &a.ValidFrom, &a.ValidTo,
			&a.VisitID, &a.PublishState, &a.OriginalEmployeeID, &plannedStart, &plannedEnd); err != nil {
			fail(w, http.StatusInternalServerError, "could not read schedule")
			return
		}
		if plannedStart != nil && plannedEnd != nil {
			// A moved visit differs from its series; the visit is what happens.
			start := plannedStart.In(time.Local)
			a.Weekday = isoWeekday(start)
			a.StartTime = start.Format("15:04")
			a.EndTime = plannedEnd.In(time.Local).Format("15:04")
		}
		a.Status = "planned"
		assignments = append(assignments, a)
	}
	writeJSON(w, http.StatusOK, ScheduleResponse{
		WeekStart:   weekStart.Format("2006-01-02"),
		Employees:   employees,
		Assignments: assignments,
	})
}

const (
	employeeTeamSQL   = `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2`
	assignmentTeamSQL = `SELECT e.team FROM assignments a JOIN employees e ON e.id=a.employee_id WHERE a.tenant_id=$1 AND a.id=$2`
)

// allowTeam lets a team lead through only when the employee behind id (found by
// teamSQL) is in their team; it writes the refusal otherwise. Other roles pass
// without a query.
func (s *Server) allowTeam(w http.ResponseWriter, r *http.Request, teamSQL, id, what string) bool {
	c := claimsFrom(r.Context())
	if c.Role != "teamlead" {
		return true
	}
	var team string
	if !mustUUID(id) || s.q(r).QueryRow(r.Context(), teamSQL, c.TenantID, id).Scan(&team) != nil {
		fail(w, http.StatusNotFound, what+" not found")
		return false
	}
	if !canManageTeam(c, team) {
		fail(w, http.StatusForbidden, what+" belongs to another team")
		return false
	}
	return true
}

func (s *Server) createAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req assignmentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !s.allowTeam(w, r, employeeTeamSQL, req.EmployeeID, "employee") {
		return
	}
	conflicts, warnings, err := s.validateAssignment(r, req, "")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check conflicts")
		return
	}
	if len(conflicts) > 0 {
		writeConflict(w, conflicts, warnings)
		return
	}
	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday,
			start_time, end_time, valid_from, valid_to, active, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id::text`,
		c.TenantID, req.ClientID, req.EmployeeID, req.ServiceTypeID, req.Weekday,
		req.StartTime, req.EndTime, validFrom, validTo, req.Active, req.Notes).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create assignment")
		return
	}
	s.ensureVisits(r, c.TenantID, id)
	s.audit(r, "create", "assignment", id, nil, req)
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusCreated, assignmentResponse{item, warnings})
}

func (s *Server) updateAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req assignmentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") || !s.allowTeam(w, r, employeeTeamSQL, req.EmployeeID, "employee") {
		return
	}
	conflicts, warnings, err := s.validateAssignment(r, req, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check conflicts")
		return
	}
	if len(conflicts) > 0 {
		writeConflict(w, conflicts, warnings)
		return
	}
	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	var previousEmployee string
	_ = s.q(r).QueryRow(r.Context(), `SELECT employee_id::text FROM assignments WHERE tenant_id=$1 AND id=$2`, c.TenantID, id).Scan(&previousEmployee)
	carry := s.snapshotFutureVisits(r, c.TenantID, id)
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE assignments SET client_id=$1, employee_id=$2, service_type_id=$3, weekday=$4,
			start_time=$5, end_time=$6, valid_from=$7, valid_to=$8, active=$9, notes=$10
		WHERE tenant_id=$11 AND id=$12`,
		req.ClientID, req.EmployeeID, req.ServiceTypeID, req.Weekday, req.StartTime, req.EndTime,
		validFrom, validTo, req.Active, req.Notes, c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	_, _ = s.q(r).Exec(r.Context(), `DELETE FROM visits WHERE tenant_id=$1 AND assignment_id=$2 AND status='planned' AND planned_start > now()`, c.TenantID, id)
	s.ensureVisits(r, c.TenantID, id)
	s.restoreVisitState(r, c.TenantID, id, previousEmployee == req.EmployeeID, carry)
	s.audit(r, "update", "assignment", id, nil, req)
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, assignmentResponse{item, warnings})
}

func (s *Server) deleteAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") {
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `UPDATE assignments SET active=false WHERE tenant_id=$1 AND id=$2`, c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	_, _ = s.q(r).Exec(r.Context(), `DELETE FROM visits WHERE tenant_id=$1 AND assignment_id=$2 AND status='planned' AND planned_start > now()`, c.TenantID, id)
	s.audit(r, "delete", "assignment", id, nil, nil)
	w.WriteHeader(http.StatusNoContent)
}

// validateAssignment returns hard conflicts, which refuse the save, and soft
// warnings, which are reported next to the saved series.
func (s *Server) validateAssignment(r *http.Request, req assignmentRequest, excludeID string) (conflicts, warnings []string, err error) {
	c := claimsFrom(r.Context())
	if req.Weekday < 1 || req.Weekday > 7 {
		return []string{"Wochentag muss zwischen 1 und 7 liegen"}, nil, nil
	}
	if req.StartTime >= req.EndTime {
		return []string{"Das Ende muss nach dem Beginn liegen"}, nil, nil
	}
	conflicts, warnings = []string{}, []string{}
	var overlaps int
	err = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM assignments
		WHERE tenant_id=$1 AND employee_id=$2 AND weekday=$3 AND active=true AND id IS DISTINCT FROM $4::uuid
		  AND start_time < $6::time AND end_time > $5::time`,
		c.TenantID, req.EmployeeID, req.Weekday, nilIfEmpty(excludeID), req.StartTime, req.EndTime).Scan(&overlaps)
	if err != nil {
		return nil, nil, err
	}
	if overlaps > 0 {
		conflicts = append(conflicts, "Mitarbeiter hat bereits einen überschneidenden Einsatz")
	}

	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	absentDay, err := s.absenceInSeries(r, req, validFrom, validTo)
	if err != nil {
		return nil, nil, err
	}
	if !absentDay.IsZero() {
		conflicts = append(conflicts, "Mitarbeiter ist am "+absentDay.Format("02.01.2006")+" abwesend")
	}
	if !req.Active {
		return conflicts, warnings, nil
	}

	clientConflicts, err := s.clientConflicts(r, req.ClientID, validFrom, validTo)
	if err != nil {
		return nil, nil, err
	}
	conflicts = append(conflicts, clientConflicts...)

	// The series is judged in the first week it runs: today or later.
	week := truncateDay(time.Now())
	if validFrom.After(week) {
		week = validFrom
	}
	if validTo != nil && week.After(*validTo) {
		week = validFrom
	}
	week = mondayOf(week)
	start, _ := time.Parse("15:04", req.StartTime)
	end, _ := time.Parse("15:04", req.EndTime)
	w, err := s.weekHoursWarning(r, req.EmployeeID, week, end.Sub(start).Hours(), seriesWeekHoursSQL, nilIfEmpty(excludeID))
	if err != nil {
		return nil, nil, err
	}
	if w != "" {
		warnings = append(warnings, w)
	}
	return conflicts, warnings, nil
}

// absenceInSeries returns the first day of the series (looking 90 days ahead
// for open-ended ones) that falls into an approved or requested absence.
func (s *Server) absenceInSeries(r *http.Request, req assignmentRequest, validFrom time.Time, validTo *time.Time) (time.Time, error) {
	c := claimsFrom(r.Context())
	until := validFrom.AddDate(0, 0, 90)
	if validTo != nil {
		until = *validTo
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT start_date, end_date FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('approved','requested')
		  AND end_date >= $3::date AND start_date <= $4::date`,
		c.TenantID, req.EmployeeID, validFrom.Format("2006-01-02"), until.Format("2006-01-02"))
	if err != nil {
		return time.Time{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var start, end time.Time
		if err := rows.Scan(&start, &end); err != nil {
			return time.Time{}, err
		}
		for d := validFrom; !d.After(until); d = d.AddDate(0, 0, 1) {
			if int(d.Weekday()) == req.Weekday%7 && !d.Before(start) && !d.After(end) {
				return d, nil
			}
		}
	}
	return time.Time{}, rows.Err()
}

func (s *Server) ensureVisits(r *http.Request, tenantID, assignmentID string) {
	c := claimsFrom(r.Context())
	var (
		clientID, employeeID, serviceTypeID, startTime, endTime string
		weekday                                                 int
		validFrom                                               time.Time
		validTo                                                 *time.Time
		active                                                  bool
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT a.client_id::text, a.employee_id::text, a.service_type_id::text, a.weekday,
		       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'), a.valid_from, a.valid_to, a.active
		FROM assignments a
		WHERE a.tenant_id=$1 AND a.id=$2`, tenantID, assignmentID).
		Scan(&clientID, &employeeID, &serviceTypeID, &weekday, &startTime, &endTime, &validFrom, &validTo, &active)
	if err != nil || !active {
		return
	}
	from := truncateDay(time.Now()).AddDate(0, 0, -14)
	if validFrom.After(from) {
		from = validFrom
	}
	to := truncateDay(time.Now()).AddDate(0, 0, 28)
	if validTo != nil && validTo.Before(to) {
		to = *validTo
	}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if int(d.Weekday()) != weekday%7 {
			continue
		}
		start, err1 := localClock(d.Format("2006-01-02"), startTime)
		end, err2 := localClock(d.Format("2006-01-02"), endTime)
		if err1 != nil || err2 != nil {
			continue
		}
		var exists bool
		_ = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM visits WHERE tenant_id=$1 AND assignment_id=$2
			AND (planned_start=$3 OR rescheduled_from=$4::date))`, tenantID, assignmentID, start, d.Format("2006-01-02")).Scan(&exists)
		if exists {
			continue
		}
		_, _ = s.q(r).Exec(r.Context(), `
			INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id,
				planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'planned',service_price_at($5, $8::date))`,
			tenantID, assignmentID, clientID, employeeID, serviceTypeID, start, end, d.Format("2006-01-02"))
	}
	_ = c
}

func scanAssignment(row interface{ Scan(...any) error }) (Assignment, error) {
	var a Assignment
	err := row.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.EmployeeID, &a.EmployeeName,
		&a.ServiceTypeID, &a.ServiceName, &a.Weekday, &a.StartTime, &a.EndTime,
		&a.ValidFrom, &a.ValidTo, &a.Active, &a.Notes)
	return a, err
}

func (s *Server) utilization(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	month := parseMonth(r.URL.Query().Get("month"))
	monthEnd := month.AddDate(0, 1, 0)

	args := []any{c.TenantID, month, monthEnd}
	where := "e.tenant_id=$1 AND e.active=true"
	if c.Role == "teamlead" {
		args = append(args, c.Team)
		where += " AND e.team=$4"
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.team, e.employment_type, e.weekly_hours,
		       COALESCE(SUM(CASE WHEN v.status IN ('planned','in_progress','completed')
		                    THEN EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0 END),0) AS planned,
		       COALESCE(SUM(CASE WHEN v.status='completed' AND v.actual_end IS NOT NULL
		                    THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0 END),0) AS actual
		FROM employees e
		LEFT JOIN visits v ON v.employee_id=e.id AND v.tenant_id=e.tenant_id
		     AND v.planned_start >= $2 AND v.planned_start < $3
		WHERE `+where+`
		GROUP BY e.id, e.first_name, e.last_name, e.team, e.employment_type, e.weekly_hours
		ORDER BY e.last_name`, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	defer rows.Close()

	resp := UtilizationResponse{Month: month.Format("2006-01"), Items: make([]UtilizationItem, 0, 32)}
	for rows.Next() {
		var item UtilizationItem
		var weekly float64
		if err := rows.Scan(&item.EmployeeID, &item.Name, &item.Team, &item.EmploymentType,
			&weekly, &item.PlannedHours, &item.ActualHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read utilization")
			return
		}
		item.TargetHours = round1(weekly * 4.33)
		item.PlannedHours = round1(item.PlannedHours)
		item.ActualHours = round1(item.ActualHours)
		if item.TargetHours > 0 {
			item.PlanPercent = round1(item.PlannedHours / item.TargetHours * 100)
			item.Utilization = round1(item.ActualHours / item.TargetHours * 100)
		}
		item.Variance = round1(item.ActualHours - item.TargetHours)
		switch {
		case item.TargetHours == 0:
			item.Status = "informativ"
		case item.Utilization < 70:
			item.Status = "unterausgelastet"
		case item.Utilization > 100:
			item.Status = "ueberausgelastet"
		default:
			item.Status = "ok"
		}
		resp.TotalTarget += item.TargetHours
		resp.TotalPlanned += item.PlannedHours
		resp.TotalActual += item.ActualHours
		resp.Items = append(resp.Items, item)
	}
	resp.TotalTarget = round1(resp.TotalTarget)
	resp.TotalPlanned = round1(resp.TotalPlanned)
	resp.TotalActual = round1(resp.TotalActual)
	if resp.TotalTarget > 0 {
		resp.Average = round1(resp.TotalActual / resp.TotalTarget * 100)
	}
	writeJSON(w, http.StatusOK, resp)
}

func parseWeekStart(s string) time.Time {
	if s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return mondayOf(t)
		}
	}
	return mondayOf(time.Now())
}

func mondayOf(t time.Time) time.Time {
	t = truncateDay(t)
	return t.AddDate(0, 0, -(isoWeekday(t) - 1))
}

// isoWeekday numbers the weekdays 1 (Monday) to 7 (Sunday), like assignments do.
func isoWeekday(t time.Time) int {
	if wd := int(t.Weekday()); wd != 0 {
		return wd
	}
	return 7
}

// localClock combines a YYYY-MM-DD date and an HH:MM time in the server's zone.
func localClock(date, clock string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04", date+" "+clock, time.Local)
}

func parseMonth(s string) time.Time {
	if s != "" {
		if t, err := time.Parse("2006-01", s); err == nil {
			return t
		}
	}
	now := time.Now()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
}

func durationHours(start, end time.Time) float64 {
	return round1(end.Sub(start).Hours())
}

func fmtErr(format string, args ...any) string { return fmt.Sprintf(format, args...) }
