package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"matthias/api/internal/travel"
)

// defaultRateCents is the Kilometerpauschale in cents per km. A per-tenant
// rate with a validity date is not implemented yet.
const defaultRateCents = 30

const (
	// A geotag farther than this from the client's address is not trusted:
	// the address stands in, so a manipulated position cannot inflate a trip.
	maxGeotagDeviationKm = 1.0
	// Longer automatic legs need a manual confirmation before they are paid.
	maxAutoLegKm = 300.0
)

// tripTimezone decides which calendar day a check-in belongs to.
const tripTimezone = "Europe/Berlin"

func (s *Server) tripCalculator() travel.Calculator {
	calc := travel.Calculator{DetourFactor: s.cfg.RouteDetourFactor}
	if base := strings.TrimSpace(s.cfg.OSRMURL); base != "" {
		calc.Router = travel.OSRM{BaseURL: base}
	}
	return calc
}

// rebuildTripChain re-derives the trips of the employee's working day that
// contains the visit. Deriving trips is best effort: it runs in a savepoint so
// a failure is logged without aborting the check-in/check-out transaction.
func (s *Server) rebuildTripChain(r *http.Request, employeeID, visitID string) {
	ctx := r.Context()
	sp, err := s.q(r).Begin(ctx)
	if err == nil {
		defer func() { _ = sp.Rollback(ctx) }()
		if err = s.deriveTrips(ctx, sp, claimsFrom(ctx).TenantID, employeeID, visitID); err == nil {
			err = sp.Commit(ctx)
		}
	}
	if err != nil {
		slog.Error("could not derive trips", "visit", visitID, "error", err)
	}
}

type tripKey struct {
	kind    travel.LegKind
	visitID string
}

type existingTrip struct {
	id, status, source string
	rate               int
	attached           bool
}

// frozen trips are never regenerated: a person corrected or discarded them,
// or they already belong to a travel statement.
func (t existingTrip) frozen() bool {
	return t.attached || t.source == "manual" || t.status == "discarded"
}

func (s *Server) deriveTrips(ctx context.Context, q Querier, tenantID, employeeID, visitID string) error {
	var day time.Time
	if err := q.QueryRow(ctx, `
		SELECT (actual_start AT TIME ZONE '`+tripTimezone+`')::date FROM visits
		WHERE tenant_id=$1 AND id=$2 AND actual_start IS NOT NULL`, tenantID, visitID).Scan(&day); err != nil {
		return err
	}
	stops, err := dayStops(ctx, q, tenantID, employeeID, day)
	if err != nil || len(stops) == 0 {
		return err
	}
	home, office, err := tripBases(ctx, q, tenantID, employeeID)
	if err != nil {
		return err
	}
	legs := travel.PlanDay(ctx, s.tripCalculator(), home, office, stops)
	for i := range legs {
		if legs[i].Distance.Km > maxAutoLegKm {
			legs[i].Complete = false
		}
	}

	existing, err := derivedTrips(ctx, q, tenantID, employeeID, day)
	if err != nil {
		return err
	}
	keep := make(map[tripKey]bool, len(legs))
	for _, leg := range legs {
		key := tripKey{leg.Kind, leg.VisitID}
		cur, found := existing[key]
		if found && cur.frozen() {
			continue
		}
		if leg.Complete && leg.Distance.Km <= 0 {
			continue
		}
		keep[key] = true
		status, km, source, rate := "complete", leg.Distance.Km, leg.Distance.Source, defaultRateCents
		if !leg.Complete {
			status, km, source = "incomplete", 0, travel.SourceEstimate
		}
		if found {
			rate = cur.rate
		}
		amount := tripAmountCents(km, rate)
		if found {
			if _, err := q.Exec(ctx, `
				UPDATE trips SET from_label=$1, from_lat=$2, from_lng=$3, to_label=$4, to_lat=$5, to_lng=$6,
					distance_km=$7, distance_source=$8, amount_cents=$9, status=$10
				WHERE tenant_id=$11 AND id=$12
				  AND statement_id IS NULL AND distance_source <> 'manual' AND status <> 'discarded'`,
				leg.FromLabel, leg.From.Lat, leg.From.Lng, leg.ToLabel, leg.To.Lat, leg.To.Lng,
				km, source, amount, status, tenantID, cur.id); err != nil {
				return err
			}
			continue
		}
		if _, err := q.Exec(ctx, `
			INSERT INTO trips (tenant_id, employee_id, visit_id, leg, trip_date, from_label, from_lat, from_lng,
				to_label, to_lat, to_lng, distance_km, distance_source, rate_cents, amount_cents, status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
			tenantID, employeeID, leg.VisitID, string(leg.Kind), day, leg.FromLabel, leg.From.Lat, leg.From.Lng,
			leg.ToLabel, leg.To.Lat, leg.To.Lng, km, source, rate, amount, status); err != nil {
			return err
		}
	}
	for key, cur := range existing {
		if keep[key] || cur.frozen() {
			continue
		}
		if _, err := q.Exec(ctx, `DELETE FROM trips WHERE tenant_id=$1 AND id=$2
			AND statement_id IS NULL AND distance_source <> 'manual' AND status <> 'discarded'`, tenantID, cur.id); err != nil {
			return err
		}
	}
	return nil
}

// dayStops lists the employee's started visits of the day in check-in order.
// The geotag from check-in/out is the position; without one the client's
// address stands in.
func dayStops(ctx context.Context, q Querier, tenantID, employeeID string, day time.Time) ([]travel.Stop, error) {
	rows, err := q.Query(ctx, `
		SELECT v.id::text, v.client_id::text, c.first_name || ' ' || c.last_name, c.lat, c.lng,
		       v.start_lat, v.start_lng, v.end_lat, v.end_lng, v.status='completed'
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.status IN ('in_progress','completed')
		  AND v.actual_start IS NOT NULL
		  AND (v.actual_start AT TIME ZONE '`+tripTimezone+`')::date = $3
		ORDER BY v.actual_start, v.created_at`, tenantID, employeeID, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stops []travel.Stop
	for rows.Next() {
		var (
			st                           travel.Stop
			addrLat, addrLng             float64
			inLat, inLng, outLat, outLng *float64
		)
		if err := rows.Scan(&st.VisitID, &st.ClientID, &st.Label, &addrLat, &addrLng,
			&inLat, &inLng, &outLat, &outLng, &st.Completed); err != nil {
			return nil, err
		}
		address := travel.Point{Lat: addrLat, Lng: addrLng}
		st.In, st.Out = geotagOr(inLat, inLng, address), geotagOr(outLat, outLng, address)
		stops = append(stops, st)
	}
	return stops, rows.Err()
}

// geotagOr prefers the check-in/out geotag while it is plausible, i.e. within
// maxGeotagDeviationKm of the client's address.
func geotagOr(lat, lng *float64, address travel.Point) travel.Point {
	if lat != nil && lng != nil {
		p := travel.Point{Lat: *lat, Lng: *lng}
		if p.Valid() && (!address.Valid() || p.DistanceKm(address) <= maxGeotagDeviationKm) {
			return p
		}
	}
	return address
}

// checkTime returns the client's check-in/out timestamp only when it falls on
// the visit's planned day (Europe/Berlin), else the server clock. This stops a
// check-in from rewriting the trip chain of another day.
func (s *Server) checkTime(ctx context.Context, q Querier, tenantID, visitID string, claimed *time.Time) time.Time {
	if claimed == nil {
		return time.Now()
	}
	var sameDay bool
	err := q.QueryRow(ctx, `
		SELECT ($3::timestamptz AT TIME ZONE '`+tripTimezone+`')::date = (planned_start AT TIME ZONE '`+tripTimezone+`')::date
		FROM visits WHERE tenant_id=$1 AND id=$2`, tenantID, visitID, *claimed).Scan(&sameDay)
	if err != nil || !sameDay {
		return time.Now()
	}
	return *claimed
}

func tripBases(ctx context.Context, q Querier, tenantID, employeeID string) (home, office travel.Place, err error) {
	if err = q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(home_address,''),'Wohnort'), home_lat, home_lng
		FROM employees WHERE tenant_id=$1 AND id=$2`, tenantID, employeeID).
		Scan(&home.Label, &home.Lat, &home.Lng); err != nil {
		return
	}
	err = q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(office_address,''),'Büro'), office_lat, office_lng
		FROM tenants WHERE id=$1`, tenantID).Scan(&office.Label, &office.Lat, &office.Lng)
	return
}

func derivedTrips(ctx context.Context, q Querier, tenantID, employeeID string, day time.Time) (map[tripKey]existingTrip, error) {
	rows, err := q.Query(ctx, `
		SELECT id::text, leg, visit_id::text, status, distance_source, rate_cents, statement_id IS NOT NULL
		FROM trips
		WHERE tenant_id=$1 AND employee_id=$2 AND trip_date=$3 AND leg IS NOT NULL AND visit_id IS NOT NULL`,
		tenantID, employeeID, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[tripKey]existingTrip{}
	for rows.Next() {
		var (
			t    existingTrip
			key  tripKey
			kind string
		)
		if err := rows.Scan(&t.id, &kind, &key.visitID, &t.status, &t.source, &t.rate, &t.attached); err != nil {
			return nil, err
		}
		key.kind = travel.LegKind(kind)
		out[key] = t
	}
	return out, rows.Err()
}
