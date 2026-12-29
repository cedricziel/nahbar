package api

import (
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

const april30 = "2027-04-30"

// runningVisit is a visit of the fixture's carer that started on the day.
func (e *itEnv) runningVisit(t *testing.T, fx tenantFx, day string) string {
	t.Helper()
	id := e.plannedVisit(t, fx, fx.ClientID, day+"T08:00:00Z")
	e.exec(t, `UPDATE visits SET status='in_progress', actual_start=planned_start WHERE id=$1`, id)
	return id
}

func shopping(km float64, companyCar bool) map[string]any {
	return map[string]any{"distanceKm": km, "companyCar": companyCar}
}

func (e *itEnv) shop(t *testing.T, fx tenantFx, visit string, km float64, companyCar bool) map[string]any {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/visits/"+visit+"/shopping-trips", fx.Tokens["field"], shopping(km, companyCar))
}

func (e *itEnv) statement(t *testing.T, fx tenantFx, month string) map[string]any {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": fx.EmployeeID, "month": month})
}

func (e *itEnv) signStatement(t *testing.T, fx tenantFx, id string) {
	t.Helper()
	path := "/api/v1/travel-statements/" + id
	e.expect(t, 200, "POST", path+"/submit", fx.Tokens["field"], nil)
	e.expect(t, 200, "POST", path+"/approve", fx.Tokens["office"], nil)
	e.expect(t, 200, "POST", path+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})
}

func (e *itEnv) shoppingCount(t *testing.T, visit string) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM trips WHERE visit_id=$1 AND kind='shopping'`, visit)
}

func (e *itEnv) reviewedVisit(t *testing.T, fx tenantFx, day string) map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/visit-review?date="+day, fx.Tokens["teamlead"], nil)
	return out["items"].([]any)[0].(map[string]any)
}

// Story: einkaufsfahrten: Petra trägt eine Einkaufsfahrt ein
// Story: einkaufsfahrten: Zwei Fahrten an einem Einsatz
func TestShoppingTripStandsOnTheVisitAndInTheDayReview(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.runningVisit(t, fx, april30)

	own := e.shop(t, fx, visit, 6.4, false)
	if own["kind"] != "shopping" || own["visitId"] != visit || own["distanceKm"] != 6.4 || own["tripDate"] != april30 ||
		own["amountCents"] != 192.0 || own["fromLabel"] != "Einkaufsfahrt" {
		t.Fatalf("trip in the own car: %v", own)
	}
	company := e.shop(t, fx, visit, 3.1, true)
	if company["companyCar"] != true || company["amountCents"] != 0.0 {
		t.Fatalf("trip in the company car: %v", company)
	}

	item := e.reviewedVisit(t, fx, april30)
	trips := item["shoppingTrips"].([]any)
	if len(trips) != 2 || trips[0].(map[string]any)["distanceKm"] != 6.4 || trips[1].(map[string]any)["companyCar"] != true {
		t.Fatalf("day review shows %v", trips)
	}
	if item["km"] != nil {
		t.Errorf("shopping trips count as the way to the client: km=%v", item["km"])
	}
	if located := e.scalar(t, `SELECT count(*)::text FROM trips WHERE visit_id=$1
		AND (from_lat IS NOT NULL OR from_lng IS NOT NULL OR to_lat IS NOT NULL OR to_lng IS NOT NULL)`, visit); located != "0" {
		t.Errorf("%s shopping trips carry a position", located)
	}
}

// Story: einkaufsfahrten: Ungültige Kilometer
func TestShoppingTripRefusesInvalidInput(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.runningVisit(t, fx, april30)
	for name, body := range map[string]map[string]any{
		"zero": shopping(0, false), "negative": shopping(-3, false), "rounds to zero": shopping(0.04, false),
		"too long": shopping(300.1, false), "missing": {"companyCar": false},
	} {
		out := e.expect(t, 422, "POST", "/api/v1/visits/"+visit+"/shopping-trips", fx.Tokens["field"], body)
		if text, _ := out["messages"].(map[string]any)["distanceKm"].(string); !strings.Contains(text, "Kilometer") {
			t.Errorf("%s: %v does not name the field in German", name, out)
		}
	}
	e.expect(t, 422, "POST", "/api/v1/visits/"+visit+"/shopping-trips", fx.Tokens["field"], map[string]any{"distanceKm": 4})
	if n := e.shoppingCount(t, visit); n != "0" {
		t.Fatalf("%s invalid trips were stored", n)
	}
	e.shop(t, fx, visit, 300, false)
}

// Story: einkaufsfahrten: Einkaufsfahrt ohne Netz
func TestResentShoppingTripIsStoredOnce(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.runningVisit(t, fx, april30)
	path := "/api/v1/visits/" + visit + "/shopping-trips"
	status, first, _ := e.keyed(t, path, fx.Tokens["field"], "trip-1", shopping(6.4, false))
	if status != 201 {
		t.Fatalf("first: %d %v", status, first)
	}
	// The office may review the visit before the lost answer is asked for again.
	e.exec(t, `UPDATE visits SET status='completed', actual_end=planned_end, reviewed_at=now() WHERE id=$1`, visit)
	status, again, _ := e.keyed(t, path, fx.Tokens["field"], "trip-1", shopping(6.4, false))
	if status != 201 || again["id"] != first["id"] {
		t.Fatalf("retry: %d %v, want the first answer", status, again)
	}
	if n := e.shoppingCount(t, visit); n != "1" {
		t.Fatalf("visit has %s shopping trips, want 1", n)
	}
}

// Story: einkaufsfahrten: Einsatz schon geprüft
// Story: einkaufsfahrten: Fremder Einsatz
func TestShoppingTripIsRefusedByVisitStateAndCaller(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	visitIn := func(set string) string {
		id := e.runningVisit(t, fx, april30)
		e.exec(t, `UPDATE visits SET `+set+` WHERE id=$1`, id)
		return id
	}
	colleague := e.addEmployee(t, fx.ID, "Team A")
	cases := []struct {
		name, visit, token, reason string
		status                     int
	}{
		{"planned", visitIn("status='planned'"), fx.Tokens["field"], "not_started", 409},
		{"cancelled", visitIn("status='cancelled'"), fx.Tokens["field"], "cancelled", 409},
		{"reviewed", visitIn("status='completed', reviewed_at=now()"), fx.Tokens["field"], "reviewed", 409},
		{"unpublished", visitIn("published_at=NULL"), fx.Tokens["field"], "", 404},
		{"handed over", visitIn("employee_id='" + colleague + "', original_employee_id='" + fx.EmployeeID + "'"), fx.Tokens["field"], "reassigned", 409},
		{"of a colleague", visitIn("employee_id='" + colleague + "'"), fx.Tokens["field"], "", 403},
		{"office", visitIn("notes=''"), fx.Tokens["office"], "", 403},
		{"team lead", visitIn("notes=''"), fx.Tokens["teamlead"], "", 403},
		{"client", visitIn("notes=''"), fx.Tokens["client"], "", 403},
		{"other tenant", visitIn("notes=''"), other.Tokens["field"], "", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := e.expect(t, c.status, "POST", "/api/v1/visits/"+c.visit+"/shopping-trips", c.token, shopping(5, false))
			if reason, _ := out["reason"].(string); reason != c.reason {
				t.Errorf("reason %q, want %q", reason, c.reason)
			}
			if c.status == 409 && out["message"] == nil {
				t.Errorf("no German message: %v", out)
			}
			if n := e.shoppingCount(t, c.visit); n != "0" {
				t.Errorf("%s trips stored", n)
			}
		})
	}
	completed := visitIn("status='completed'")
	e.shop(t, fx, completed, 5, false)
	reader := e.withRole(t, fx, "field", "nur-lesen", "fahrten.lesen:own")
	e.expect(t, 403, "POST", "/api/v1/visits/"+completed+"/shopping-trips", reader, shopping(5, false))
}

func TestShoppingTripKeepsTheTripChain(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE tenants SET office_lat=51.20, office_lng=6.75 WHERE id=$1`, fx.ID)
	e.exec(t, `UPDATE employees SET home_lat=51.21, home_lng=6.76 WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE clients SET lat=51.23, lng=6.79 WHERE id=$1`, fx.ClientID)
	chain := func() string {
		return e.scalar(t, `SELECT string_agg(concat_ws('|', leg, from_label, to_label, distance_km, amount_cents), ';' ORDER BY leg)
			FROM trips WHERE tenant_id=$1 AND kind='travel'`, fx.ID)
	}
	run := func(day string, shop bool) string {
		visit := e.plannedVisit(t, fx, fx.ClientID, day+"T08:00:00Z")
		path := "/api/v1/visits/" + visit
		e.expect(t, 200, "POST", path+"/checkin", fx.Tokens["field"], map[string]any{"timestamp": day + "T08:00:00Z"})
		if shop {
			e.shop(t, fx, visit, 6.4, false)
		}
		e.expect(t, 200, "POST", path+"/checkout", fx.Tokens["field"], map[string]any{"timestamp": day + "T09:00:00Z"})
		if shop && e.shoppingCount(t, visit) != "1" {
			t.Fatal("the check-out dropped the shopping trip")
		}
		legs := chain()
		e.exec(t, `DELETE FROM trips WHERE tenant_id=$1`, fx.ID)
		return legs
	}
	plain, shopped := run(april30, false), run("2027-04-29", true)
	if plain == "" || plain != shopped {
		t.Fatalf("trip chain with a shopping trip %q, without %q", shopped, plain)
	}
}

// Story: einkaufsfahrten: Einkaufsfahrt in der Monatsabrechnung
// Story: einkaufsfahrten: Dienstwagen
func TestShoppingTripRunsThroughTheMonthlyStatement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, april30, "Büro", "Karl Kunde", 4, 120)
	e.addTrip(t, fx, april30, "Karl Kunde", "Büro", 4, 120)
	visit := e.runningVisit(t, fx, april30)
	e.shop(t, fx, visit, 10, false)
	e.shop(t, fx, visit, 7.5, true)

	st := e.statement(t, fx, "2027-04")
	id := st["id"].(string)
	if st["totalKm"] != 25.5 || st["totalCents"] != 540.0 || st["supplement"] != false {
		t.Fatalf("statement: %v", st)
	}
	// A new rate must not start paying for the company car.
	e.shop(t, fx, visit, 1, true)
	e.expect(t, 201, "POST", "/api/v1/mileage-rates", fx.Tokens["office"], map[string]any{"validFrom": "2027-05-01", "rateCents": 35})
	e.signStatement(t, fx, id)

	path := "/api/v1/travel-statements/" + id
	csv := e.raw("GET", path+"/export.csv", fx.Tokens["office"]).Body.String()
	for _, want := range []string{"30.04.2027;Einkaufsfahrt;Karl Kunde;10;3,00 EUR",
		"30.04.2027;Einkaufsfahrt (Dienstwagen);Karl Kunde;7,5;0,00 EUR", "0,30 EUR;5,40 EUR"} {
		if !strings.Contains(csv, want) {
			t.Errorf("csv is missing %q\n%s", want, csv)
		}
	}
	text := pdftest.Text(e.raw("GET", path+"/export.pdf", fx.Tokens["office"]).Body.Bytes())
	for _, want := range []string{"Einkaufsfahrt", "Einkaufsfahrt (Dienstwagen)", "10,0", "3,00", "7,5", "0,00", "0,30"} {
		if !strings.Contains(text, want) {
			t.Errorf("pdf is missing %q\n%s", want, text)
		}
	}
	payroll := e.raw("GET", "/api/v1/travel-statements/export.csv?month=2027-04", fx.Tokens["office"]).Body.String()
	if !strings.Contains(payroll, "26,5;0,30 EUR;5,40 EUR") {
		t.Errorf("payroll export: %s", payroll)
	}
}

func TestRepricingSkipsTheCompanyCar(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.runningVisit(t, fx, april30)
	e.shop(t, fx, visit, 10, false)
	e.shop(t, fx, visit, 10, true)
	e.expect(t, 201, "POST", "/api/v1/mileage-rates", fx.Tokens["office"], map[string]any{"validFrom": "2027-04-01", "rateCents": 35})
	if got := e.scalar(t, `SELECT string_agg(amount_cents::text, ',' ORDER BY company_car) FROM trips WHERE visit_id=$1`, visit); got != "350,0" {
		t.Fatalf("amounts after the new rate: %s, want 350,0", got)
	}
}

// Story: einkaufsfahrten: Fahrt bei offenem Entwurf
func TestShoppingTripJoinsTheOpenStatement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, april30, "Büro", "Karl Kunde", 4, 120)
	visit := e.runningVisit(t, fx, april30)
	id := e.statement(t, fx, "2027-04")["id"].(string)
	total := func() string {
		return e.scalar(t, `SELECT total_km || '/' || total_cents FROM travel_statements WHERE id=$1`, id)
	}
	if trip := e.shop(t, fx, visit, 10, false); trip["statementId"] != id || total() != "14.0/420" {
		t.Fatalf("draft: trip on %v, total %s", trip["statementId"], total())
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["field"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/reject", fx.Tokens["office"], map[string]any{"reason": "Fahrt fehlt"})
	if e.shop(t, fx, visit, 1, false); total() != "15.0/450" {
		t.Fatalf("rejected statement: total %s", total())
	}
}

// Story: einkaufsfahrten: Fahrt nach der Unterschrift
func TestLateShoppingTripGoesIntoASupplement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addTrip(t, fx, april30, "Büro", "Karl Kunde", 4, 120)
	visit := e.runningVisit(t, fx, april30)
	first := e.statement(t, fx, "2027-04")["id"].(string)
	e.signStatement(t, fx, first)
	generate := map[string]any{"employeeId": fx.EmployeeID, "month": "2027-04"}
	e.expect(t, 409, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"], generate)

	const content = `SELECT row_to_json(ts)::text || (SELECT json_agg(t ORDER BY id)::text FROM trips t WHERE statement_id=ts.id)
		FROM travel_statements ts WHERE id=$1`
	signed := e.scalar(t, content, first)
	if trip := e.shop(t, fx, visit, 10, false); trip["statementId"] != "" {
		t.Fatalf("late trip went into statement %v", trip["statementId"])
	}
	late := e.statement(t, fx, "2027-04")
	if late["supplement"] != true || late["totalKm"] != 10.0 || late["totalCents"] != 300.0 {
		t.Fatalf("supplement: %v", late)
	}
	e.signStatement(t, fx, late["id"].(string))
	if now := e.scalar(t, content, first); now != signed {
		t.Fatalf("the signed statement changed\nbefore %s\nafter  %s", signed, now)
	}

	payroll := e.raw("GET", "/api/v1/travel-statements/export.csv?month=2027-04", fx.Tokens["office"]).Body.String()
	for _, want := range []string{"01.04.2027-30.04.2027;4;0,30 EUR;1,20 EUR", "01.04.2027-30.04.2027 (Nachtrag);10;0,30 EUR;3,00 EUR"} {
		if !strings.Contains(payroll, want) {
			t.Errorf("payroll export is missing %q\n%s", want, payroll)
		}
	}
	if text := pdftest.Text(e.raw("GET", "/api/v1/travel-statements/"+late["id"].(string)+"/export.pdf", fx.Tokens["field"]).Body.Bytes()); !strings.Contains(text, "(Nachtrag)") {
		t.Errorf("pdf does not name the supplement\n%s", text)
	}
	held := e.scalar(t, `SELECT count(*)::text FROM trips WHERE statement_id=$1`, late["id"])
	if held != "1" {
		t.Errorf("supplement holds %s trips, want only the late one", held)
	}
}

func TestStatementOfCompanyCarTripsNamesNoRate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.shop(t, fx, e.runningVisit(t, fx, april30), 10, true)
	id := e.statement(t, fx, "2027-04")["id"].(string)
	e.signStatement(t, fx, id)
	for _, path := range []string{"/api/v1/travel-statements/" + id + "/export.csv", "/api/v1/travel-statements/export.csv?month=2027-04"} {
		if csv := e.raw("GET", path, fx.Tokens["office"]).Body.String(); !strings.Contains(csv, ";10;–;0,00 EUR") {
			t.Errorf("%s: %s", path, csv)
		}
	}
}

// Story: einkaufsfahrten: Doppelt erfasste Fahrt verwerfen
func TestOfficeCorrectsAndDiscardsShoppingTrips(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.runningVisit(t, fx, april30)
	kept, double := e.shop(t, fx, visit, 6.4, false)["id"].(string), e.shop(t, fx, visit, 6.4, false)["id"].(string)
	id := e.statement(t, fx, "2027-04")["id"].(string)
	lead := fx.Tokens["teamlead"]

	e.expect(t, 400, "POST", "/api/v1/trips/"+kept+"/correct", lead, map[string]any{"distanceKm": 0, "reason": "x"})
	e.expect(t, 400, "POST", "/api/v1/trips/"+kept+"/correct", lead, map[string]any{"distanceKm": 301, "reason": "x"})
	e.expect(t, 200, "POST", "/api/v1/trips/"+kept+"/correct", lead, map[string]any{"distanceKm": 5, "reason": "Tippfehler"})
	e.expect(t, 400, "POST", "/api/v1/trips/"+double+"/discard", lead, map[string]any{})
	e.expect(t, 403, "POST", "/api/v1/trips/"+double+"/discard", fx.Tokens["field"], map[string]any{"reason": "x"})
	e.expect(t, 200, "POST", "/api/v1/trips/"+double+"/discard", lead, map[string]any{"reason": "doppelt erfasst"})

	if trips := e.reviewedVisit(t, fx, april30)["shoppingTrips"].([]any); len(trips) != 1 {
		t.Errorf("day review shows %v", trips)
	}
	if total := e.scalar(t, `SELECT total_km || '/' || total_cents FROM travel_statements WHERE id=$1`, id); total != "5.0/150" {
		t.Errorf("statement total %s", total)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log a JOIN users u ON u.id=a.user_id
		WHERE a.entity_id=$1 AND a.action='discard' AND u.role='teamlead' AND a.after->>'reason'='doppelt erfasst'`, double); n != "1" {
		t.Errorf("%s audit entries for the discard", n)
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["field"], nil)
	e.expect(t, 409, "POST", "/api/v1/trips/"+kept+"/discard", lead, map[string]any{"reason": "zu spät"})
}

// Story: einkaufsfahrten: Rechnung nach einer Einkaufsfahrt
func TestShoppingTripCostsTheClientNothing(t *testing.T) {
	e := newEnv(t)
	bill := func(shop bool) (proof, invoice string, cents, billed any) {
		fx := e.newTenant(t)
		e.setBankDetails(t, fx.ID)
		visit := e.runningVisit(t, fx, "2026-03-02")
		if shop {
			e.shop(t, fx, visit, 47.3, false)
			e.shop(t, fx, visit, 58.9, true)
		}
		e.exec(t, `UPDATE visits SET status='completed', actual_end=planned_end, signature_data=$2 WHERE id=$1`, visit, testSignature)
		office := fx.Tokens["office"]
		inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
		id := inv["id"].(string)
		if lines := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["lines"].([]any); len(lines) != 1 {
			t.Fatalf("invoice lines: %v", lines)
		}
		e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
		return e.pdfText(t, "/api/v1/clients/"+fx.ClientID+"/proof.pdf?month=2026-03", office),
			e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office), inv["totalCents"], e.budgetAccount(t, fx, fx.ClientID, 2026)["billedCents"]
	}
	proof, invoice, cents, billed := bill(true)
	_, _, plainCents, plainBilled := bill(false)
	if cents != plainCents || billed != plainBilled || billed != cents {
		t.Errorf("with a shopping trip: invoice %v, budget %v; without: %v, %v", cents, billed, plainCents, plainBilled)
	}
	for name, text := range map[string]string{"proof": proof, "invoice": invoice} {
		for _, unwanted := range []string{"47,3", "58,9", "Einkaufsfahrt", "Kilometer", " km"} {
			if strings.Contains(text, unwanted) {
				t.Errorf("%s names %q\n%s", name, unwanted, text)
			}
		}
	}
}
