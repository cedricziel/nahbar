package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

func (e *itEnv) addTrip(t *testing.T, fx tenantFx, date, from, to string, km float64, cents int) {
	t.Helper()
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km,
			distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,$3,$4,$5,$6,'routing',30,$7,'complete')`, fx.ID, fx.EmployeeID, date, from, to, km, cents)
}

// raw returns the response of an arbitrary request, for non-JSON bodies.
func (e *itEnv) raw(method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

// Story: fahrtkosten: Monatsabrechnung erstellen
// Story: fahrtkosten: Abrechnung einreichen
// Story: fahrtkosten: Abrechnung genehmigen
// Story: fahrtkosten: Abrechnung ablehnen
// Story: fahrtkosten: Ablehnung ohne Begründung
// Story: fahrtkosten: Erneut einreichen nach Korrektur
// Story: fahrtkosten: Ungültiger Statuswechsel
// Story: fahrtkosten: Export nicht genehmigter Abrechnungen
// Story: fahrtkosten: PDF einer Abrechnung
func TestTravelStatementLifecycle(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-06", "Büro", "Karl Kunde", 4.2, 126)
	e.addTrip(t, fx, "2030-05-06", "Karl Kunde", "Büro", 4.8, 144)
	e.addTrip(t, fx, "2030-06-03", "Büro", "Karl Kunde", 9, 270) // other month

	generate := map[string]any{"employeeId": fx.EmployeeID, "month": "2030-05"}
	e.expect(t, 403, "POST", "/api/v1/travel-statements/generate", fx.Tokens["field"], generate)
	e.expect(t, 403, "POST", "/api/v1/travel-statements/generate", fx.Tokens["teamlead"], generate)
	st := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"], generate)
	id := st["id"].(string)
	if st["status"] != "draft" || st["totalKm"] != 9.0 || st["totalCents"] != float64(270) {
		t.Fatalf("generated statement: %v", st)
	}
	e.expect(t, 409, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"], generate)
	path := "/api/v1/travel-statements/" + id

	// Only submitted statements can be decided; nothing can be exported yet.
	e.expect(t, 409, "POST", path+"/approve", fx.Tokens["teamlead"], nil)
	e.expect(t, 409, "POST", path+"/reject", fx.Tokens["teamlead"], map[string]any{"reason": "x"})
	e.expect(t, 409, "GET", path+"/export.csv", fx.Tokens["office"], nil)
	e.expect(t, 409, "GET", path+"/export.pdf", fx.Tokens["office"], nil)
	e.expect(t, 403, "POST", path+"/submit", fx.Tokens["client"], nil)

	e.expect(t, 200, "POST", path+"/submit", fx.Tokens["field"], nil)
	e.expect(t, 409, "POST", path+"/submit", fx.Tokens["field"], nil)

	trip := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1 AND to_label='Büro'`, fx.ID)
	e.expect(t, 409, "POST", "/api/v1/trips/"+trip+"/correct", fx.Tokens["teamlead"], map[string]any{"distanceKm": 4, "reason": "gesperrt"})

	e.expect(t, 400, "POST", path+"/reject", fx.Tokens["teamlead"], map[string]any{})
	rejected := e.expect(t, 200, "POST", path+"/reject", fx.Tokens["teamlead"], map[string]any{"reason": "Fahrt 2 prüfen"})
	if rejected["status"] != "rejected" || rejected["note"] != "Fahrt 2 prüfen" {
		t.Fatalf("rejected statement: %v", rejected)
	}
	e.expect(t, 409, "POST", path+"/approve", fx.Tokens["teamlead"], nil)

	// The employee corrects the trip and resubmits; totals follow the trips.
	e.expect(t, 200, "POST", "/api/v1/trips/"+trip+"/correct", fx.Tokens["teamlead"], map[string]any{"distanceKm": 3.8, "reason": "Umweg"})
	resubmitted := e.expect(t, 200, "POST", path+"/submit", fx.Tokens["field"], nil)
	if resubmitted["totalKm"] != 8.0 || resubmitted["totalCents"] != float64(240) {
		t.Fatalf("totals were not refreshed: %v", resubmitted)
	}

	e.expect(t, 403, "POST", path+"/approve", fx.Tokens["field"], nil)
	approved := e.expect(t, 200, "POST", path+"/approve", fx.Tokens["teamlead"], nil)
	if approved["status"] != "approved" || approved["approvedAt"] == nil {
		t.Fatalf("approved statement: %v", approved)
	}
	e.expect(t, 409, "POST", path+"/approve", fx.Tokens["teamlead"], nil)
	e.expect(t, 409, "POST", path+"/submit", fx.Tokens["field"], nil)

	csv := e.raw("GET", path+"/export.csv", fx.Tokens["office"])
	if csv.Code != 200 || !strings.Contains(csv.Body.String(), "Kostenstelle") ||
		!strings.Contains(csv.Body.String(), "Erika Muster;Team A;01.05.2030-31.05.2030;8;0,30 EUR;2,40 EUR;") {
		t.Fatalf("csv export: %d %q", csv.Code, csv.Body.String())
	}
	pdf := e.raw("GET", path+"/export.pdf", fx.Tokens["field"])
	if pdf.Code != 200 || pdf.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(pdf.Body.String(), "%PDF") {
		t.Fatalf("pdf export: %d %s", pdf.Code, pdf.Header())
	}
	text := pdftest.Text(pdf.Body.Bytes())
	for _, want := range []string{"Erika Muster", "Team A", "01.05.2030", "0,30", "Büro", "Karl Kunde", "8,0", "2,40"} {
		if !strings.Contains(text, want) {
			t.Errorf("travel statement PDF is missing %q\n%s", want, text)
		}
	}
	other := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id)
		VALUES ($1,'colleague@'||$2,$3,'colleague','field','Team A',$4)`, fx.ID, fx.Slug+".test", e.hash, other)
	colleague := e.expect(t, 200, "POST", "/api/v1/auth/login", "",
		map[string]string{"email": "colleague@" + fx.Slug + ".test", "password": testPassword})["token"].(string)
	for _, ext := range []string{"csv", "pdf"} {
		if got := e.raw("GET", path+"/export."+ext, colleague).Code; got != http.StatusForbidden {
			t.Errorf("colleague export.%s: status %d, want 403", ext, got)
		}
	}
	e.expect(t, 403, "GET", path+"/export.pdf", fx.Tokens["client"], nil)

	for _, format := range []string{"csv", "pdf"} {
		if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='travel_statement'
			AND action='export' AND after->>'format'=$2`, fx.ID, format); n != "1" {
			t.Errorf("%s audit entries for %s export, want 1", n, format)
		}
	}
}

// Story: fahrtkosten: CSV für die Lohnabrechnung
func TestMonthlyPayrollCSV(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-06", "Büro", "Karl Kunde", 10, 300)
	st := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": fx.EmployeeID, "month": "2030-05"})
	id := st["id"].(string)
	// A second employee whose statement is still a draft must not be exported.
	second := e.addEmployee(t, fx.ID, "Team B")
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km,
		distance_source, rate_cents, amount_cents, status) VALUES ($1,$2,'2030-05-07','a','b',5,'routing',30,150,'complete')`, fx.ID, second)
	e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": second, "month": "2030-05"})
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["office"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/approve", fx.Tokens["office"], nil)
	// Only signed statements reach payroll.
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})

	e.expect(t, 403, "GET", "/api/v1/travel-statements/export.csv?month=2030-05", fx.Tokens["teamlead"], nil)
	e.expect(t, 403, "GET", "/api/v1/travel-statements/export.csv?month=2030-05", fx.Tokens["field"], nil)
	if got := e.raw("GET", "/api/v1/travel-statements/export.csv", fx.Tokens["office"]).Code; got != 400 {
		t.Fatalf("missing month: status %d, want 400", got)
	}
	rec := e.raw("GET", "/api/v1/travel-statements/export.csv?month=2030-05", fx.Tokens["office"])
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(rec.Body.String(), "\ufeff")), "\n")
	if rec.Code != 200 || len(lines) != 2 {
		t.Fatalf("payroll export: %d %q", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(lines[0], "Mitarbeiter;Kostenstelle;Zeitraum;Kilometer;Kilometersatz;Betrag;Freigabedatum") ||
		!strings.HasPrefix(lines[1], "Erika Muster;Team A;01.05.2030-31.05.2030;10;0,30 EUR;3,00 EUR;") {
		t.Fatalf("payroll rows: %q", lines)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='travel_statement' AND action='export'`, fx.ID); n != "1" {
		t.Errorf("audit entries for payroll export: %s, want 1", n)
	}
}

// Story: fahrtkosten: Unbefugter Zugriff
func TestFieldStaffCannotOpenAColleaguesTravelCosts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, "2030-05-06", "Büro", "Karl Kunde", 4.2, 126)
	colleague := e.addEmployee(t, fx.ID, "Team A")
	trip := e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km,
			distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,'2030-05-07','Büro','Erika Muster',5,'routing',30,150,'complete') RETURNING id::text`, fx.ID, colleague)
	statement := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": colleague, "month": "2030-05"})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+statement+"/submit", fx.Tokens["office"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+statement+"/approve", fx.Tokens["office"], nil)
	field := fx.Tokens["field"]

	// Opening a colleague's trip or statement is refused.
	e.expect(t, 403, "GET", "/api/v1/trips/"+trip+"/corrections", field, nil)
	for _, path := range []string{"/export.pdf", "/export.csv"} {
		if got := e.raw("GET", "/api/v1/travel-statements/"+statement+path, field).Code; got != 403 {
			t.Fatalf("GET statement%s as a colleague: status %d, want 403", path, got)
		}
	}
	e.expect(t, 403, "POST", "/api/v1/travel-statements/"+statement+"/approve", field, nil)

	// The lists never carry a colleague's rows, not even when the trips are asked for by name.
	trips := e.expect(t, 200, "GET", "/api/v1/trips?month=2030-05&employeeId="+colleague, field, nil)["items"].([]any)
	if len(trips) != 1 || trips[0].(map[string]any)["employeeId"] != fx.EmployeeID {
		t.Fatalf("trips filtered by the colleague = %v, want only the caller's own", trips)
	}
	if statements := e.expect(t, 200, "GET", "/api/v1/travel-statements", field, nil)["items"].([]any); len(statements) != 0 {
		t.Fatalf("statements of the caller = %v, want none: the only one belongs to the colleague", statements)
	}
}
