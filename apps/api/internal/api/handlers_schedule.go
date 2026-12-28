package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/zone"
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
	// IntervalWeeks is 1 for weekly or 2 for every second week; 0 means not
	// given. AnchorWeek is the Monday a 14-day series counts from.
	IntervalWeeks int    `json:"intervalWeeks"`
	AnchorWeek    string `json:"anchorWeek"`
	// Pattern is "weekly" (also when left out), "daily" or "monthly". A weekly
	// series runs on Weekdays (or on Weekday when none are given) every
	// IntervalWeeks-th week; a daily one needs DailyKind (and IntervalDays for
	// "every_n"); a monthly one runs on Weekday, MonthOrdinal being 1 to 4 or
	// -1 for the last. SkipHolidays drops the holidays of North Rhine-Westphalia.
	Pattern      string `json:"pattern"`
	Weekdays     []int  `json:"weekdays"`
	DailyKind    string `json:"dailyKind"`
	IntervalDays int    `json:"intervalDays"`
	MonthOrdinal int    `json:"monthOrdinal"`
	SkipHolidays bool   `json:"skipHolidays"`
	// SecondEmployeeID, on create, makes the series a double staffing with a
	// second carer; pairID is the pair a new series joins.
	SecondEmployeeID string `json:"secondEmployeeId"`
	pairID           string
	// splits is set when the series continues another one from ValidFrom on.
	splits bool
	// CareSlotID is the care demand slot of the client the series belongs to
	// ("Bedarfseinsatz"); "" on update takes the series out of its slot, and a
	// request that leaves it out keeps the stored one.
	CareSlotID *string `json:"careSlotId"`
}

// assignmentResponse is a saved series plus the soft warnings found on the way.
type assignmentResponse struct {
	Assignment
	Warnings []string `json:"warnings"`
}

var assignmentSelect = `
	SELECT a.id::text, a.client_id::text, c.first_name || ' ' || c.last_name,
	       a.employee_id::text, e.first_name || ' ' || e.last_name,
	       a.service_type_id::text, s.name, a.weekday,
	       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'),
	       to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''),
	       a.active, a.notes, a.interval_weeks, COALESCE(to_char(a.anchor_week,'YYYY-MM-DD'),''),
	       ` + patternColumnsSQL + `,
	       ` + partnerColumnsSQL + `, a.care_slot_id::text
	FROM assignments a
	JOIN clients c ON c.id=a.client_id
	JOIN employees e ON e.id=a.employee_id
	JOIN service_types s ON s.id=a.service_type_id` +
	// The partner is the other carer of a double staffing that still runs.
	`
	` + partnerLateralSQL("GREATEST(a.valid_from, current_date)", "COALESCE(a.valid_to, 'infinity'::date)")

func (s *Server) listAssignments(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	where := []string{"a.tenant_id=$1"}
	args := []any{c.TenantID}
	filters := newListFilters(r)
	filters.only("clientId", "employeeId")
	clientID, employeeID := filters.uuid("clientId"), filters.uuid("employeeId")
	if filters.refused(w) {
		return
	}
	if clientID != "" {
		args = append(args, clientID)
		where = append(where, "a.client_id=$"+itoa(len(args)))
	}
	if employeeID != "" {
		args = append(args, employeeID)
		where = append(where, "a.employee_id=$"+itoa(len(args)))
	}
	if scopeOf(c, "dienstplan.lesen") == ScopeTeam {
		where = append(where, teamScopeCond("e.team", "e.id", len(args)+1))
		args = append(args, teamScopeParams(c, "dienstplan.lesen")...)
	}
	rows, err := s.q(r).Query(r.Context(), assignmentSelect+" WHERE "+strings.Join(where, " AND ")+" ORDER BY a.weekday, a.start_time", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load assignments")
		return
	}
	defer rows.Close()
	items := make([]Assignment, 0, 128)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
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

	// A deactivated employee stays in the weeks they worked, so their visits
	// keep a row; no later week offers them.
	empWhere := []string{"tenant_id=$1", "(exit_date IS NULL OR exit_date >= $2)", `(active=true OR EXISTS (
		SELECT 1 FROM visits v WHERE v.tenant_id=employees.tenant_id AND v.employee_id=employees.id
		  AND v.status IN ('in_progress','completed') AND v.planned_start >= $2 AND v.planned_start < $3))`}
	empArgs := []any{c.TenantID, weekStart, weekStart.AddDate(0, 0, 7)}
	if scopeOf(c, "dienstplan.lesen") == ScopeTeam {
		empWhere = append(empWhere, teamScopeCond("team", "id", len(empArgs)+1))
		empArgs = append(empArgs, teamScopeParams(c, "dienstplan.lesen")...)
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
	// Each series is looked at on each of the seven days. A visit kept after its
	// series ended or was removed, e.g. at an employee's exit, still shows; a
	// series without a visit on a day shows when its pattern runs on that day.
	where := "a.tenant_id=$1 AND (a.active OR v.id IS NOT NULL) AND (v.id IS NOT NULL OR (a.valid_from <= " + scheduleDaySQL +
		" AND (a.valid_to IS NULL OR a.valid_to >= " + scheduleDaySQL + ")))"
	if scopeOf(c, "dienstplan.lesen") == ScopeTeam {
		where += " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "dienstplan.lesen")...)
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT a.id::text, a.client_id::text, c.first_name || ' ' || c.last_name,
		       e.id::text, a.service_type_id::text, s.name, a.weekday,
		       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'), a.notes,
		       to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''),
		       COALESCE(v.id::text,''), CASE WHEN v.id IS NULL THEN '' ELSE `+publishStateSQL+` END,
		       v.original_employee_id::text, v.planned_start, v.planned_end,
		       COALESCE(v.status='planned' AND `+afterExitSQL("v.planned_start", "e.exit_date")+`, false),
		       c.phone,
		       EXISTS (SELECT 1 FROM users u WHERE u.tenant_id=c.tenant_id AND u.client_id=c.id AND u.active),
		       v.client_informed_at IS NOT NULL, COALESCE(v.team_hint, ''), COALESCE(v.replan_reason, ''), a.interval_weeks,
		       COALESCE(to_char(a.anchor_week,'YYYY-MM-DD'),''),
		       `+patternColumnsSQL+`, `+scheduleDaySQL+`,
		       `+partnerColumnsSQL+`
		FROM assignments a
		CROSS JOIN generate_series(0, 6) AS days(n)
		JOIN clients c ON c.id=a.client_id
		JOIN service_types s ON s.id=a.service_type_id`+partnerLateralSQL("$2::date", "$3::date")+`
		LEFT JOIN visits v ON v.tenant_id=a.tenant_id AND v.assignment_id=a.id AND v.status <> 'cancelled'
		     AND v.planned_start >= $4::date - 1 AND v.planned_start < $4::date + 8
		     AND `+seriesDaySQL+` = `+scheduleDaySQL+`
		JOIN employees e ON e.id=COALESCE(v.employee_id, a.employee_id)
		WHERE `+where+` ORDER BY `+scheduleDaySQL+`, a.start_time`, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load schedule")
		return
	}
	defer rows.Close()
	assignments := make([]ScheduleAssignment, 0, 128)
	// The holidays the series shows on without a visit: a visit cancelled
	// there (the office called the holiday off) takes the entry away again.
	var virtualHolidays []int
	var virtualHolidayDays []string
	for rows.Next() {
		var (
			a                        ScheduleAssignment
			plannedStart, plannedEnd *time.Time
			day                      time.Time
		)
		targets := append([]any{&a.ID, &a.ClientID, &a.ClientName, &a.EmployeeID, &a.ServiceTypeID,
			&a.ServiceName, &a.Weekday, &a.StartTime, &a.EndTime, &a.Notes, &a.ValidFrom, &a.ValidTo,
			&a.VisitID, &a.PublishState, &a.OriginalEmployeeID, &plannedStart, &plannedEnd, &a.NeedsSubstitute,
			&a.ClientPhone, &a.ClientHasApp, &a.ClientInformed, &a.TeamHint, &a.ReplanReason, &a.IntervalWeeks, &a.AnchorWeek}, a.PatternFields.targets()...)
		if err := rows.Scan(append(targets, &day, &a.StaffingPairID, &a.PartnerEmployeeID, &a.PartnerEmployeeName, &a.PartnerMissing)...); err != nil {
			fail(w, http.StatusInternalServerError, "could not read schedule")
			return
		}
		if a.VisitID == "" {
			// No visit on this day: the series shows when its pattern runs today.
			day = truncateDay(time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local))
			stored := Assignment{Weekday: a.Weekday, ValidFrom: a.ValidFrom, IntervalWeeks: a.IntervalWeeks, AnchorWeek: a.AnchorWeek, PatternFields: a.PatternFields}
			pattern := patternOf(stored)
			if !seriesRunsOn(pattern, day) {
				continue
			}
			a.Weekday = isoWeekday(day)
			if seriesHolidayConflict(pattern, day) {
				a.ReplanReason = replanHoliday
				virtualHolidays = append(virtualHolidays, len(assignments))
				virtualHolidayDays = append(virtualHolidayDays, day.Format(dayLayout))
			}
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
	rows.Close()
	assignments, err = s.dropCalledOffHolidays(r, assignments, virtualHolidays, virtualHolidayDays)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load schedule")
		return
	}
	unplanned := 0
	for _, a := range assignments {
		if a.ReplanReason != "" {
			unplanned++
		}
	}
	publication, err := s.env(r).planPublication(weekStart, s.now(r))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load schedule")
		return
	}
	writeJSON(w, http.StatusOK, ScheduleResponse{
		WeekStart:   weekStart.Format("2006-01-02"),
		Employees:   employees,
		Assignments: assignments,
		Publication: publication,

		UnplannedCount: unplanned,
	})
}

// dropCalledOffHolidays removes the virtual unplanned entries (assignments[i]
// for each i in indexes, on the matching day) of series that already have a
// cancelled visit on that day.
func (s *Server) dropCalledOffHolidays(r *http.Request, assignments []ScheduleAssignment, indexes []int, days []string) ([]ScheduleAssignment, error) {
	if len(indexes) == 0 {
		return assignments, nil
	}
	ids := make([]string, 0, len(indexes))
	for _, i := range indexes {
		ids = append(ids, assignments[i].ID)
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT v.assignment_id::text, to_char(`+seriesDaySQL+`, 'YYYY-MM-DD')
		FROM visits v WHERE v.tenant_id=$1 AND v.status='cancelled' AND v.assignment_id = ANY($2::uuid[])`,
		claimsFrom(r.Context()).TenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	calledOff := map[string]bool{}
	for rows.Next() {
		var id, day string
		if err := rows.Scan(&id, &day); err != nil {
			return nil, err
		}
		calledOff[id+" "+day] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	drop := map[int]bool{}
	for n, i := range indexes {
		if calledOff[assignments[i].ID+" "+days[n]] {
			drop[i] = true
		}
	}
	kept := assignments[:0]
	for i, a := range assignments {
		if !drop[i] {
			kept = append(kept, a)
		}
	}
	return kept, nil
}

const (
	employeeTeamSQL   = `SELECT team, id::text FROM employees WHERE tenant_id=$1 AND id=$2`
	assignmentTeamSQL = `SELECT e.team, e.id::text FROM assignments a JOIN employees e ON e.id=a.employee_id WHERE a.tenant_id=$1 AND a.id=$2`
)

// allowTeam lets a team lead through only when the employee behind id (found by
// teamSQL) is in their team; it writes the refusal otherwise. Other roles pass
// without a query.
func (s *Server) allowTeam(w http.ResponseWriter, r *http.Request, teamSQL, id, what string) bool {
	c := claimsFrom(r.Context())
	if scopeOf(c, "dienstplan.bearbeiten") != ScopeTeam {
		return true
	}
	var team, employeeID string
	if !mustUUID(id) || s.q(r).QueryRow(r.Context(), teamSQL, c.TenantID, id).Scan(&team, &employeeID) != nil {
		fail(w, http.StatusNotFound, what+" not found")
		return false
	}
	if !canManageTeam(c, "dienstplan.bearbeiten", team, employeeID) {
		fail(w, http.StatusForbidden, what+" belongs to another team")
		return false
	}
	return true
}

// assignmentInTenant answers 404 unless the series (when id is set) and the
// client, employee and service type it references belong to the caller's
// tenant. Foreign keys are checked without row-level security, so the database
// alone would accept another tenant's IDs.
func (s *Server) assignmentInTenant(w http.ResponseWriter, r *http.Request, req assignmentRequest, id string) bool {
	ok := mustUUID(req.ClientID) && mustUUID(req.EmployeeID) && mustUUID(req.ServiceTypeID) && (id == "" || mustUUID(id))
	if ok {
		err := s.q(r).QueryRow(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$2::uuid AND archived_at IS NULL)
			   AND EXISTS(SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$3::uuid AND archived_at IS NULL)
			   AND EXISTS(SELECT 1 FROM service_types WHERE tenant_id=$1 AND id=$4::uuid)
			   AND ($5 = '' OR EXISTS(SELECT 1 FROM assignments WHERE tenant_id=$1 AND id::text=$5))`,
			claimsFrom(r.Context()).TenantID, req.ClientID, req.EmployeeID, req.ServiceTypeID, id).Scan(&ok)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check assignment")
			return false
		}
	}
	if !ok {
		fail(w, http.StatusNotFound, "assignment, client, employee or service type not found")
	}
	return ok
}

func (s *Server) createAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req assignmentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.SecondEmployeeID != "" {
		s.createDoubleAssignment(w, r, req)
		return
	}
	if !s.allowTeam(w, r, employeeTeamSQL, req.EmployeeID, "employee") || !s.assignmentInTenant(w, r, req, "") || !s.careSlotOfClient(w, r, req) {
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
	id, err := s.insertAssignment(r, req)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create assignment")
		return
	}
	s.ensureVisits(r, c.TenantID, id)
	s.audit(r, "create", "assignment", id, nil, req)
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusCreated, assignmentResponse{item, warnings})
}

func (s *Server) insertAssignment(r *http.Request, req assignmentRequest) (string, error) {
	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	pattern, _ := req.pattern()
	var id string
	err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id,
			start_time, end_time, valid_from, valid_to, active, notes, staffing_pair_id,
			`+patternWriteColumns+`, care_slot_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11::uuid,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21::text::uuid) RETURNING id::text`,
		append(append([]any{claimsFrom(r.Context()).TenantID, req.ClientID, req.EmployeeID, req.ServiceTypeID,
			req.StartTime, req.EndTime, validFrom, validTo, req.Active, req.Notes, nilIfEmpty(req.pairID)},
			pattern.sqlArgs()...), nilIfEmpty(derefString(req.CareSlotID)))...).Scan(&id)
	return id, err
}

func (s *Server) updateAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req assignmentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.SecondEmployeeID != "" {
		fail(w, http.StatusBadRequest, "use second-employee to add a second carer")
		return
	}
	board, ok := boardParam(w, r)
	if !ok {
		return
	}
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") || !s.allowTeam(w, r, employeeTeamSQL, req.EmployeeID, "employee") ||
		!s.assignmentInTenant(w, r, req, id) || !s.careSlotOfClient(w, r, req) {
		return
	}
	carers := []string{req.EmployeeID}
	if stored, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id)); err == nil {
		req.keepRhythm(stored)
		carers = append(carers, stored.EmployeeID)
	}
	// The shared fields of a double staffing change for both carers; the carer
	// of this seat changes only here, and must not become the partner.
	partner, err := s.partnerOf(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the staffing pair")
		return
	}
	if partner != nil && req.EmployeeID == partner.EmployeeID {
		writeGerman(w, http.StatusBadRequest, map[string]any{"error": sameCarersMessage})
		return
	}
	var warnings []string
	if partner == nil {
		conflicts, soft, err := s.validateAssignment(r, req, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check conflicts")
			return
		}
		if len(conflicts) > 0 {
			writeConflict(w, conflicts, soft)
			return
		}
		warnings = soft
	} else {
		seats := []seat{{req.EmployeeID, id}}
		if !partner.sharedMatches(req) {
			if !s.allowTeam(w, r, assignmentTeamSQL, partner.ID, "assignment") {
				return
			}
			seats = append(seats, seat{partner.EmployeeID, partner.ID})
		}
		conflicts, byEmployee, soft, err := s.carerConflicts(r, req, seats)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check conflicts")
			return
		}
		if len(conflicts) > 0 {
			writeCarerConflict(w, conflicts, byEmployee, soft)
			return
		}
		warnings = soft[req.EmployeeID]
		if len(seats) == 2 {
			warnings = append(slices.Clone(warnings), soft[partner.EmployeeID]...)
		}
	}
	if !s.applyAssignment(r, c.TenantID, id, req) {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	s.audit(r, "update", "assignment", id, nil, req)
	if partner != nil && !partner.sharedMatches(req) {
		seatReq := req.forCarer(partner.EmployeeID)
		if !s.applyAssignment(r, c.TenantID, partner.ID, seatReq) {
			fail(w, http.StatusNotFound, "assignment not found")
			return
		}
		s.audit(r, "update", "assignment", partner.ID, nil, seatReq)
		carers = append(carers, partner.EmployeeID)
	}
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	s.answerAssignment(w, r, http.StatusOK, assignmentResponse{item, warnings}, board, carers)
}

// applyAssignment writes req into the series and plans its visits again, the
// way a series edit does; it reports false when the series does not exist.
func (s *Server) applyAssignment(r *http.Request, tenantID, id string, req assignmentRequest) bool {
	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	var previousEnd *time.Time
	_ = s.q(r).QueryRow(r.Context(), `SELECT valid_to FROM assignments WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&previousEnd)
	carry := s.snapshotFutureVisits(r, tenantID, id, previousEnd)
	pattern, _ := req.pattern()
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE assignments SET client_id=$1, employee_id=$2, service_type_id=$3,
			start_time=$4, end_time=$5, valid_from=$6, valid_to=$7, active=$8, notes=$9,
			weekday=$12, pattern=$13, weekdays=$14, daily_kind=$15, interval_days=$16, month_ordinal=$17,
			skip_holidays=$18, interval_weeks=$19, anchor_week=$20,
			care_slot_id = CASE WHEN $21::text IS NULL THEN care_slot_id WHEN $21::text = '' THEN NULL ELSE $21::text::uuid END
		WHERE tenant_id=$10 AND id=$11`,
		append(append([]any{req.ClientID, req.EmployeeID, req.ServiceTypeID, req.StartTime, req.EndTime,
			validFrom, validTo, req.Active, req.Notes, tenantID, id}, pattern.sqlArgs()...), req.CareSlotID)...)
	if err != nil || tag.RowsAffected() == 0 {
		return false
	}
	_, _ = s.q(r).Exec(r.Context(), `DELETE FROM visits WHERE `+regenerableVisitsSQL, tenantID, id, previousEnd)
	s.ensureVisits(r, tenantID, id)
	s.restoreVisitState(r, tenantID, id, carry)
	return true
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
	_, _ = s.q(r).Exec(r.Context(), `DELETE FROM visits WHERE `+regenerableVisitsSQL, c.TenantID, id, nil)
	s.audit(r, "delete", "assignment", id, nil, nil)
	w.WriteHeader(http.StatusNoContent)
}

// splitRequest continues a series from From; fields left out keep the values
// of the old series.
type splitRequest struct {
	From          string  `json:"from"`
	EmployeeID    *string `json:"employeeId"`
	ServiceTypeID *string `json:"serviceTypeId"`
	Weekday       *int    `json:"weekday"`
	StartTime     *string `json:"startTime"`
	EndTime       *string `json:"endTime"`
	Notes         *string `json:"notes"`
	IntervalWeeks *int    `json:"intervalWeeks"`
	AnchorWeek    *string `json:"anchorWeek"`
	Pattern       *string `json:"pattern"`
	Weekdays      *[]int  `json:"weekdays"`
	DailyKind     *string `json:"dailyKind"`
	IntervalDays  *int    `json:"intervalDays"`
	MonthOrdinal  *int    `json:"monthOrdinal"`
	SkipHolidays  *bool   `json:"skipHolidays"`
}

// splitAssignment ends a series the day before From and continues it as a new
// series. The new series takes over the old one's visits from From on: the
// untouched ones are planned again, the ones changed one by one move as they are.
func (s *Server) splitAssignment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req splitRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	board, ok := boardParam(w, r)
	if !ok {
		return
	}
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	// The team is checked after the lock so a concurrent edit cannot move the
	// series to another team in between.
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM assignments WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock assignment")
		return
	}
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") {
		return
	}
	old, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	if _, err := parseDate(req.From); err != nil || !old.Active || req.From <= old.ValidFrom || req.From < today() ||
		(old.ValidTo != "" && req.From > old.ValidTo) {
		fail(w, http.StatusBadRequest, "date must lie within the active series and not in the past")
		return
	}

	next := assignmentRequest{
		ClientID: old.ClientID, EmployeeID: old.EmployeeID, ServiceTypeID: old.ServiceTypeID, Weekday: old.Weekday,
		StartTime: old.StartTime, EndTime: old.EndTime, ValidFrom: req.From, Active: true, Notes: old.Notes,
		IntervalWeeks: old.IntervalWeeks, AnchorWeek: old.AnchorWeek,
		Pattern: old.Pattern, Weekdays: old.Weekdays, DailyKind: old.DailyKind, IntervalDays: old.IntervalDays,
		MonthOrdinal: old.MonthOrdinal, SkipHolidays: old.SkipHolidays, CareSlotID: old.CareSlotID,
		splits: true,
	}
	if old.ValidTo != "" {
		next.ValidTo = &old.ValidTo
	}
	override(&next.EmployeeID, req.EmployeeID)
	override(&next.ServiceTypeID, req.ServiceTypeID)
	override(&next.Weekday, req.Weekday)
	override(&next.StartTime, req.StartTime)
	override(&next.EndTime, req.EndTime)
	override(&next.Notes, req.Notes)
	override(&next.IntervalWeeks, req.IntervalWeeks)
	override(&next.Pattern, req.Pattern)
	override(&next.DailyKind, req.DailyKind)
	override(&next.IntervalDays, req.IntervalDays)
	override(&next.MonthOrdinal, req.MonthOrdinal)
	override(&next.SkipHolidays, req.SkipHolidays)
	if req.Weekdays != nil {
		next.Weekdays = *req.Weekdays
	}
	if req.Weekday != nil && req.Weekdays == nil && old.Pattern == patternWeekly && len(old.Weekdays) == 1 {
		// A client that knows only weekday moves a one-day series.
		next.Weekdays = []int{*req.Weekday}
	}
	if req.IntervalWeeks != nil && *req.IntervalWeeks != old.IntervalWeeks && req.AnchorWeek == nil {
		// A new rhythm brings its own start week; the old one belongs to the old rhythm.
		next.AnchorWeek = ""
	}
	override(&next.AnchorWeek, req.AnchorWeek)
	if !s.allowTeam(w, r, employeeTeamSQL, next.EmployeeID, "employee") || !s.assignmentInTenant(w, r, next, "") {
		return
	}
	// A double staffing continues for both carers from the same day, as a new pair.
	partner, err := s.partnerOf(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the staffing pair")
		return
	}
	var warnings []string
	if partner == nil {
		conflicts, soft, err := s.validateAssignment(r, next, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check conflicts")
			return
		}
		if len(conflicts) > 0 {
			writeConflict(w, conflicts, soft)
			return
		}
		warnings = soft
	} else {
		if next.EmployeeID == partner.EmployeeID {
			writeGerman(w, http.StatusBadRequest, map[string]any{"error": sameCarersMessage})
			return
		}
		if !partner.Active || req.From <= partner.ValidFrom || (partner.ValidTo != "" && req.From > partner.ValidTo) {
			fail(w, http.StatusBadRequest, "date must lie within both active series and not in the past")
			return
		}
		if !s.allowTeam(w, r, assignmentTeamSQL, partner.ID, "assignment") {
			return
		}
		conflicts, byEmployee, soft, err := s.carerConflicts(r, next, []seat{{next.EmployeeID, id}, {partner.EmployeeID, partner.ID}})
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check conflicts")
			return
		}
		if len(conflicts) > 0 {
			writeCarerConflict(w, conflicts, byEmployee, soft)
			return
		}
		warnings = append(slices.Clone(soft[next.EmployeeID]), soft[partner.EmployeeID]...)
		pairID, err := s.newPairID(r)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not split assignment")
			return
		}
		next.pairID = pairID
	}

	nextID, err := s.continueSeries(r, id, old.ValidTo, old.StaffingPairID, next, req.From)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not split assignment")
		return
	}
	s.audit(r, "split", "assignment", id, nil, map[string]any{"from": req.From, "next": nextID})
	if partner != nil {
		partnerNext := next.forCarer(partner.EmployeeID)
		partnerNext.pairID = next.pairID
		partnerNextID, err := s.continueSeries(r, partner.ID, partner.ValidTo, partner.StaffingPairID, partnerNext, req.From)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not split assignment")
			return
		}
		s.audit(r, "split", "assignment", partner.ID, nil, map[string]any{"from": req.From, "next": partnerNextID})
	}
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, nextID))
	carers := []string{old.EmployeeID, next.EmployeeID}
	if partner != nil {
		carers = append(carers, partner.EmployeeID)
	}
	s.answerAssignment(w, r, http.StatusCreated, assignmentResponse{item, warnings}, board, carers)
}

// continueSeries ends series oldID the day before from and continues it as
// the new series next. The new series takes over the old one's visits from
// from on: the untouched ones are planned again, the ones changed one by one
// move as they are. oldValidTo is the end of the old series, oldPairID its
// staffing pair: the visits that moved keep their place in the pair by taking
// the key of the new pair.
func (s *Server) continueSeries(r *http.Request, oldID, oldValidTo string, oldPairID *string, next assignmentRequest, from string) (string, error) {
	tenantID := claimsFrom(r.Context()).TenantID
	var previousEnd *time.Time
	if oldValidTo != "" {
		end, _ := parseDate(oldValidTo)
		previousEnd = &end
	}
	// Visits before the split stay with the old series and are not regenerated.
	carry := slices.DeleteFunc(s.snapshotFutureVisits(r, tenantID, oldID, previousEnd),
		func(v visitCarry) bool { return v.Day < from })
	nextID, err := s.insertAssignment(r, next)
	if err != nil {
		return "", err
	}
	steps := []struct {
		sql  string
		args []any
	}{
		{`UPDATE assignments SET valid_to=$3::date - 1 WHERE tenant_id=$1 AND id=$2`, []any{tenantID, oldID, from}},
		{`DELETE FROM visits WHERE ` + regenerableVisitsSQL + ` AND planned_start::date >= $4::date`, []any{tenantID, oldID, previousEnd, from}},
		{`UPDATE visits v SET assignment_id=$3 WHERE v.tenant_id=$1 AND v.assignment_id=$2 AND ` + seriesDaySQL + ` >= $4::date`,
			[]any{tenantID, oldID, nextID, from}},
	}
	if oldPairID != nil && next.pairID != "" {
		steps = append(steps, struct {
			sql  string
			args []any
		}{`UPDATE visits v SET staffing_pair_key=md5($4::text || ':' || to_char(` + seriesDaySQL + `, 'YYYY-MM-DD'))::uuid
			WHERE v.tenant_id=$1 AND v.assignment_id=$2
			  AND v.staffing_pair_key=md5($3::text || ':' || to_char(` + seriesDaySQL + `, 'YYYY-MM-DD'))::uuid`,
			[]any{tenantID, nextID, *oldPairID, next.pairID}})
	}
	for _, step := range steps {
		if _, err := s.q(r).Exec(r.Context(), step.sql, step.args...); err != nil {
			return "", err
		}
	}
	s.ensureVisits(r, tenantID, nextID)
	s.restoreVisitState(r, tenantID, nextID, carry)
	return nextID, nil
}

// override replaces *dst with *src when src is set.
func override[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

// validateAssignment returns hard conflicts, which refuse the save, and soft
// warnings, which are reported next to the saved series.
func (s *Server) validateAssignment(r *http.Request, req assignmentRequest, excludeID string) (conflicts, warnings []string, err error) {
	pattern, problem := req.pattern()
	if problem != "" {
		return []string{problem}, nil, nil
	}
	if req.StartTime >= req.EndTime {
		return []string{"Das Ende muss nach dem Beginn liegen"}, nil, nil
	}
	req.Weekday = pattern.weekdayColumn()
	conflicts, warnings = []string{}, []string{}
	shared, overlaps, err := s.overlappingSeries(r, req, pattern, excludeID)
	if err != nil {
		return nil, nil, err
	}
	if overlaps {
		conflicts = append(conflicts, "Mitarbeiter:in hat bereits einen überschneidenden Einsatz am "+germanWeekdayDate(shared))
	}

	validFrom := parseDateOrToday(req.ValidFrom)
	validTo, _ := parseOptionalDate(req.ValidTo)
	absentDay, err := s.absenceInSeries(r, req, pattern, validFrom, validTo)
	if err != nil {
		return nil, nil, err
	}
	if !absentDay.IsZero() {
		conflicts = append(conflicts, "Mitarbeiter:in ist am "+absentDay.Format("02.01.2006")+" abwesend")
	}
	if !req.Active {
		return conflicts, warnings, nil
	}

	clientConflicts, err := s.clientConflicts(r, req.ClientID, validFrom, validTo)
	if err != nil {
		return nil, nil, err
	}
	conflicts = append(conflicts, clientConflicts...)
	exit, err := s.env(r).employeeExit(req.EmployeeID)
	if err != nil {
		return nil, nil, err
	}
	if conflict := seriesExitConflict(exit, validFrom, validTo); conflict != "" {
		conflicts = append(conflicts, conflict)
	}

	if w, err := s.env(r).contractEndWarning(req.EmployeeID, validTo); err != nil {
		return nil, nil, err
	} else if w != "" {
		warnings = append(warnings, w)
	}

	// The series is judged in the first week it runs: today or later.
	week, daysInWeek := firstWeekRunning(pattern, truncateDay(time.Now()))
	start, _ := time.Parse("15:04", req.StartTime)
	end, _ := time.Parse("15:04", req.EndTime)
	w, err := s.env(r).seriesWeekHoursWarning(req.EmployeeID, week, end.Sub(start).Hours()*float64(daysInWeek), excludeID)
	if err != nil {
		return nil, nil, err
	}
	if w != "" {
		warnings = append(warnings, w)
	}
	if w, err = s.env(r).minijobSeriesWarning(req.EmployeeID, pattern, end.Sub(start).Hours(), excludeID, req.splits); err != nil {
		return nil, nil, err
	}
	if w != "" {
		warnings = append(warnings, w)
	}
	return conflicts, warnings, nil
}

// absenceInSeries returns the first day of the series (looking 90 days ahead
// for open-ended ones) that falls into an approved or requested absence.
func (s *Server) absenceInSeries(r *http.Request, req assignmentRequest, pattern seriesPattern, validFrom time.Time, validTo *time.Time) (time.Time, error) {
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
			if !d.Before(start) && !d.After(end) && seriesBindsOn(pattern, d) {
				return d, nil
			}
		}
	}
	return time.Time{}, rows.Err()
}

// regenerableVisitsSQL selects the visits of series $2 that a series edit
// replaces: future planned visits nobody changed one by one, within the
// series' previous end $3. Visits kept after that end, e.g. at an employee's
// exit, stay.
const regenerableVisitsSQL = `tenant_id=$1 AND assignment_id=$2 AND status='planned' AND planned_start > now()
	AND rescheduled_from IS NULL AND original_employee_id IS NULL AND actual_start IS NULL AND invoice_id IS NULL
	AND ($3::date IS NULL OR planned_start::date <= $3::date)`

// scheduleDaySQL is the day of the week view a row looks at: the weekStart
// ($4) plus the day number of the generate_series in the week view query.
const scheduleDaySQL = "($4::date + days.n)"

// seriesDaySQL is the day of the series a visit v stands for: the day it was
// moved away from, or else the day it is planned on.
const seriesDaySQL = "COALESCE(v.rescheduled_from, v.planned_start::date)"

// afterExitSQL holds when plannedStart falls on a day after exitDate, both
// SQL expressions, in the service's time zone.
func afterExitSQL(plannedStart, exitDate string) string {
	return plannedStart + " >= (" + exitDate + " + 1)::timestamp AT TIME ZONE '" + zone.Name() + "'"
}

func (s *Server) ensureVisits(r *http.Request, tenantID, assignmentID string) {
	c := claimsFrom(r.Context())
	a, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", tenantID, assignmentID))
	if err != nil || !a.Active {
		return
	}
	clientID, employeeID, serviceTypeID, startTime, endTime := a.ClientID, a.EmployeeID, a.ServiceTypeID, a.StartTime, a.EndTime
	pairID := ""
	if a.StaffingPairID != nil {
		pairID = *a.StaffingPairID
	}
	pattern := patternOf(a)
	// validFrom and validTo are local midnights, like the days of the loop below.
	validFrom := pattern.ValidFrom
	var validTo *time.Time
	if a.ValidTo != "" {
		end, _ := time.ParseInLocation(dayLayout, a.ValidTo, time.Local)
		validTo = &end
	}
	// The window of days is counted from the time the request is judged at: the
	// wall clock, or under TEST_CLOCK the time in X-Test-Now.
	today := truncateDay(s.now(r))
	from := today.AddDate(0, 0, -14)
	if validFrom.After(from) {
		from = validFrom
	}
	to := today.AddDate(0, 0, 28)
	if validTo != nil && validTo.Before(to) {
		to = *validTo
	}
	env := s.env(r)
	// A capture of an absence holds the client's row until it commits. Waiting
	// for it makes the read of the absences below see it; without the lock a
	// visit of the series could be born planned inside an absence just recorded.
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$2 FOR SHARE`, tenantID, clientID); err != nil {
		return
	}
	absences, err := env.absenceSpans(clientID, from, to)
	if err != nil {
		return
	}
	lockedMonths := map[string]bool{}
	// A series of one weekday lets a visit kept through an edit cover its week,
	// even when the series moved to another weekday; a pattern of several days
	// has to be exact.
	coversWeek := pattern.Kind == patternWeekly && len(pattern.Weekdays) == 1
	for _, d := range seriesDays(pattern, from, to) {
		start, err1 := localClock(d.Format("2006-01-02"), startTime)
		end, err2 := localClock(d.Format("2006-01-02"), endTime)
		if err1 != nil || err2 != nil {
			continue
		}
		// The lookback reaches into the month before; once it is released,
		// the series adds no visit to it.
		month := monthStart(start).Format(dayLayout)
		locked, known := lockedMonths[month]
		if !known {
			var err error
			if locked, err = env.monthIsLocked(clientID, start); err != nil {
				continue
			}
			lockedMonths[month] = locked
		}
		if locked {
			continue
		}
		// A visit kept through a series edit still covers its week, even when
		// the series moved to another weekday.
		var exists bool
		_ = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM visits v WHERE v.tenant_id=$1 AND v.assignment_id=$2
			AND (v.planned_start=$3 OR `+seriesDaySQL+`=$4::date
			     OR ($6 AND v.planned_start > now() AND `+seriesDaySQL+` BETWEEN $5::date AND $5::date + 6)))`,
			tenantID, assignmentID, start, d.Format("2006-01-02"), mondayOf(d), coversWeek).Scan(&exists)
		if exists {
			continue
		}
		// A visit inside a planned absence of the client is born suspended.
		status, reason, by := "planned", "", ""
		if suspendedByAbsence(absences, start) {
			status, reason, by = "cancelled", absenceStatusReason, "absence"
		}
		// A holiday the series skips gets its visit all the same, unplanned
		// until the office resolves it; a visit already suspended by an absence
		// needs no decision.
		replan := ""
		if status == "planned" && seriesHolidayConflict(pattern, d) {
			replan = replanHoliday
		}
		_, _ = s.q(r).Exec(r.Context(), `
			INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id,
				planned_start, planned_end, status, status_reason, cancelled_by, cancelled_at, reviewed_at, price_cents,
				staffing_pair_key, replan_reason)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$9,$10,$11,CASE WHEN $11='' THEN NULL ELSE now() END,
				CASE WHEN $11='' THEN NULL ELSE now() END,service_price_at($5, $8::date),
				CASE WHEN $12::text = '' THEN NULL ELSE md5($12::text || ':' || $8::text)::uuid END,
				NULLIF($13::text, ''))`,
			tenantID, assignmentID, clientID, employeeID, serviceTypeID, start, end, d.Format("2006-01-02"),
			status, reason, by, pairID, replan)
	}
	_ = c
}

func scanAssignment(row interface{ Scan(...any) error }) (Assignment, error) {
	var a Assignment
	targets := append([]any{&a.ID, &a.ClientID, &a.ClientName, &a.EmployeeID, &a.EmployeeName,
		&a.ServiceTypeID, &a.ServiceName, &a.Weekday, &a.StartTime, &a.EndTime,
		&a.ValidFrom, &a.ValidTo, &a.Active, &a.Notes, &a.IntervalWeeks, &a.AnchorWeek}, a.PatternFields.targets()...)
	err := row.Scan(append(targets, &a.StaffingPairID, &a.PartnerEmployeeID, &a.PartnerEmployeeName, &a.PartnerMissing, &a.CareSlotID)...)
	return a, err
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
