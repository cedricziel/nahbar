package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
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

	var team string
	err := s.q(r).QueryRow(r.Context(), `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2 AND active=true`,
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
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('requested','approved')
		  AND start_date <= $4 AND end_date >= $3`,
		c.TenantID, employeeID, start, end).Scan(&overlap)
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
		remaining, err := s.vacationRemaining(r, c.TenantID, employeeID, start, "")
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check vacation balance")
			return
		}
		if days > remaining {
			fail(w, http.StatusConflict, fmt.Sprintf("insufficient vacation balance: %.1f of %.1f days remaining", days, remaining))
			return
		}
	}

	status := "requested"
	if req.Type == "sick" || req.Type == "other" {
		if c.Role == "office" || c.Role == "pdl" || c.Role == "teamlead" {
			status = "approved"
		}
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
		remaining, err := s.vacationRemaining(r, c.TenantID, employeeID, start, "")
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check vacation balance")
			return
		}
		if days > remaining {
			fail(w, http.StatusConflict, fmt.Sprintf("insufficient vacation balance: %.1f of %.1f days remaining", days, remaining))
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

func (s *Server) vacationRemaining(r *http.Request, tenantID, employeeID string, yearSource time.Time, excludeID string) (float64, error) {
	var remaining float64
	err := s.q(r).QueryRow(r.Context(), `
		SELECT e.vacation_days + e.vacation_carryover -
		       COALESCE((SELECT SUM(a.days) FROM absences a
		                 WHERE a.tenant_id=e.tenant_id AND a.employee_id=e.id
		                   AND a.type='vacation' AND a.status='approved'
		                   AND a.id <> COALESCE($3::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
		                   AND EXTRACT(YEAR FROM a.start_date)=EXTRACT(YEAR FROM $4::date)),0)
		FROM employees e WHERE e.tenant_id=$1 AND e.id=$2`,
		tenantID, employeeID, nilIfEmpty(excludeID), yearSource).Scan(&remaining)
	return remaining, err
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

var nrwHolidays = map[string]bool{
	"2025-01-01": true, // Neujahr
	"2025-04-18": true, // Karfreitag
	"2025-04-21": true, // Ostermontag
	"2025-05-01": true, // Tag der Arbeit
	"2025-05-29": true, // Christi Himmelfahrt
	"2025-06-09": true, // Pfingstmontag
	"2025-06-19": true, // Fronleichnam
	"2025-10-03": true, // Tag der Deutschen Einheit
	"2025-11-01": true, // Allerheiligen
	"2025-12-25": true,
	"2025-12-26": true,
	"2026-01-01": true,
	"2026-04-03": true, // Karfreitag
	"2026-04-06": true, // Ostermontag
	"2026-05-01": true,
	"2026-05-14": true, // Christi Himmelfahrt
	"2026-05-25": true, // Pfingstmontag
	"2026-06-04": true, // Fronleichnam
	"2026-10-03": true,
	"2026-11-01": true,
	"2026-12-25": true,
	"2026-12-26": true,
}

// workingDays counts Monday–Friday days excluding North Rhine-Westphalia
// public holidays for 2025 and 2026.
func workingDays(start, end time.Time) float64 {
	days := 0.0
	for d := truncateDay(start); !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		if nrwHolidays[d.Format("2006-01-02")] {
			continue
		}
		days++
	}
	return days
}
