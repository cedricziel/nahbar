package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/zone"
)

// Einkaufsfahrten (openspec change einkaufsfahrten): the carer records the
// kilometres driven with the client during a visit. The trip is reimbursed to
// the carer and never reaches the client's proof, invoices or budget.

const (
	tripKindShopping  = "shopping"
	maxShoppingTripKm = 300.0
)

func validShoppingKm(km float64) bool { return km > 0 && km <= maxShoppingTripKm }

type shoppingTripRequest struct {
	DistanceKm *float64 `json:"distanceKm"`
	CompanyCar *bool    `json:"companyCar"`
}

func (req shoppingTripRequest) refused(w http.ResponseWriter) bool {
	fields, messages := fieldErrors{}, map[string]string{}
	if req.DistanceKm == nil || !validShoppingKm(round1(*req.DistanceKm)) {
		fields["distanceKm"] = "out_of_range"
		messages["distanceKm"] = "Die Kilometer müssen größer als 0 und höchstens 300 sein."
	}
	if req.CompanyCar == nil {
		fields["companyCar"] = "required"
		messages["companyCar"] = "Bitte privates Auto oder Dienstwagen wählen."
	}
	if len(fields) == 0 {
		return false
	}
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"error": "validation failed", "fields": fields, "messages": messages,
	})
	return true
}

// addShoppingTrip records a shopping trip on the caller's own visit, from the
// check-in until the team lead reviews the visit.
func (s *Server) addShoppingTrip(w http.ResponseWriter, r *http.Request) {
	ctx, c, q := r.Context(), claimsFrom(r.Context()), s.q(r)
	id := chi.URLParam(r, "id")
	if isClientAccount(c) || !can(c, "einsaetze.durchfuehren") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req shoppingTripRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.refused(w) {
		return
	}

	var (
		employeeID, originalID, status, clientName string
		published, reviewed                        bool
		day                                        time.Time
	)
	err := q.QueryRow(ctx, `
		SELECT v.employee_id::text, COALESCE(v.original_employee_id::text,''), v.status,
		       c.first_name || ' ' || c.last_name, v.published_at IS NOT NULL, v.reviewed_at IS NOT NULL,
		       (COALESCE(v.actual_start, v.planned_start) AT TIME ZONE '`+zone.Name()+`')::date
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &originalID, &status, &clientName, &published, &reviewed, &day)
	if err != nil || !published {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if employeeID != c.EmployeeID {
		rejectForeignVisit(w, c, originalID)
		return
	}
	switch {
	case status == "planned":
		failSyncConflict(w, "not_started", "visit is not started")
		return
	case status == "cancelled" || status == "missed":
		failSyncConflict(w, status, "visit did not take place")
		return
	case reviewed:
		failSyncConflict(w, "reviewed", "visit is already reviewed")
		return
	}

	km, rate := round1(*req.DistanceKm), 0
	if !*req.CompanyCar {
		if rate, err = mileageRateOn(ctx, q, c.TenantID, day); err != nil {
			fail(w, http.StatusInternalServerError, "could not load mileage rate")
			return
		}
	}
	statementID, err := openStatementOf(ctx, q, c.TenantID, employeeID, day)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load travel statement")
		return
	}
	var tripID string
	if err := q.QueryRow(ctx, `
		INSERT INTO trips (tenant_id, employee_id, visit_id, kind, company_car, trip_date, to_label,
			distance_km, distance_source, rate_cents, amount_cents, status, statement_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'manual',$9,$10,'complete',$11) RETURNING id::text`,
		c.TenantID, employeeID, id, tripKindShopping, *req.CompanyCar, day, clientName,
		km, rate, tripAmountCents(km, rate), nilIfEmpty(statementID)).Scan(&tripID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the shopping trip")
		return
	}
	if err := refreshOpenStatement(ctx, q, c.TenantID, statementID); err != nil {
		fail(w, http.StatusInternalServerError, "could not refresh travel statement")
		return
	}
	item, err := scanTrip(q.QueryRow(ctx, tripSelect+" WHERE t.tenant_id=$1 AND t.id=$2", c.TenantID, tripID))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load trip")
		return
	}
	s.audit(r, "create", "trip", tripID, nil, map[string]any{
		"kind": tripKindShopping, "visitId": id, "distanceKm": km, "companyCar": *req.CompanyCar, "amountCents": item.AmountCents,
	})
	writeJSON(w, http.StatusCreated, item)
}

// openStatementOf locks and returns the employee's statement of the day's
// month that can still take trips, or "" when there is none: a submitted or
// approved statement never changes.
func openStatementOf(ctx context.Context, q Querier, tenantID, employeeID string, day time.Time) (string, error) {
	var id string
	err := q.QueryRow(ctx, `
		SELECT id::text FROM travel_statements
		WHERE tenant_id=$1 AND employee_id=$2 AND period_start=date_trunc('month', $3::date)::date
		  AND status IN ('draft','rejected')
		ORDER BY status='draft' DESC, created_at DESC LIMIT 1
		FOR UPDATE`, tenantID, employeeID, day).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// refreshOpenStatement sums the trips of a draft or rejected statement again.
func refreshOpenStatement(ctx context.Context, q Querier, tenantID, statementID string) error {
	if statementID == "" {
		return nil
	}
	_, err := q.Exec(ctx, `
		UPDATE travel_statements ts SET total_km=x.km, total_cents=x.cents
		FROM (SELECT COALESCE(SUM(distance_km),0) AS km, COALESCE(SUM(amount_cents),0) AS cents
		      FROM trips WHERE tenant_id=$1 AND statement_id=$2 AND status='complete') x
		WHERE ts.tenant_id=$1 AND ts.id=$2 AND ts.status IN ('draft','rejected')`, tenantID, statementID)
	return err
}
