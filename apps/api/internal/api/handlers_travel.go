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
	       to_char(t.trip_date,'YYYY-MM-DD'),
	       CASE WHEN t.kind='shopping' THEN 'Einkaufsfahrt' || CASE WHEN t.company_car THEN ' (Dienstwagen)' ELSE '' END
	            ELSE t.from_label END, t.to_label, t.distance_km,
	       t.distance_source, t.rate_cents, t.amount_cents, t.status, COALESCE(t.statement_id::text,''),
	       t.kind, t.company_car, COALESCE(t.visit_id::text,'')
	FROM trips t JOIN employees e ON e.id=t.employee_id`

const travelStatementSelect = `
	SELECT ts.id::text, ts.employee_id::text, e.first_name || ' ' || e.last_name,
	       to_char(ts.period_start,'YYYY-MM-DD'), to_char(ts.period_end,'YYYY-MM-DD'),
	       ts.total_km, ts.total_cents, ts.status, ts.submitted_at, ts.approved_at, ts.note, e.team,
	       CASE WHEN ts.status<>'approved' THEN 'not_required' WHEN ts.signed_at IS NULL THEN 'open' ELSE 'signed' END,
	       ts.signed_at, ts.supplement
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
	if !can(c, "fahrten.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	filters := newListFilters(r)
	start, hasMonth := filters.month("month")
	employeeID := filters.uuid("employeeId")
	status := filters.oneOf("status", "all", "planned", "complete", "incomplete", "discarded")
	statementID := filters.uuid("statementId")
	if filters.refused(w) {
		return
	}

	where := []string{"t.tenant_id=$1"}
	args := []any{c.TenantID}
	switch scopeOf(c, "fahrten.lesen") {
	case ScopeOwn:
		args = append(args, ownEmployeeID(c))
		where = append(where, "t.employee_id=$"+itoa(len(args)))
	case ScopeTeam:
		where = append(where, teamScopeCond("e.team", "e.id", len(args)+1))
		args = append(args, teamScopeParams(c, "fahrten.lesen")...)
	}
	if hasMonth {
		args = append(args, start, start.AddDate(0, 1, 0))
		where = append(where, fmt.Sprintf("t.trip_date >= $%d AND t.trip_date < $%d", len(args)-1, len(args)))
	}
	if employeeID != "" && !ownOnly(c, "fahrten.lesen") {
		args = append(args, employeeID)
		where = append(where, "t.employee_id=$"+itoa(len(args)))
	}
	if status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "t.status=$"+itoa(len(args)))
	} else {
		where = append(where, "t.status <> 'discarded'")
	}
	if statementID != "" {
		args = append(args, statementID)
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
	EmployeeID, StatementID, Status, Kind string
	Km                                    float64
	Rate                                  int
}

// tripAmountCents is the reimbursement for km at rate cents per kilometre.
func tripAmountCents(km float64, rate int) int {
	return int(math.Round(km * float64(rate)))
}

// tripAccess loads the trip and enforces the scope of the caller's permission:
// own trips only, or only the led team's.
func (s *Server) tripAccess(w http.ResponseWriter, r *http.Request, id, permission string) (tripRecord, bool) {
	c := claimsFrom(r.Context())
	var (
		rec  tripRecord
		team string
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT t.employee_id::text, COALESCE(t.statement_id::text,''), t.status, t.kind, t.distance_km, t.rate_cents, e.team
		FROM trips t JOIN employees e ON e.id=t.employee_id
		WHERE t.tenant_id=$1 AND t.id=$2`, c.TenantID, id).
		Scan(&rec.EmployeeID, &rec.StatementID, &rec.Status, &rec.Kind, &rec.Km, &rec.Rate, &team)
	switch {
	case !mustUUID(id) || err != nil || !can(c, permission):
		fail(w, http.StatusNotFound, "trip not found")
	case ownOnly(c, permission) && c.EmployeeID != rec.EmployeeID:
		fail(w, http.StatusForbidden, "trip is not yours")
	case !canManageTeam(c, permission, team, rec.EmployeeID):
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
	trip, ok := s.tripAccess(w, r, id, "fahrten.korrigieren")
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
	if trip.Kind == tripKindShopping && !validShoppingKm(newKm) {
		fail(w, http.StatusBadRequest, "distanceKm must be above 0 and at most 300")
		return
	}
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

// discardTrip drops an incomplete trip that cannot be completed, or a shopping
// trip entered by mistake. The row stays so the chain rebuild does not derive
// it again.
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
	trip, ok := s.tripAccess(w, r, id, "fahrten.korrigieren")
	if !ok {
		return
	}
	enteredTrip := trip.Kind == tripKindShopping && trip.Status == "complete"
	if trip.Status != "incomplete" && !enteredTrip {
		fail(w, http.StatusConflict, "only incomplete trips can be discarded")
		return
	}
	if s.tripLocked(r, trip.StatementID) {
		fail(w, http.StatusConflict, "travel statement is locked")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE trips SET status='discarded' WHERE tenant_id=$1 AND id=$2`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not discard trip")
		return
	}
	if err := refreshOpenStatement(r.Context(), s.q(r), c.TenantID, trip.StatementID); err != nil {
		fail(w, http.StatusInternalServerError, "could not refresh travel statement")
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
	if _, ok := s.tripAccess(w, r, id, "fahrten.lesen"); !ok {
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
	if !can(c, "fahrtkostenabrechnungen.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	filters := newListFilters(r)
	filters.only("month", "status", "signature")
	start, hasMonth := filters.month("month")
	status := filters.oneOf("status", "all", "draft", "submitted", "approved", "rejected")
	signature := filters.oneOf("signature", "all", "open", "signed")
	if filters.refused(w) {
		return
	}
	where := []string{"ts.tenant_id=$1"}
	args := []any{c.TenantID}
	switch scopeOf(c, "fahrtkostenabrechnungen.lesen") {
	case ScopeOwn:
		args = append(args, ownEmployeeID(c))
		where = append(where, "ts.employee_id=$"+itoa(len(args)))
	case ScopeTeam:
		where = append(where, teamScopeCond("e.team", "e.id", len(args)+1))
		args = append(args, teamScopeParams(c, "fahrtkostenabrechnungen.lesen")...)
	}
	if hasMonth {
		args = append(args, start, start.AddDate(0, 1, 0))
		where = append(where, fmt.Sprintf("ts.period_start >= $%d AND ts.period_start < $%d", len(args)-1, len(args)))
	}
	if status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "ts.status=$"+itoa(len(args)))
	}
	switch signature {
	case "open":
		where = append(where, "ts.status='approved' AND ts.signed_at IS NULL")
	case "signed":
		where = append(where, "ts.signed_at IS NOT NULL")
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

	// A submitted or approved statement never changes; trips that arrived after
	// it go into a supplement.
	var draft, supplement bool
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(bool_or(status='draft'),false), COALESCE(bool_or(status IN ('submitted','approved')),false)
		FROM travel_statements WHERE tenant_id=$1 AND employee_id=$2 AND period_start=$3`,
		c.TenantID, req.EmployeeID, start).Scan(&draft, &supplement); err != nil {
		fail(w, http.StatusInternalServerError, "could not load travel statements")
		return
	}
	if draft {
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
	if count == 0 && supplement {
		fail(w, http.StatusConflict, "a travel statement for this month already exists")
		return
	}
	if count == 0 {
		fail(w, http.StatusBadRequest, "no uninvoiced trips in this month")
		return
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents, status, supplement)
		VALUES ($1,$2,$3,$4,$5,$6,'draft',$7) RETURNING id::text`,
		c.TenantID, req.EmployeeID, start, end, round1(totalKm), totalCents, supplement).Scan(&id)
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
		"employeeId": req.EmployeeID, "month": start.Format("2006-01"), "totalKm": round1(totalKm), "totalCents": totalCents, "supplement": supplement,
	})
	item, _ := scanTravelStatement(s.q(r).QueryRow(r.Context(), travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", c.TenantID, id))
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) submitTravelStatement(w http.ResponseWriter, r *http.Request) {
	item, aerr := s.env(r).submitTravelStatement(chi.URLParam(r, "id"))
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) approveTravelStatement(w http.ResponseWriter, r *http.Request) {
	item, aerr := s.env(r).approveTravelStatement(chi.URLParam(r, "id"))
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// signStatementRequest carries the signature as a PNG data URL. Timestamp is
// the time the app took it, which differs from the arrival of the request
// when it was signed without a connection.
type signStatementRequest struct {
	Signature string     `json:"signature"`
	Timestamp *time.Time `json:"timestamp"`
}

func (s *Server) signTravelStatement(w http.ResponseWriter, r *http.Request) {
	var req signStatementRequest
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, aerr := s.env(r).signTravelStatement(chi.URLParam(r, "id"), req.Signature, req.Timestamp)
	if aerr != nil {
		aerr.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) rejectTravelStatement(w http.ResponseWriter, r *http.Request) {
	var req statementDecision
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = req.Note
	}
	item, aerr := s.env(r).rejectTravelStatement(chi.URLParam(r, "id"), reason)
	if aerr != nil {
		aerr.write(w)
		return
	}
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
	case !can(c, "fahrtkostenabrechnungen.lesen"):
		fail(w, http.StatusForbidden, "not allowed for this role")
	case ownOnly(c, "fahrtkostenabrechnungen.lesen") && c.EmployeeID != statement.EmployeeID:
		fail(w, http.StatusForbidden, "travel statement is not yours")
	case !canManageTeam(c, "fahrtkostenabrechnungen.lesen", statement.Team, statement.EmployeeID):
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

// statementRate is the common per-km rate of the reimbursed trips in cents, 0
// when they were reimbursed at different rates, and pdf.NoRate when every trip
// was made in a company car.
func statementRate(trips []Trip) int {
	rate := pdf.NoRate
	for _, t := range trips {
		switch {
		case t.CompanyCar:
		case rate == pdf.NoRate:
			rate = t.RateCents
		case rate != t.RateCents:
			return 0
		}
	}
	return rate
}

func rateEuro(cents int) string {
	switch cents {
	case 0:
		return "gemischt"
	case pdf.NoRate:
		return "–"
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

// signingDate is the day the employee signed, empty before.
func signingDate(st TravelStatement) string {
	if st.SignedAt != nil {
		if t, err := time.Parse(time.RFC3339, *st.SignedAt); err == nil {
			return t.Format("02.01.2006")
		}
	}
	return ""
}

func statementPeriod(st TravelStatement) string {
	period := deDate(st.PeriodStart) + "-" + deDate(st.PeriodEnd)
	if st.Supplement {
		period += " (Nachtrag)"
	}
	return period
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
		SignedAt: signingDate(st),
	}
	if doc.SignedAt != "" {
		var image string
		if err := s.q(r).QueryRow(r.Context(), `SELECT signature_data FROM travel_statements WHERE tenant_id=$1 AND id=$2`,
			c.TenantID, st.ID).Scan(&image); err != nil {
			fail(w, http.StatusInternalServerError, "could not load signature")
			return
		}
		doc.Signature = signaturePNG(image)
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

// exportPayrollCSV lists the approved and signed statements of a month, one
// row per employee, for the payroll import. Approved statements the employee
// has not signed yet stay out; X-Unsigned-Statements counts them.
func (s *Server) exportPayrollCSV(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	start, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		fail(w, http.StatusBadRequest, "month must be YYYY-MM")
		return
	}
	rows, err := s.q(r).Query(r.Context(), travelStatementSelect+`
		WHERE ts.tenant_id=$1 AND ts.status='approved' AND ts.signed_at IS NOT NULL
		  AND ts.period_start >= $2 AND ts.period_start < $3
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

	// Per statement what statementRate tells for one.
	rates := map[string]int{}
	rateRows, err := s.q(r).Query(r.Context(), `
		SELECT statement_id::text, CASE
		           WHEN bool_and(t.company_car) THEN `+strconv.Itoa(pdf.NoRate)+`
		           WHEN MIN(rate_cents) FILTER (WHERE NOT t.company_car)=MAX(rate_cents) THEN MAX(rate_cents)
		           ELSE 0 END
		FROM trips t JOIN travel_statements ts ON ts.id=t.statement_id
		WHERE t.tenant_id=$1 AND t.status='complete' AND ts.status='approved' AND ts.signed_at IS NOT NULL
		  AND ts.period_start >= $2 AND ts.period_start < $3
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

	var unsigned int
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM travel_statements
		WHERE tenant_id=$1 AND status='approved' AND signed_at IS NULL AND period_start >= $2 AND period_start < $3`,
		c.TenantID, start, start.AddDate(0, 1, 0)).Scan(&unsigned); err != nil {
		fail(w, http.StatusInternalServerError, "could not count unsigned travel statements")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fahrtkosten_`+start.Format("2006-01")+`.csv"`)
	w.Header().Set("X-Unsigned-Statements", strconv.Itoa(unsigned))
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

var payrollHeader = []string{"Mitarbeiter", "Kostenstelle", "Zeitraum", "Kilometer", "Kilometersatz", "Betrag", "Freigabedatum", "Unterschrieben am"}

func payrollRow(st TravelStatement, rateCents int) []string {
	return []string{
		st.EmployeeName, st.Team, statementPeriod(st), formatDecimal(st.TotalKm),
		rateEuro(rateCents), formatDecimal2(float64(st.TotalCents)/100) + " EUR", approvalDate(st), signingDate(st),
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
		&item.Status, &item.StatementID, &item.Kind, &item.CompanyCar, &item.VisitID)
	return item, err
}

func scanTravelStatement(row interface{ Scan(...any) error }) (TravelStatement, error) {
	var item TravelStatement
	var submittedAt, approvedAt, signedAt *time.Time
	err := row.Scan(&item.ID, &item.EmployeeID, &item.EmployeeName, &item.PeriodStart, &item.PeriodEnd,
		&item.TotalKm, &item.TotalCents, &item.Status, &submittedAt, &approvedAt, &item.Note, &item.Team,
		&item.SignatureState, &signedAt, &item.Supplement)
	if submittedAt != nil {
		v := submittedAt.Format(time.RFC3339)
		item.SubmittedAt = &v
	}
	if approvedAt != nil {
		v := approvedAt.Format(time.RFC3339)
		item.ApprovedAt = &v
	}
	if signedAt != nil {
		v := signedAt.Format(time.RFC3339)
		item.SignedAt = &v
	}
	return item, err
}

func formatDecimal(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', -1, 64), ".", ",")
}

func formatDecimal2(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', 2, 64), ".", ",")
}
