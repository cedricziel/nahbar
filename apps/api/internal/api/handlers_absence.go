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
	if !can(c, "abwesenheiten.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}

	filters := newListFilters(r)
	status := filters.oneOf("status", "all", "requested", "approved", "rejected", "cancelled")
	kind := filters.oneOf("type", "all", "vacation", "sick", "other")
	employeeID := filters.uuid("employeeId")
	start, hasMonth := filters.month("month")
	if filters.refused(w) {
		return
	}

	where := []string{"a.tenant_id=$1"}
	args := []any{c.TenantID}
	switch scopeOf(c, "abwesenheiten.lesen") {
	case ScopeOwn:
		args = append(args, ownEmployeeID(c))
		where = append(where, "a.employee_id=$"+itoa(len(args)))
	case ScopeTeam:
		where = append(where, teamScopeCond("e.team", "e.id", len(args)+1))
		args = append(args, teamScopeParams(c, "abwesenheiten.lesen")...)
	}
	if status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "a.status=$"+itoa(len(args)))
	}
	if kind != "" && kind != "all" {
		args = append(args, kind)
		where = append(where, "a.type=$"+itoa(len(args)))
	}
	if employeeID != "" && !ownOnly(c, "abwesenheiten.lesen") {
		args = append(args, employeeID)
		where = append(where, "a.employee_id=$"+itoa(len(args)))
	}
	if hasMonth {
		args = append(args, start, start.AddDate(0, 1, 0))
		where = append(where, fmt.Sprintf("a.start_date < $%d AND a.end_date >= $%d", len(args), len(args)-1))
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
	if !can(claimsFrom(r.Context()), "abwesenheiten.beantragen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	var req absenceRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, aerr := s.env(r).requestAbsence(req)
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) approveAbsence(w http.ResponseWriter, r *http.Request) {
	item, aerr := s.env(r).approveAbsence(chi.URLParam(r, "id"))
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) rejectAbsence(w http.ResponseWriter, r *http.Request) {
	var req absenceDecision
	if err := decode(r, &req); err != nil {
		req = absenceDecision{}
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = req.Note
	}
	item, aerr := s.env(r).rejectAbsence(chi.URLParam(r, "id"), reason)
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// vacationBalance holds one employee's vacation figures for a calendar year.
type vacationBalance struct {
	// Entitlement is the annual vacation, prorated for an entry or exit during the year.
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
	var (
		b      vacationBalance
		annual float64
		start  time.Time
		exit   *time.Time
	)
	err := q.QueryRow(ctx, `
		SELECT e.vacation_days, e.vacation_carryover, e.start_date, e.exit_date,
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='approved'),0),
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='requested'),0)
		FROM employees e
		LEFT JOIN absences a ON a.tenant_id=e.tenant_id AND a.employee_id=e.id AND a.type='vacation'
		     AND a.start_date >= make_date($3::int,1,1) AND a.start_date < make_date($3::int+1,1,1)
		WHERE e.tenant_id=$1 AND e.id=$2
		GROUP BY e.id`, tenantID, employeeID, year).Scan(&annual, &b.Carryover, &start, &exit, &b.Approved, &b.Pending)
	b.Entitlement = proratedVacation(annual, year, start, exit)
	return b, err
}

func (s *Server) absenceBalance(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "abwesenheiten.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	employeeID := strings.TrimSpace(r.URL.Query().Get("employeeId"))
	if ownOnly(c, "abwesenheiten.lesen") || employeeID == "" {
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
	if !canManageTeam(c, "abwesenheiten.lesen", team, employeeID) {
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

func (s *Server) cancelAbsence(w http.ResponseWriter, r *http.Request) {
	item, aerr := s.env(r).cancelAbsence(chi.URLParam(r, "id"))
	if aerr != nil {
		aerr.write(w)
		return
	}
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
