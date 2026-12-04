package api

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/pdf"
)

const tripSelect = `
	SELECT t.id::text, t.employee_id::text, e.first_name || ' ' || e.last_name,
	       to_char(t.trip_date,'YYYY-MM-DD'), t.from_label, t.to_label, t.distance_km,
	       t.distance_source, t.rate_cents, t.amount_cents, t.status, COALESCE(t.statement_id::text,'')
	FROM trips t JOIN employees e ON e.id=t.employee_id`

const travelStatementSelect = `
	SELECT ts.id::text, ts.employee_id::text, e.first_name || ' ' || e.last_name,
	       to_char(ts.period_start,'YYYY-MM-DD'), to_char(ts.period_end,'YYYY-MM-DD'),
	       ts.total_km, ts.total_cents, ts.status, ts.submitted_at, ts.approved_at, ts.note, e.team
	FROM travel_statements ts JOIN employees e ON e.id=ts.employee_id`

type correctTripRequest struct {
	DistanceKm *float64 `json:"distanceKm"`
	Reason     string   `json:"reason"`
}

type generateStatementRequest struct {
	EmployeeID string `json:"employeeId"`
	Month      string `json:"month"`
}

type statementDecision struct {
	Reason string `json:"reason"`
	Note   string `json:"note"`
}

func (s *Server) listTrips(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	where := []string{"t.tenant_id=$1"}
	args := []any{c.TenantID}
	switch c.Role {
	case "field":
		if c.EmployeeID == "" {
			fail(w, http.StatusForbidden, "user is not linked to an employee")
			return
		}
		args = append(args, c.EmployeeID)
		where = append(where, "t.employee_id=$"+itoa(len(args)))
	case "teamlead":
		args = append(args, c.Team)
		where = append(where, "e.team=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("month")); v != "" {
		if start, err := time.Parse("2006-01", v); err == nil {
			args = append(args, start, start.AddDate(0, 1, 0))
			where = append(where, fmt.Sprintf("t.trip_date >= $%d AND t.trip_date < $%d", len(args)-1, len(args)))
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("employeeId")); v != "" && c.Role != "field" {
		args = append(args, v)
		where = append(where, "t.employee_id=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "t.status=$"+itoa(len(args)))
	} else {
		where = append(where, "t.status <> 'discarded'")
	}
	if v := strings.TrimSpace(r.URL.Query().Get("statementId")); v != "" {
		args = append(args, v)
		where = append(where, "t.statement_id=$"+itoa(len(args)))
	}
	rows, err := s.q(r).Query(r.Context(), tripSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY t.trip_date DESC, t.created_at DESC LIMIT 1000", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load trips")
		return
	}
	defer rows.Close()
	items := make([]Trip, 0, 64)
	totalKm := 0.0
	totalCents := 0
	for rows.Next() {
		item, err := scanTrip(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read trip")
			return
		}
		totalKm += item.DistanceKm
		totalCents += item.AmountCents
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": len(items),
		"totalKm": round1(totalKm), "totalCents": totalCents,
	})
}

type tripRecord struct {
	EmployeeID, StatementID, Status string
	Km                              float64
	Rate                            int
}

// tripAmountCents is the reimbursement for km at rate cents per kilometre.
func tripAmountCents(km float64, rate int) int {
	return int(math.Round(km * float64(rate)))
}

// tripAccess loads the trip and enforces the caller's scope: field staff see
// only their own trips, team leads only their team's.
func (s *Server) tripAccess(w http.ResponseWriter, r *http.Request, id string) (tripRecord, bool) {
	c := claimsFrom(r.Context())
	var (
		rec  tripRecord
		team string
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT t.employee_id::text, COALESCE(t.statement_id::text,''), t.status, t.distance_km, t.rate_cents, e.team
		FROM trips t JOIN employees e ON e.id=t.employee_id
		WHERE t.tenant_id=$1 AND t.id=$2`, c.TenantID, id).
		Scan(&rec.EmployeeID, &rec.StatementID, &rec.Status, &rec.Km, &rec.Rate, &team)
	switch {
	case !mustUUID(id) || err != nil || c.Role == "client":
		fail(w, http.StatusNotFound, "trip not found")
	case c.Role == "field" && c.EmployeeID != rec.EmployeeID:
		fail(w, http.StatusForbidden, "trip is not yours")
	case c.Role == "teamlead" && team != c.Team:
		fail(w, http.StatusForbidden, "trip is not in your team")
	default:
		return rec, true
	}
	return tripRecord{}, false
}

// tripLocked reports whether the trip's travel statement is submitted or
// approved, which freezes its trips. A failed lookup counts as locked.
func (s *Server) tripLocked(r *http.Request, statementID string) bool {
	if statementID == "" {
		return false
	}
	var status string
	err := s.q(r).QueryRow(r.Context(), `SELECT status FROM travel_statements WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, statementID).Scan(&status)
	return err != nil || status == "submitted" || status == "approved"
}

func (s *Server) correctTrip(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req correctTripRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if req.DistanceKm == nil || *req.DistanceKm < 0 || *req.DistanceKm > 5000 {
		fail(w, http.StatusBadRequest, "distanceKm must be between 0 and 5000")
		return
	}
	if reason == "" {
		fail(w, http.StatusBadRequest, "a correction reason is required")
		return
	}
	trip, ok := s.tripAccess(w, r, id)
	if !ok {
		return
	}
	if trip.Status == "discarded" {
		fail(w, http.StatusConflict, "trip was discarded")
		return
	}
	if s.tripLocked(r, trip.StatementID) {
		fail(w, http.StatusConflict, "travel statement is locked")
		return
	}
	newKm := round1(*req.DistanceKm)
	amount := tripAmountCents(newKm, trip.Rate)
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE trips SET distance_km=$1, amount_cents=$2, distance_source='manual', status='complete'
		WHERE tenant_id=$3 AND id=$4`, newKm, amount, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not correct trip")
		return
	}
	s.audit(r, "correct", "trip", id,
		map[string]any{"distanceKm": trip.Km, "status": trip.Status},
		map[string]any{"distanceKm": newKm, "amountCents": amount, "reason": reason})
	item, _ := scanTrip(s.q(r).QueryRow(r.Context(), tripSelect+" WHERE t.tenant_id=$1 AND t.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

// discardTrip drops an incomplete trip that cannot be completed. The row stays
// so the chain rebuild does not derive it again.
func (s *Server) discardTrip(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req statementDecision
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		fail(w, http.StatusBadRequest, "a reason is required")
		return
	}
	trip, ok := s.tripAccess(w, r, id)
	if !ok {
		return
	}
	if trip.Status != "incomplete" {
		fail(w, http.StatusConflict, "only incomplete trips can be discarded")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE trips SET status='discarded' WHERE tenant_id=$1 AND id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not discard trip")
		return
	}
	s.audit(r, "discard", "trip", id, map[string]any{"status": trip.Status}, map[string]any{"status": "discarded", "reason": reason})
	item, _ := scanTrip(s.q(r).QueryRow(r.Context(), tripSelect+" WHERE t.tenant_id=$1 AND t.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

type tripCorrection struct {
	At       string  `json:"at"`
	UserName string  `json:"userName"`
	OldKm    float64 `json:"oldKm"`
	NewKm    float64 `json:"newKm"`
	Reason   string  `json:"reason"`
}

func (s *Server) tripCorrections(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if _, ok := s.tripAccess(w, r, id); !ok {
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT a.created_at, COALESCE(u.name,''), COALESCE((a.before->>'distanceKm')::float8,0),
		       COALESCE((a.after->>'distanceKm')::float8,0), COALESCE(a.after->>'reason','')
		FROM audit_log a LEFT JOIN users u ON u.id=a.user_id
		WHERE a.tenant_id=$1 AND a.entity='trip' AND a.entity_id=$2 AND a.action='correct'
		ORDER BY a.created_at`, c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load corrections")
		return
	}
	defer rows.Close()
	items := make([]tripCorrection, 0, 4)
	for rows.Next() {
		var (
			item tripCorrection
			at   time.Time
		)
		if err := rows.Scan(&at, &item.UserName, &item.OldKm, &item.NewKm, &item.Reason); err != nil {
			fail(w, http.StatusInternalServerError, "could not read correction")
			return
		}
		item.At = at.Format(time.RFC3339)
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) listTravelStatements(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	where := []string{"ts.tenant_id=$1"}
	args := []any{c.TenantID}
	switch c.Role {
	case "field":
		if c.EmployeeID == "" {
			fail(w, http.StatusForbidden, "user is not linked to an employee")
			return
		}
		args = append(args, c.EmployeeID)
		where = append(where, "ts.employee_id=$"+itoa(len(args)))
	case "teamlead":
		args = append(args, c.Team)
		where = append(where, "e.team=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("month")); v != "" {
		if start, err := time.Parse("2006-01", v); err == nil {
			args = append(args, start, start.AddDate(0, 1, 0))
			where = append(where, fmt.Sprintf("ts.period_start >= $%d AND ts.period_start < $%d", len(args)-1, len(args)))
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "ts.status=$"+itoa(len(args)))
	}
	rows, err := s.q(r).Query(r.Context(), travelStatementSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY ts.period_start DESC", args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load travel statements")
		return
	}
	defer rows.Close()
	items := make([]TravelStatement, 0, 24)
	for rows.Next() {
		item, err := scanTravelStatement(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read travel statement")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) generateTravelStatement(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req generateStatementRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !mustUUID(req.EmployeeID) {
		fail(w, http.StatusBadRequest, "employeeId is required")
		return
	}
	month := strings.TrimSpace(req.Month)
	var start time.Time
	var err error
	if month == "" {
		now := time.Now()
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
	} else {
		start, err = time.Parse("2006-01", month)
		if err != nil {
			fail(w, http.StatusBadRequest, "month must be YYYY-MM")
			return
		}
	}
	end := start.AddDate(0, 1, 0).AddDate(0, 0, -1)

	var exists string
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(id::text,'') FROM travel_statements
		WHERE tenant_id=$1 AND employee_id=$2 AND period_start=$3 AND status <> 'rejected'`,
		c.TenantID, req.EmployeeID, start).Scan(&exists)
	if exists != "" {
		fail(w, http.StatusConflict, "a travel statement for this month already exists")
		return
	}
	var employeeOK bool
	if err := s.q(r).QueryRow(r.Context(), `SELECT true FROM employees WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, req.EmployeeID).Scan(&employeeOK); err != nil {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}

	var (
		totalKm    float64
		totalCents int
		count      int
	)
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(SUM(distance_km),0), COALESCE(SUM(amount_cents),0), count(*)
		FROM trips WHERE tenant_id=$1 AND employee_id=$2 AND statement_id IS NULL AND status='complete'
		  AND trip_date >= $3 AND trip_date <= $4`,
		c.TenantID, req.EmployeeID, start, end).Scan(&totalKm, &totalCents, &count); err != nil {
		fail(w, http.StatusInternalServerError, "could not load trips")
		return
	}
	if count == 0 {
		fail(w, http.StatusBadRequest, "no uninvoiced trips in this month")
		return
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents, status)
		VALUES ($1,$2,$3,$4,$5,$6,'draft') RETURNING id::text`,
		c.TenantID, req.EmployeeID, start, end, round1(totalKm), totalCents).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create travel statement")
		return
	}
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE trips SET statement_id=$1
		WHERE tenant_id=$2 AND employee_id=$3 AND statement_id IS NULL AND status='complete'
		  AND trip_date >= $4 AND trip_date <= $5`,
		id, c.TenantID, req.EmployeeID, start, end)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not attach trips")
		return
	}
	s.audit(r, "generate", "travel_statement", id, nil, map[string]any{
		"employeeId": req.EmployeeID, "month": start.Format("2006-01"), "totalKm": round1(totalKm), "totalCents": totalCents,
	})
	item, _ := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) submitTravelStatement(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid travel statement id")
		return
	}
	var employeeID, status string
	if err := s.q(r).QueryRow(r.Context(), `SELECT employee_id::text, status FROM travel_statements WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, id).Scan(&employeeID, &status); err != nil {
		fail(w, http.StatusNotFound, "travel statement not found")
		return
	}
	if c.Role == "field" && c.EmployeeID != employeeID {
		fail(w, http.StatusForbidden, "travel statement is not yours")
		return
	}
	if status != "draft" && status != "rejected" {
		fail(w, http.StatusConflict, "only draft or rejected statements can be submitted")
		return
	}
	// Trips may have been corrected since the statement was generated or rejected.
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE travel_statements ts SET status='submitted', submitted_at=now(), approved_at=NULL, approved_by=NULL,
		       total_km=x.km, total_cents=x.cents
		FROM (SELECT COALESCE(SUM(distance_km),0) AS km, COALESCE(SUM(amount_cents),0) AS cents
		      FROM trips WHERE tenant_id=$1 AND statement_id=$2 AND status='complete') x
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not submit travel statement")
		return
	}
	s.audit(r, "submit", "travel_statement", id, map[string]any{"status": status}, map[string]any{"status": "submitted"})
	item, _ := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) approveTravelStatement(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid travel statement id")
		return
	}
	var employeeID, status, team string
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT ts.employee_id::text, ts.status, e.team FROM travel_statements ts
		JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &team); err != nil {
		fail(w, http.StatusNotFound, "travel statement not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "travel statement is not in your team")
		return
	}
	if status != "submitted" {
		fail(w, http.StatusConflict, "only submitted statements can be approved")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE travel_statements SET status='approved', approved_at=now(), approved_by=$1
		WHERE tenant_id=$2 AND id=$3`, nilIfEmpty(c.UserID), c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not approve travel statement")
		return
	}
	s.audit(r, "approve", "travel_statement", id, map[string]any{"status": "submitted"}, map[string]any{"status": "approved"})
	item, _ := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) rejectTravelStatement(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid travel statement id")
		return
	}
	var req statementDecision
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = strings.TrimSpace(req.Note)
	}
	if reason == "" {
		fail(w, http.StatusBadRequest, "a rejection reason is required")
		return
	}
	var status, team string
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT ts.status, e.team FROM travel_statements ts
		JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id).Scan(&status, &team); err != nil {
		fail(w, http.StatusNotFound, "travel statement not found")
		return
	}
	if c.Role == "teamlead" && team != c.Team {
		fail(w, http.StatusForbidden, "travel statement is not in your team")
		return
	}
	if status != "submitted" {
		fail(w, http.StatusConflict, "only submitted statements can be rejected")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE travel_statements SET status='rejected', note=$1 WHERE tenant_id=$2 AND id=$3`,
		reason, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not reject travel statement")
		return
	}
	s.audit(r, "reject", "travel_statement", id, map[string]any{"status": "submitted"}, map[string]any{"status": "rejected", "reason": reason})
	item, _ := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusOK, item)
}

// approvedStatement loads an approved statement with its trips for export and
// answers the request itself when the caller may not export it.
func (s *Server) approvedStatement(w http.ResponseWriter, r *http.Request) (TravelStatement, []Trip, bool) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid travel statement id")
		return TravelStatement{}, nil, false
	}
	statement, err := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	switch {
	case err != nil:
		fail(w, http.StatusNotFound, "travel statement not found")
	case c.Role == "client":
		fail(w, http.StatusForbidden, "not allowed for this role")
	case c.Role == "field" && c.EmployeeID != statement.EmployeeID:
		fail(w, http.StatusForbidden, "travel statement is not yours")
	case c.Role == "teamlead" && statement.Team != c.Team:
		fail(w, http.StatusForbidden, "travel statement is not in your team")
	case statement.Status != "approved":
		fail(w, http.StatusConflict, "only approved statements can be exported")
	default:
		rows, err := s.q(r).Query(r.Context(), tripSelect+" WHERE t.tenant_id=$1 AND t.statement_id=$2 AND t.status='complete' ORDER BY t.trip_date, t.created_at",
			c.TenantID, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load trips")
			return TravelStatement{}, nil, false
		}
		defer rows.Close()
		trips := make([]Trip, 0, 64)
		for rows.Next() {
			item, err := scanTrip(rows)
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not read trip")
				return TravelStatement{}, nil, false
			}
			trips = append(trips, item)
		}
		return statement, trips, true
	}
	return TravelStatement{}, nil, false
}

// statementRate is the common per-km rate of the trips in cents, or 0 when
// the trips were reimbursed at different rates.
func statementRate(trips []Trip) int {
	if len(trips) == 0 {
		return 0
	}
	for _, t := range trips {
		if t.RateCents != trips[0].RateCents {
			return 0
		}
	}
	return trips[0].RateCents
}

func rateEuro(cents int) string {
	if cents == 0 {
		return "gemischt"
	}
	return formatDecimal2(float64(cents)/100) + " EUR"
}

func approvalDate(st TravelStatement) string {
	if st.ApprovedAt != nil {
		if t, err := time.Parse(time.RFC3339, *st.ApprovedAt); err == nil {
			return t.Format("02.01.2006")
		}
	}
	return ""
}

func statementPeriod(st TravelStatement) string {
	return deDate(st.PeriodStart) + "-" + deDate(st.PeriodEnd)
}

func (s *Server) exportTravelStatementCSV(w http.ResponseWriter, r *http.Request) {
	st, trips, ok := s.approvedStatement(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fahrtkosten_`+st.EmployeeID+`.csv"`)
	cw := newCSVWriter(w)
	cw.write(payrollHeader...)
	cw.write(payrollRow(st, statementRate(trips))...)
	cw.write()
	cw.write("Datum", "Von", "Nach", "Kilometer", "Betrag")
	for _, t := range trips {
		cw.write(deDate(t.TripDate), t.FromLabel, t.ToLabel,
			formatDecimal(t.DistanceKm), formatDecimal2(float64(t.AmountCents)/100)+" EUR")
	}
	if err := cw.finish(); err != nil {
		fail(w, http.StatusInternalServerError, "could not write csv")
		return
	}
	s.audit(r, "export", "travel_statement", st.ID, nil, map[string]any{"format": "csv"})
}

func (s *Server) exportTravelStatementPDF(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	st, trips, ok := s.approvedStatement(w, r)
	if !ok {
		return
	}
	var p pdf.Provider
	if err := s.q(r).QueryRow(r.Context(), `SELECT name, street, zip, city FROM tenants WHERE id=$1`, c.TenantID).
		Scan(&p.Name, &p.Street, &p.Zip, &p.City); err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	doc := pdf.TravelStatement{
		Employee: st.EmployeeName, CostCenter: st.Team, Period: statementPeriod(st), ApprovedAt: approvalDate(st),
		RateCents: statementRate(trips), TotalKm: st.TotalKm, TotalCents: st.TotalCents,
	}
	for _, t := range trips {
		doc.Trips = append(doc.Trips, pdf.TravelTrip{
			Date: deDate(t.TripDate), From: t.FromLabel, To: t.ToLabel, Km: t.DistanceKm, AmountCents: t.AmountCents,
		})
	}
	out, err := pdf.TravelStatementPDF(p, doc)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="fahrtkosten_`+st.EmployeeID+`.pdf"`)
	_, _ = w.Write(out)
	s.audit(r, "export", "travel_statement", st.ID, nil, map[string]any{"format": "pdf"})
}

// exportPayrollCSV lists the approved statements of a month, one row per
// employee, for the payroll import.
func (s *Server) exportPayrollCSV(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	start, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	rows, err := s.q(r).Query(r.Context(), travelStatementSelect+`
		WHERE ts.tenant_id=$1 AND ts.status='approved' AND ts.period_start >= $2 AND ts.period_start < $3
		ORDER BY e.last_name, e.first_name`, c.TenantID, start, start.AddDate(0, 1, 0))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load travel statements")
		return
	}
	statements := make([]TravelStatement, 0, 32)
	for rows.Next() {
		st, err := scanTravelStatement(rows)
		if err != nil {
			rows.Close()
			fail(w, http.StatusInternalServerError, "could not read travel statement")
			return
		}
		statements = append(statements, st)
	}
	rows.Close()

	// Per statement: the rate of its trips, or 0 when they differ.
	rates := map[string]int{}
	rateRows, err := s.q(r).Query(r.Context(), `
		SELECT statement_id::text, CASE WHEN MIN(rate_cents)=MAX(rate_cents) THEN MIN(rate_cents) ELSE 0 END
		FROM trips t JOIN travel_statements ts ON ts.id=t.statement_id
		WHERE t.tenant_id=$1 AND ts.status='approved' AND ts.period_start >= $2 AND ts.period_start < $3
		GROUP BY statement_id`, c.TenantID, start, start.AddDate(0, 1, 0))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load rates")
		return
	}
	for rateRows.Next() {
		var id string
		var rate int
		if err := rateRows.Scan(&id, &rate); err != nil {
			rateRows.Close()
			fail(w, http.StatusInternalServerError, "could not read rates")
			return
		}
		rates[id] = rate
	}
	rateRows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fahrtkosten_`+start.Format("2006-01")+`.csv"`)
	cw := newCSVWriter(w)
	cw.write(payrollHeader...)
	for _, st := range statements {
		cw.write(payrollRow(st, rates[st.ID])...)
		s.audit(r, "export", "travel_statement", st.ID, nil, map[string]any{"format": "payroll-csv"})
	}
	if err := cw.finish(); err != nil {
		fail(w, http.StatusInternalServerError, "could not write csv")
	}
}

var payrollHeader = []string{"Mitarbeiter", "Kostenstelle", "Zeitraum", "Kilometer", "Kilometersatz", "Betrag", "Freigabedatum"}

func payrollRow(st TravelStatement, rateCents int) []string {
	return []string{
		st.EmployeeName, st.Team, statementPeriod(st), formatDecimal(st.TotalKm),
		rateEuro(rateCents), formatDecimal2(float64(st.TotalCents)/100) + " EUR", approvalDate(st),
	}
}

// csvWriter writes German Excel-friendly CSV: UTF-8 BOM and semicolons.
type csvWriter struct {
	w *csv.Writer
}

func newCSVWriter(w http.ResponseWriter) *csvWriter {
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	return &csvWriter{w: cw}
}

func (c *csvWriter) write(fields ...string) { _ = c.w.Write(fields) }

func (c *csvWriter) finish() error {
	c.w.Flush()
	return c.w.Error()
}

func scanTrip(row interface{ Scan(...any) error }) (Trip, error) {
	var item Trip
	err := row.Scan(&item.ID, &item.EmployeeID, &item.EmployeeName, &item.TripDate, &item.FromLabel,
		&item.ToLabel, &item.DistanceKm, &item.DistanceSource, &item.RateCents, &item.AmountCents,
		&item.Status, &item.StatementID)
	return item, err
}

func scanTravelStatement(row interface{ Scan(...any) error }) (TravelStatement, error) {
	var item TravelStatement
	var submittedAt, approvedAt *time.Time
	err := row.Scan(&item.ID, &item.EmployeeID, &item.EmployeeName, &item.PeriodStart, &item.PeriodEnd,
		&item.TotalKm, &item.TotalCents, &item.Status, &submittedAt, &approvedAt, &item.Note, &item.Team)
	if submittedAt != nil {
		v := submittedAt.Format(time.RFC3339)
		item.SubmittedAt = &v
	}
	if approvedAt != nil {
		v := approvedAt.Format(time.RFC3339)
		item.ApprovedAt = &v
	}
	return item, err
}

func formatDecimal(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', -1, 64), ".", ",")
}

func formatDecimal2(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', 2, 64), ".", ",")
}
