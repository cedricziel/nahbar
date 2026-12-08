package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// routeStub answers OSRM requests from a table keyed by "fromLat>toLat"
// (either direction) and returns 404 for everything else, so unknown legs
// exercise the estimate fallback. No external routing service is involved.
func routeStub(t *testing.T, km map[string]float64) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pair := strings.Split(strings.TrimPrefix(r.URL.Path, "/route/v1/driving/"), ";")
		if len(pair) != 2 {
			http.NotFound(w, r)
			return
		}
		lat := func(p string) string {
			f, _ := strconv.ParseFloat(strings.Split(p, ",")[1], 64)
			return fmt.Sprintf("%.2f", f)
		}
		a, b := lat(pair[0]), lat(pair[1])
		d, ok := km[a+">"+b]
		if !ok {
			d, ok = km[b+">"+a]
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `{"code":"Ok","routes":[{"distance":%f}]}`, d*1000)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func (e *itEnv) withRouting(osrmURL string, detour float64) {
	cfg := config.Config{JWTSecret: testSecret, TokenTTLHours: 1, OSRMURL: osrmURL, RouteDetourFactor: detour}
	e.handler = New(cfg, e.app).Handler()
}

// geoFixture places office, employee home and two clients on distinct
// latitudes so routeStub can tell the legs apart.
type geoFixture struct {
	tenantFx
	ClientB string
}

func (e *itEnv) newGeoTenant(t *testing.T, office, home, a, b float64) geoFixture {
	t.Helper()
	fx := e.newTenant(t)
	e.exec(t, `UPDATE tenants SET office_lat=$2, office_lng=6, office_address='Büro' WHERE id=$1`, fx.ID, office)
	e.exec(t, `UPDATE employees SET home_lat=$2, home_lng=6, home_address='Wohnort' WHERE id=$1`, fx.EmployeeID, home)
	e.exec(t, `UPDATE clients SET lat=$2, lng=6 WHERE id=$1`, fx.ClientID, a)
	clientB := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET lat=$2, lng=6, first_name='Berta' WHERE id=$1`, clientB, b)
	return geoFixture{tenantFx: fx, ClientB: clientB}
}

func (e *itEnv) plannedVisit(t *testing.T, fx tenantFx, clientID, start string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			status, price_cents, published_at)
		VALUES ($1,$2,$3,$4,$5::timestamptz,$5::timestamptz + interval '1 hour','planned',3000,now())
		RETURNING id::text`, fx.ID, clientID, fx.EmployeeID, fx.ServiceID, start)
}

type tripRow struct {
	Leg, From, To, Source, Status string
	Km                            float64
}

func (e *itEnv) trips(t *testing.T, tenantID string) []tripRow {
	t.Helper()
	rows, err := e.owner.Query(context.Background(), `
		SELECT COALESCE(t.leg,''), t.from_label, t.to_label, t.distance_km::float8, t.distance_source, t.status
		FROM trips t LEFT JOIN visits v ON v.id=t.visit_id
		WHERE t.tenant_id=$1 ORDER BY v.actual_start, t.leg DESC`, tenantID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []tripRow
	for rows.Next() {
		var r tripRow
		if err := rows.Scan(&r.Leg, &r.From, &r.To, &r.Km, &r.Source, &r.Status); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func (e *itEnv) checkIn(t *testing.T, fx tenantFx, visitID, at string, geo map[string]any) {
	body := map[string]any{"timestamp": at}
	for k, v := range geo {
		body[k] = v
	}
	e.expect(t, 200, "POST", "/api/v1/visits/"+visitID+"/checkin", fx.Tokens["field"], body)
}

func (e *itEnv) checkOut(t *testing.T, fx tenantFx, visitID, at string) {
	e.expect(t, 200, "POST", "/api/v1/visits/"+visitID+"/checkout", fx.Tokens["field"], map[string]any{"timestamp": at})
}

func expectTrips(t *testing.T, got []tripRow, want ...tripRow) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d trips %+v, want %d %+v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("trip %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

var chainRoutes = map[string]float64{
	"51.01>51.03": 4,   // office → A
	"51.02>51.03": 9,   // home → A
	"51.03>51.04": 2.5, // A → B
	"51.04>51.01": 5,   // B → office
	"51.04>51.02": 11,  // B → home
}

// Story: fahrtkosten: Rückfahrt
// Story: fahrtkosten: Fahrt zwischen zwei Kunden
// Story: fahrtkosten: Routing erfolgreich
// Story: fahrtkosten: Geotag fehlt
func TestTripChainFollowsCheckInAndOut(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, chainRoutes), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")
	v2 := e.plannedVisit(t, fx.tenantFx, fx.ClientB, "2030-06-10T08:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	expectTrips(t, e.trips(t, fx.ID), tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4})

	e.checkOut(t, fx.tenantFx, v1, "2030-06-10T07:00:00Z")
	expectTrips(t, e.trips(t, fx.ID),
		tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4},
		tripRow{"return", "Karl Kunde", "Büro", "routing", "complete", 4}) // A is 4 km from the office, 9 from home

	e.checkIn(t, fx.tenantFx, v2, "2030-06-10T08:00:00Z", nil)
	expectTrips(t, e.trips(t, fx.ID),
		tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4},
		tripRow{"to", "Karl Kunde", "Berta Kunde", "routing", "complete", 2.5})

	e.checkOut(t, fx.tenantFx, v2, "2030-06-10T09:00:00Z")
	expectTrips(t, e.trips(t, fx.ID),
		tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4},
		tripRow{"to", "Karl Kunde", "Berta Kunde", "routing", "complete", 2.5},
		tripRow{"return", "Berta Kunde", "Büro", "routing", "complete", 5})

	// Replaying a check-out must not create duplicates.
	e.checkOut(t, fx.tenantFx, v2, "2030-06-10T09:00:00Z")
	if n := len(e.trips(t, fx.ID)); n != 3 {
		t.Fatalf("got %d trips after replay, want 3", n)
	}
}

func TestFirstTripStartsAtHomeWhenHomeIsNearer(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, map[string]float64{"51.02>51.03": 3, "51.01>51.03": 7}), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	expectTrips(t, e.trips(t, fx.ID), tripRow{"to", "Wohnort", "Karl Kunde", "routing", "complete", 3})
}

func TestTripUsesPlausibleCheckInGeotag(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, map[string]float64{"51.01>51.03": 4, "51.02>51.03": 9}), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	// 55 m from the address: the geotag is the stored position.
	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", map[string]any{"lat": 51.0305, "lng": 6.0, "accuracy": 12})
	if got := e.scalar(t, `SELECT to_lat::text FROM trips WHERE tenant_id=$1`, fx.ID); got != "51.0305" {
		t.Fatalf("stored destination %s, want the geotag 51.0305", got)
	}
}

// Story: fahrtkosten: Unplausible Position
func TestImplausibleGeotagFallsBackToClientAddress(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, map[string]float64{"51.01>51.03": 4, "51.02>51.03": 9}), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", map[string]any{"lat": 60.0, "lng": 6.0})
	expectTrips(t, e.trips(t, fx.ID), tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4})
	if got := e.scalar(t, `SELECT to_lat::text FROM trips WHERE tenant_id=$1`, fx.ID); got != "51.03" {
		t.Fatalf("stored destination %s, want the client address 51.03", got)
	}
}

// Story: fahrtkosten: Sehr lange automatische Fahrt
func TestVeryLongAutomaticLegNeedsConfirmation(t *testing.T) {
	e := newEnv(t)
	e.withRouting("", 1.3)
	fx := e.newGeoTenant(t, 55.0, 55.0, 51.03, 51.04) // office and home ~440 km from the client
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	got := e.trips(t, fx.ID)
	if len(got) != 1 || got[0].Status != "incomplete" || got[0].Km != 0 {
		t.Fatalf("got %+v, want one incomplete trip", got)
	}

	// Until the leg is confirmed it is not part of any statement.
	month := e.scalar(t, `SELECT to_char(trip_date,'YYYY-MM') FROM trips WHERE tenant_id=$1`, fx.ID)
	generate := map[string]any{"employeeId": fx.EmployeeID, "month": month}
	e.expect(t, 400, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"], generate)
	trip := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1`, fx.ID)
	e.expect(t, 200, "POST", "/api/v1/trips/"+trip+"/correct", fx.Tokens["teamlead"], map[string]any{"distanceKm": 440, "reason": "bestätigt"})
	e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"], generate)
}

// Story: fahrtkosten: Zeitstempel eines anderen Tages
func TestCheckInTimestampOutsideThePlannedDayIsIgnored(t *testing.T) {
	e := newEnv(t)
	e.withRouting("", 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-12T06:00:00Z", nil)
	if year := e.scalar(t, `SELECT extract(year FROM actual_start)::text FROM visits WHERE id=$1`, v1); year == "2030" {
		t.Fatal("a check-in time on another day must be replaced by the server clock")
	}
	if day := e.scalar(t, `SELECT trip_date::text FROM trips WHERE tenant_id=$1`, fx.ID); day == "2030-06-12" {
		t.Fatalf("trip landed on the claimed day %s", day)
	}

	e.expect(t, 200, "POST", "/api/v1/visits/"+v1+"/checkout", fx.Tokens["field"], map[string]any{"timestamp": "2030-06-12T07:00:00Z", "deviationComment": "Fehlbedienung"})
	if year := e.scalar(t, `SELECT extract(year FROM actual_end)::text FROM visits WHERE id=$1`, v1); year == "2030" {
		t.Fatal("a check-out time on another day must be replaced by the server clock")
	}
}

// Story: fahrtkosten: Routing nicht verfügbar
func TestTripFallsBackToDetourEstimateWhenRoutingIsDown(t *testing.T) {
	e := newEnv(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	e.withRouting(dead.URL, 1.5)
	fx := e.newGeoTenant(t, 52.0, 53.0, 51.0, 51.04) // office is 1° (111.2 km) from client A
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	expectTrips(t, e.trips(t, fx.ID), tripRow{"to", "Büro", "Karl Kunde", "haversine", "complete", 166.8})
}

// Story: fahrtkosten: Fehlende Position
func TestTripWithoutPositionIsIncompleteUntilCompletedOrDiscarded(t *testing.T) {
	e := newEnv(t)
	e.withRouting("", 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 0, 51.04)
	e.exec(t, `UPDATE clients SET lng=0 WHERE id=$1`, fx.ClientID) // client A has no usable position
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")
	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	e.checkOut(t, fx.tenantFx, v1, "2030-06-10T07:00:00Z")

	expectTrips(t, e.trips(t, fx.ID),
		tripRow{"to", "Wohnort", "Karl Kunde", "haversine", "incomplete", 0},
		tripRow{"return", "Karl Kunde", "Wohnort", "haversine", "incomplete", 0})

	var first, second string
	for _, it := range e.expect(t, 200, "GET", "/api/v1/trips?status=incomplete", fx.Tokens["office"], nil)["items"].([]any) {
		row := it.(map[string]any)
		if row["fromLabel"] == "Wohnort" {
			first = row["id"].(string)
		} else {
			second = row["id"].(string)
		}
	}

	fixed := e.expect(t, 200, "POST", "/api/v1/trips/"+first+"/correct", fx.Tokens["teamlead"],
		map[string]any{"distanceKm": 6.5, "reason": "Adresse fehlte"})
	if fixed["status"] != "complete" || fixed["distanceSource"] != "manual" || fixed["amountCents"] != float64(195) {
		t.Fatalf("manual completion: %v", fixed)
	}

	e.expect(t, 200, "POST", "/api/v1/trips/"+second+"/discard", fx.Tokens["teamlead"], map[string]any{"reason": "Fahrt entfiel"})
	e.expect(t, 409, "POST", "/api/v1/trips/"+second+"/discard", fx.Tokens["teamlead"], map[string]any{"reason": "nochmal"})
	if left := e.expect(t, 200, "GET", "/api/v1/trips", fx.Tokens["office"], nil)["items"].([]any); len(left) != 1 {
		t.Fatalf("discarded trip is still listed: %v", left)
	}
	e.expect(t, 409, "POST", "/api/v1/trips/"+first+"/discard", fx.Tokens["teamlead"], map[string]any{"reason": "nur unvollständige"})
	e.expect(t, 403, "POST", "/api/v1/trips/"+first+"/discard", fx.Tokens["field"], map[string]any{"reason": "x"})
}

// Story: fahrtkosten: Fahrtenkette wird bei jedem Check-in und Check-out neu ermittelt
// Story: fahrtkosten: Fahrt korrigieren
// Story: fahrtkosten: Korrekturhistorie einsehen
func TestManualCorrectionIsAuditedAndSurvivesRechaining(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, chainRoutes), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")
	v2 := e.plannedVisit(t, fx.tenantFx, fx.ClientB, "2030-06-10T08:00:00Z")
	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	e.checkOut(t, fx.tenantFx, v1, "2030-06-10T07:00:00Z")

	list := e.expect(t, 200, "GET", "/api/v1/trips?month=2030-06", fx.Tokens["office"], nil)
	var firstLeg string
	for _, it := range list["items"].([]any) {
		if row := it.(map[string]any); row["toLabel"] == "Karl Kunde" {
			firstLeg = row["id"].(string)
		}
	}

	e.expect(t, 403, "POST", "/api/v1/trips/"+firstLeg+"/correct", fx.Tokens["field"], map[string]any{"distanceKm": 3.8, "reason": "x"})
	e.expect(t, 400, "POST", "/api/v1/trips/"+firstLeg+"/correct", fx.Tokens["teamlead"], map[string]any{"distanceKm": 3.8})
	out := e.expect(t, 200, "POST", "/api/v1/trips/"+firstLeg+"/correct", fx.Tokens["teamlead"],
		map[string]any{"distanceKm": 3.8, "reason": "Baustelle umfahren"})
	if out["distanceKm"] != 3.8 || out["amountCents"] != float64(114) || out["distanceSource"] != "manual" {
		t.Fatalf("corrected trip: %v", out)
	}

	history := e.expect(t, 200, "GET", "/api/v1/trips/"+firstLeg+"/corrections", fx.Tokens["office"], nil)
	items := history["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("history: %v", history)
	}
	entry := items[0].(map[string]any)
	if entry["oldKm"] != 4.0 || entry["newKm"] != 3.8 || entry["reason"] != "Baustelle umfahren" ||
		entry["userName"] != "teamlead" || entry["at"] == "" {
		t.Fatalf("history entry: %v", entry)
	}

	e.checkIn(t, fx.tenantFx, v2, "2030-06-10T08:00:00Z", nil)
	got := e.trips(t, fx.ID)
	if got[0].Km != 3.8 || got[0].Source != "manual" || len(got) != 2 {
		t.Fatalf("corrected leg was overwritten: %+v", got)
	}
}

// Story: fahrtkosten: Routing erfolgreich
func TestRoutedDistanceIsRoundedToOneDecimal(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, map[string]float64{"51.01>51.03": 4.04, "51.02>51.03": 9}), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	expectTrips(t, e.trips(t, fx.ID), tripRow{"to", "Büro", "Karl Kunde", "routing", "complete", 4})
}
