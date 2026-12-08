package api

import (
	"strings"
	"testing"
)

const ratesPath = "/api/v1/mileage-rates"

// Story: fahrtkosten: Standardpauschale anwenden
func TestMileageRateDefaultsToThirtyCents(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	out := e.expect(t, 200, "GET", ratesPath, fx.Tokens["office"], nil)
	if out["currentRateCents"] != float64(30) || out["total"] != float64(0) {
		t.Fatalf("default rate: %v", out)
	}
	e.expect(t, 403, "GET", ratesPath, fx.Tokens["client"], nil)
}

// Story: fahrtkosten: Satz verwalten
func TestMileageRateIsManagedByOffice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	body := map[string]any{"validFrom": "2030-07-01", "rateCents": 35}

	for _, role := range []string{"field", "teamlead", "client"} {
		e.expect(t, 403, "POST", ratesPath, fx.Tokens[role], body)
	}
	for _, bad := range []map[string]any{
		{"validFrom": "2030-07-01", "rateCents": 0},
		{"validFrom": "2030-07-01", "rateCents": 501},
		{"validFrom": "01.07.2030", "rateCents": 35},
		{"rateCents": 35},
	} {
		e.expect(t, 400, "POST", ratesPath, fx.Tokens["office"], bad)
	}

	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], body)
	// The same day replaces the rate instead of adding a second row.
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["pdl"], map[string]any{"validFrom": "2030-07-01", "rateCents": 36})
	out := e.expect(t, 200, "GET", ratesPath, fx.Tokens["teamlead"], nil)
	items := out["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["rateCents"] != float64(36) {
		t.Fatalf("rates: %v", out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='mileage_rate'`, fx.ID); n != "2" {
		t.Errorf("%s audit entries, want 2", n)
	}
}

func TestMileageRateIsTenantScoped(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.expect(t, 201, "POST", ratesPath, a.Tokens["office"], map[string]any{"validFrom": "2000-01-01", "rateCents": 99})
	out := e.expect(t, 200, "GET", ratesPath, b.Tokens["office"], nil)
	if out["total"] != float64(0) {
		t.Fatalf("tenant B sees tenant A's rate: %v", out)
	}
}

// Story: fahrtkosten: Satz erhöhen
// Story: fahrtkosten: Satzwechsel mitten im Monat
func TestRateChangeMidMonthSplitsStatement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-10", "Büro", "Karl Kunde", 10, 300)
	e.addTrip(t, fx, "2030-05-20", "Karl Kunde", "Büro", 10, 300)
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], map[string]any{"validFrom": "2030-05-15", "rateCents": 35})

	st := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": fx.EmployeeID, "month": "2030-05"})
	if st["totalKm"] != 20.0 || st["totalCents"] != float64(650) {
		t.Fatalf("statement must price each trip at its date's rate (300+350): %v", st)
	}
	id := st["id"].(string)
	trips := e.expect(t, 200, "GET", "/api/v1/trips?month=2030-05&statementId="+id, fx.Tokens["office"], nil)["items"].([]any)
	rates := map[string]float64{}
	for _, it := range trips {
		m := it.(map[string]any)
		rates[m["tripDate"].(string)] = m["rateCents"].(float64)
	}
	if rates["2030-05-10"] != 30 || rates["2030-05-20"] != 35 {
		t.Fatalf("trip rates: %v", rates)
	}

	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["office"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/approve", fx.Tokens["office"], nil)
	csv := e.raw("GET", "/api/v1/travel-statements/"+id+"/export.csv", fx.Tokens["office"]).Body.String()
	if !strings.Contains(csv, ";20;gemischt;6,50 EUR;") {
		t.Fatalf("csv must flag the mixed rate: %q", csv)
	}
	if text := e.pdfText(t, "/api/v1/travel-statements/"+id+"/export.pdf", fx.Tokens["field"]); !strings.Contains(text, "gemischt") {
		t.Fatalf("pdf must flag the mixed rate\n%s", text)
	}
}

// Story: fahrtkosten: Bestehende Abrechnungen bleiben unverändert
func TestRateChangeLeavesExistingStatementsUnchanged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-10", "Büro", "Karl Kunde", 10, 300)
	st := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": fx.EmployeeID, "month": "2030-05"})
	id := st["id"].(string)
	e.addTrip(t, fx, "2030-06-10", "Büro", "Karl Kunde", 10, 300) // not on a statement yet

	// A retroactive rate must not touch the statement's trips, but does apply to open trips.
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], map[string]any{"validFrom": "2030-01-01", "rateCents": 40})

	got := e.expect(t, 200, "GET", "/api/v1/travel-statements?month=2030-05", fx.Tokens["office"], nil)["items"].([]any)[0].(map[string]any)
	if got["totalCents"] != float64(300) {
		t.Fatalf("statement changed: %v", got)
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["office"], nil)
	if got := e.scalar(t, `SELECT total_cents::text FROM travel_statements WHERE id=$1`, id); got != "300" {
		t.Fatalf("resubmit repriced the statement: %s", got)
	}
	if got := e.scalar(t, `SELECT amount_cents::text FROM trips WHERE tenant_id=$1 AND trip_date='2030-06-10'`, fx.ID); got != "400" {
		t.Fatalf("open trip amount %s, want 400", got)
	}
}

func TestTripCorrectionUsesRateOfTripDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-20", "Büro", "Karl Kunde", 10, 300)
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], map[string]any{"validFrom": "2030-05-15", "rateCents": 35})
	id := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1`, fx.ID)

	out := e.expect(t, 200, "POST", "/api/v1/trips/"+id+"/correct", fx.Tokens["teamlead"], map[string]any{"distanceKm": 8, "reason": "Umweg"})
	if out["rateCents"] != float64(35) || out["amountCents"] != float64(280) {
		t.Fatalf("corrected trip: %v", out)
	}
}

func TestDerivedTripUsesRateOfTripDate(t *testing.T) {
	e := newEnv(t)
	e.withRouting(routeStub(t, chainRoutes), 1.3)
	fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], map[string]any{"validFrom": "2030-06-10", "rateCents": 35})
	e.expect(t, 201, "POST", ratesPath, fx.Tokens["office"], map[string]any{"validFrom": "2030-06-11", "rateCents": 50})
	v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")

	e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", nil)
	if got := e.scalar(t, `SELECT rate_cents::text || '/' || amount_cents::text FROM trips WHERE tenant_id=$1`, fx.ID); got != "35/140" {
		t.Fatalf("derived trip rate/amount %s, want 35/140", got)
	}
}
