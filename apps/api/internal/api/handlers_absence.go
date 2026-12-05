package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/holidays"
)

const absenceSelect = `
	SELECT a.id::text, a.employee_id::text, e.first_name || ' ' || e.last_name, a.type,
	       to_char(a.start_date,'YYYY-MM-DD'), to_char(a.end_date,'YYYY-MM-DD'),
	       a.days, a.status, a.note, a.requested_at
	FROM absences a JOIN employees e ON e.id=a.employee_id`

type absenceRequest struct {
	EmployeeID string `json:"employeeId"`
	Type       string `json:"type"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	Note       string `json:"note"`
}

type absenceDecision struct {
	Reason string `json:"reason"`
	Note   string `json:"note"`
}

func (s *Server) listAbsences(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}

	where := []string{"a.tenant_id=$1"}
	args := []any{c.TenantID}
	switch c.Role {
	case "field":
		if c.EmployeeID == "" {
			fail(w, http.StatusForbidden, "user is not linked to an employee")
			return
		}
		args = append(args, c.EmployeeID)
		where = append(where, "a.employee_id=$"+itoa(len(args)))
	case "teamlead":
		args = append(args, c.Team)
		where = append(where, "e.team=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "a.status=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("type")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "a.type=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("employeeId")); v != "" && c.Role != "field" {
		args = append(args, v)
		where = append(where, "a.employee_id=$"+itoa(len(args)))
	}
	if month := strings.TrimSpace(r.URL.Query().Get("month")); month != "" {
		if start, err := time.Parse("2006-01", month); err == nil {
			args = append(args, start, start.AddDate(0, 1, 0))
			where = append(where, fmt.Sprintf("a.start_date < $%d AND a.end_date >= $%d", len(args), len(args)-1))
		}
	}

	rows, err := s.q(r).Query(r.Context(), absenceSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY a.start_date DESC, e.last_name", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load absences")
		return
	}
	defer rows.Close()
	items := make([]Absence, 0, 32)
	for rows.Next() {
		item, err := scanAbsence(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read absence")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createAbsence(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	var req absenceRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Type != "vacation" && req.Type != "sick" && req.Type != "other" {
		fail(w, http.StatusBadRequest, "type must be vacation, sick or other")
		return
	}
	employeeID := strings.TrimSpace(req.EmployeeID)
	if c.Role == "field" || employeeID == "" {
		employeeID = c.EmployeeID
	}
	if employeeID == "" {
		fail(w, http.StatusBadRequest, "employeeId is required")
		return
	}
	start, err1 := parseDate(req.StartDate)
	end, err2 := parseDate(req.EndDate)
	if err1 != nil || err2 != nil {
		fail(w, http.StatusBadRequest, "startDate and endDate must be YYYY-MM-DD")
		return
	}
	if end.Before(start) {
		fail(w, http.StatusBadRequest, "endDate must not be before startDate")
		return
	}
	if end.Sub(start) > 366*24*time.Hour {
		fail(w, http.StatusBadRequest, "absence range is too long")
		return
	}
	if req.Type == "vacation" && start.Year() != end.Year() {
		fail(w, http.StatusBadRequest, "vacation must not span two calendar years, file one request per year")
		return
	}

	var team string
	// FOR UPDATE serialises concurrent requests of one employee so the
	// overlap and balance checks below cannot both pass for the same days.
	err := s.q(r).QueryRow(r.Context(), `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2 AND active=true FOR UPDATE`,
		c.TenantID, employeeID).Scan(&team)
	if err != nil {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "employee is not in your team")
		return
	}

	var overlap int
	err = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('requested','approved')
		  AND start_date <= $4 AND end_date >= $3`,
		c.TenantID, employeeID, start, end).Scan(&overlap)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check existing absences")
		return
	}
	if overlap > 0 {
		fail(w, http.StatusConflict, "there is already an absence in this period")
		return
	}

	days := workingDays(start, end)
	if days <= 0 {
		fail(w, http.StatusBadRequest, "the period contains no working days")
		return
	}
	if req.Type == "vacation" {
		balance, err := s.vacationBalance(r, c.TenantID, employeeID, start.Year())
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check vacation balance")
			return
		}
		if days > balance.Available() {
			failInsufficientBalance(w, days, balance.Available())
			return
		}
	}

	// A sick note is a notification, not a request: it is recorded at once.
	status := "requested"
	switch {
	case req.Type == "sick":
		status = "approved"
	case req.Type == "other" && (c.Role == "office" || c.Role == "pdl" || c.Role == "teamlead"):
		status = "approved"
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status, note, decided_at, decided_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id::text`,
		c.TenantID, employeeID, req.Type, start, end, days, status, req.Note,
		decidedAt(status), decidedBy(status, c.UserID)).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create absence")
		return
	}
	s.audit(r, "create", "absence", id, nil, map[string]any{
		"employeeId": employeeID, "type": req.Type, "startDate": req.StartDate,
		"endDate": req.EndDate, "days": days, "status": status,
	})
	item, _ := scanAbsence(s.q(r).QueryRow(r.Context(), absenceSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) approveAbsence(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid absence id")
		return
	}
	var (
		employeeID, absenceType, status, team string
		days                                  float64
		start                                 time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT a.employee_id::text, a.type, a.status, a.days, a.start_date, e.team
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).
		Scan(&employeeID, &absenceType, &status, &days, &start, &team)
	if err != nil {
		fail(w, http.StatusNotFound, "absence not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "absence is not in your team")
		return
	}
	if status != "requested" {
		fail(w, http.StatusConflict, "only requested absences can be approved")
		return
	}
	if absenceType == "vacation" {
		balance, err := s.vacationBalance(r, c.TenantID, employeeID, start.Year())
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check vacation balance")
			return
		}
		if days > balance.Remaining() {
			failInsufficientBalance(w, days, balance.Remaining())
			return
		}
	}
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE absences SET status='approved', decided_at=now(), decided_by=$1
		WHERE tenant_id=$2 AND id=$3 AND status='requested'`, nilIfEmpty(c.UserID), c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusConflict, "absence could not be approved")
		return
	}
	s.audit(r, "approve", "absence", id, map[string]any{"status": "requested"}, map[string]any{"status": "approved"})
	item, _ := scanAbsence(s.q(r).QueryRow(r.Context(), absenceSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) rejectAbsence(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid absence id")
		return
	}
	var req absenceDecision
	if err := decode(r, &req); err != nil {
		req = absenceDecision{}
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = strings.TrimSpace(req.Note)
	}
	if reason == "" {
		reason = "Antrag abgelehnt"
	}
	var (
		status, team string
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT a.status, e.team FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).Scan(&status, &team)
	if err != nil {
		fail(w, http.StatusNotFound, "absence not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "absence is not in your team")
		return
	}
	if status != "requested" {
		fail(w, http.StatusConflict, "only requested absences can be rejected")
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE absences SET status='rejected', note=$1, decided_at=now(), decided_by=$2
		WHERE tenant_id=$3 AND id=$4 AND status='requested'`,
		reason, nilIfEmpty(c.UserID), c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusConflict, "absence could not be rejected")
		return
	}
	s.audit(r, "reject", "absence", id, map[string]any{"status": "requested"}, map[string]any{"status": "rejected", "reason": reason})
	item, _ := scanAbsence(s.q(r).QueryRow(r.Context(), absenceSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

// vacationBalance holds one employee's vacation figures for a calendar year.
type vacationBalance struct {
	Entitlement float64 `json:"entitlement"`
	Carryover   float64 `json:"carryover"`
	Approved    float64 `json:"approved"`
	Pending     float64 `json:"pending"`
}

// Remaining is entitlement plus carry-over minus approved days.
func (b vacationBalance) Remaining() float64 { return b.Entitlement + b.Carryover - b.Approved }

// Available additionally reserves the days of open requests.
func (b vacationBalance) Available() float64 { return b.Remaining() - b.Pending }

func (s *Server) vacationBalance(r *http.Request, tenantID, employeeID string, year int) (vacationBalance, error) {
	return loadVacationBalance(r.Context(), s.q(r), tenantID, employeeID, year)
}

func loadVacationBalance(ctx context.Context, q Querier, tenantID, employeeID string, year int) (vacationBalance, error) {
	var b vacationBalance
	err := q.QueryRow(ctx, `
		SELECT e.vacation_days, e.vacation_carryover,
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='approved'),0),
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='requested'),0)
		FROM employees e
		LEFT JOIN absences a ON a.tenant_id=e.tenant_id AND a.employee_id=e.id AND a.type='vacation'
		     AND a.start_date >= make_date($3::int,1,1) AND a.start_date < make_date($3::int+1,1,1)
		WHERE e.tenant_id=$1 AND e.id=$2
		GROUP BY e.id`, tenantID, employeeID, year).Scan(&b.Entitlement, &b.Carryover, &b.Approved, &b.Pending)
	return b, err
}

func (s *Server) absenceBalance(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	employeeID := strings.TrimSpace(r.URL.Query().Get("employeeId"))
	if c.Role == "field" || employeeID == "" {
		employeeID = c.EmployeeID
	}
	if !mustUUID(employeeID) {
		fail(w, http.StatusBadRequest, "employeeId is required")
		return
	}
	year := time.Now().Year()
	if v := strings.TrimSpace(r.URL.Query().Get("year")); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 2000 || parsed > 2200 {
			fail(w, http.StatusBadRequest, "year must be a four-digit year")
			return
		}
		year = parsed
	}
	var team string
	if err := s.q(r).QueryRow(r.Context(), `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, employeeID).Scan(&team); err != nil {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "employee is not in your team")
		return
	}
	b, err := s.vacationBalance(r, c.TenantID, employeeID, year)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load vacation balance")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		EmployeeID string `json:"employeeId"`
		Year       int    `json:"year"`
		vacationBalance
		Remaining float64 `json:"remaining"`
		Available float64 `json:"available"`
	}{employeeID, year, b, b.Remaining(), b.Available()})
}

// cancelAbsence withdraws a request or cancels (Storno) an approved absence
// that has not fully passed. Cancelled days no longer count towards the balance.
func (s *Server) cancelAbsence(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid absence id")
		return
	}
	var (
		employeeID, status, team string
		end                      time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT a.employee_id::text, a.status, a.end_date, e.team
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &end, &team)
	if err != nil {
		fail(w, http.StatusNotFound, "absence not found")
		return
	}
	if c.Role == "field" && employeeID != c.EmployeeID {
		fail(w, http.StatusForbidden, "absence belongs to another employee")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "absence is not in your team")
		return
	}
	if status != "requested" && status != "approved" {
		fail(w, http.StatusConflict, "only requested or approved absences can be cancelled")
		return
	}
	today := time.Now()
	if end.Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)) {
		fail(w, http.StatusConflict, "the absence period is already over")
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `
		UPDATE absences SET status='cancelled', cancelled_at=now()
		WHERE tenant_id=$1 AND id=$2 AND status IN ('requested','approved')`, c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusConflict, "absence could not be cancelled")
		return
	}
	s.audit(r, "cancel", "absence", id, map[string]any{"status": status}, map[string]any{"status": "cancelled"})
	item, _ := scanAbsence(s.q(r).QueryRow(r.Context(), absenceSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

func scanAbsence(row interface{ Scan(...any) error }) (Absence, error) {
	var item Absence
	var requestedAt time.Time
	err := row.Scan(&item.ID, &item.EmployeeID, &item.EmployeeName, &item.Type,
		&item.StartDate, &item.EndDate, &item.Days, &item.Status, &item.Note, &requestedAt)
	item.RequestedAt = requestedAt.Format(time.RFC3339)
	return item, err
}

func decidedAt(status string) any {
	if status == "approved" {
		return time.Now()
	}
	return nil
}

func decidedBy(status, userID string) any {
	if status == "approved" {
		return nilIfEmpty(userID)
	}
	return nil
}

// workingDays counts Monday–Friday days excluding North Rhine-Westphalia
// public holidays.
func workingDays(start, end time.Time) float64 {
	days := 0.0
	for d := truncateDay(start); !d.After(end); d = d.AddDate(0, 0, 1) {
		if isWorkingDay(d) {
			days++
		}
	}
	return days
}

// isWorkingDay reports whether day is Monday to Friday and no NRW holiday.
func isWorkingDay(day time.Time) bool {
	return day.Weekday() != time.Saturday && day.Weekday() != time.Sunday && !holidays.IsNRW(day)
}
