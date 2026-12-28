package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"matthias/api/internal/zone"
)

// defaultRateCents is the Kilometerpauschale in cents per km for tenants that
// have not stored a rate of their own.
const defaultRateCents = 30

const maxRateCents = 500

// rateAt is the SQL expression for the rate valid on the date; the date column
// and tenant id are passed as expressions so it works in joins and updates.
func rateAt(tenantID, date string) string {
	return `COALESCE((SELECT r.rate_cents FROM mileage_rates r
		WHERE r.tenant_id=` + tenantID + ` AND r.valid_from <= ` + date + `
		ORDER BY r.valid_from DESC LIMIT 1), ` + itoa(defaultRateCents) + `)`
}

func mileageRateOn(ctx context.Context, q Querier, tenantID string, day time.Time) (int, error) {
	var rate int
	err := q.QueryRow(ctx, `SELECT `+rateAt("$1::uuid", "$2::date"), tenantID, day).Scan(&rate)
	return rate, err
}

// repriceOpenTrips applies the rates valid on each trip's date to the trips
// from the date on that are not on a travel statement yet. Statement trips keep
// the rate they were approved with, trips in a company car stay at 0.
func repriceOpenTrips(ctx context.Context, q Querier, tenantID string, from time.Time) error {
	_, err := q.Exec(ctx, `
		UPDATE trips t SET rate_cents=p.rate, amount_cents=ROUND(t.distance_km * p.rate)::int
		FROM (SELECT t2.id, `+rateAt("t2.tenant_id", "t2.trip_date")+` AS rate
		      FROM trips t2 WHERE t2.tenant_id=$1 AND t2.statement_id IS NULL AND t2.trip_date >= $2 AND NOT t2.company_car) p
		WHERE t.id=p.id AND t.rate_cents <> p.rate`, tenantID, from)
	return err
}

type MileageRate struct {
	ID        string `json:"id"`
	ValidFrom string `json:"validFrom"`
	RateCents int    `json:"rateCents"`
}

type setMileageRateRequest struct {
	ValidFrom string `json:"validFrom"`
	RateCents int    `json:"rateCents"`
}

func (s *Server) listMileageRates(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "fahrten.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, to_char(valid_from,'YYYY-MM-DD'), rate_cents
		FROM mileage_rates WHERE tenant_id=$1 ORDER BY valid_from DESC`, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load mileage rates")
		return
	}
	defer rows.Close()
	items := make([]MileageRate, 0, 8)
	for rows.Next() {
		var item MileageRate
		if err := rows.Scan(&item.ID, &item.ValidFrom, &item.RateCents); err != nil {
			fail(w, http.StatusInternalServerError, "could not read mileage rate")
			return
		}
		items = append(items, item)
	}
	rows.Close()
	current := defaultRateCents
	if err := s.q(r).QueryRow(r.Context(), `SELECT `+rateAt("$1::uuid", "(now() AT TIME ZONE '"+zone.Name()+"')::date"), c.TenantID).Scan(&current); err != nil {
		fail(w, http.StatusInternalServerError, "could not load mileage rate")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": len(items), "currentRateCents": current, "defaultRateCents": defaultRateCents,
	})
}

// setMileageRate stores the rate valid from a date. Trips before the date keep
// their rate; trips not yet on a travel statement are repriced.
func (s *Server) setMileageRate(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req setMileageRateRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	from, err := time.Parse("2006-01-02", strings.TrimSpace(req.ValidFrom))
	if err != nil {
		fail(w, http.StatusBadRequest, "validFrom must be YYYY-MM-DD")
		return
	}
	if req.RateCents < 1 || req.RateCents > maxRateCents {
		fail(w, http.StatusBadRequest, "rateCents must be between 1 and 500")
		return
	}
	var item MileageRate
	if err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO mileage_rates (tenant_id, valid_from, rate_cents, created_by)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (tenant_id, valid_from) DO UPDATE SET rate_cents=EXCLUDED.rate_cents, created_by=EXCLUDED.created_by
		RETURNING id::text, to_char(valid_from,'YYYY-MM-DD'), rate_cents`,
		c.TenantID, from, req.RateCents, nilIfEmpty(c.UserID)).Scan(&item.ID, &item.ValidFrom, &item.RateCents); err != nil {
		fail(w, http.StatusInternalServerError, "could not store mileage rate")
		return
	}
	if err := repriceOpenTrips(r.Context(), s.q(r), c.TenantID, from); err != nil {
		fail(w, http.StatusInternalServerError, "could not reprice open trips")
		return
	}
	s.audit(r, "set", "mileage_rate", item.ID, nil, item)
	writeJSON(w, http.StatusCreated, item)
}
