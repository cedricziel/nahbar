package api

import (
	"strings"
	"testing"
	"time"
)

// addFlatVisit inserts a completed visit of a flat service at its price.
func (e *itEnv) addFlatVisit(t *testing.T, fx tenantFx, flatID string, start time.Time, minutes, cents int) string {
	t.Helper()
	id := e.addVisit(t, fx, fx.ClientID, "completed", start, minutes)
	e.exec(t, `UPDATE visits SET service_type_id=$2, price_cents=$3 WHERE id=$1`, id, flatID, cents)
	return id
}

// billMarch generates the March invoice of the tenant's client.
func (e *itEnv) billMarch(t *testing.T, fx tenantFx) map[string]any {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(fx.ClientID))
}

// wantFlat checks a flat line: its description, count, unit price and amount in cents.
func wantFlat(t *testing.T, invoice map[string]any, index int, description string, quantity, unit, amount float64) {
	t.Helper()
	lines, _ := invoice["lines"].([]any)
	if index >= len(lines) {
		t.Fatalf("invoice %v has no line %d", invoice, index+1)
	}
	line := lines[index].(map[string]any)
	if line["description"] != description || line["quantity"] != quantity || line["quantityMinutes"] != 0.0 ||
		line["unitPriceCents"] != unit || line["amountCents"] != amount {
		t.Fatalf("line %d = %v, want %s: %v x %v = %v cents and no minutes", index+1, line, description, quantity, unit, amount)
	}
}

// Story: anfahrtspauschale: Pauschale unabhängig von der Dauer
func TestFlatServiceBillsEachVisitOnceWhateverItsDuration(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	e.addFlatVisit(t, fx, flat, march, 45, 500)
	e.addFlatVisit(t, fx, flat, march.AddDate(0, 0, 1), 180, 500)

	invoice := e.billMarch(t, fx)

	if invoice["totalCents"] != 1000.0 || len(invoice["lines"].([]any)) != 1 {
		t.Fatalf("invoice = %v, want one line worth 10,00 €", invoice)
	}
	wantFlat(t, invoice, 0, "Anfahrtspauschale AP", 2, 500, 1000)
	if got := e.scalar(t, `SELECT quantity::text FROM invoice_lines WHERE invoice_id=$1`, invoice["id"]); got != "2" {
		t.Fatalf("stored quantity = %s, want 2", got)
	}
}

// Story: anfahrtspauschale: Anfahrtspauschale zu jedem Einsatz
func TestAddonIsBilledOncePerVisitOfTheMainService(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	for i := 0; i < 4; i++ {
		e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, i*7), 90)
	}

	invoice := e.billMarch(t, fx)

	lines := invoice["lines"].([]any)
	if invoice["totalCents"] != 20000.0 || len(lines) != 2 {
		t.Fatalf("invoice = %v, want two lines worth 200,00 €", invoice)
	}
	if first := lines[0].(map[string]any); first["description"] != "Einzelbetreuung" || first["quantityMinutes"] != 360.0 || first["amountCents"] != 18000.0 {
		t.Fatalf("first line = %v, want 6:00 hours worth 180,00 €", first)
	}
	wantFlat(t, invoice, 1, "Anfahrtspauschale AP", 4, 500, 2000)
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE invoice_id=$1 AND addon_cents=500`, invoice["id"]); got != "4" {
		t.Fatalf("%s visits froze their add-on of 5,00 €, want 4", got)
	}
}

// Story: anfahrtspauschale: Doppelbesetzung mit einer Pauschale
func TestDoubleStaffedVisitTriggersTheAddonPerCarer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addPair(t, fx, fx.ClientID, time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC), 60)

	invoice := e.billMarch(t, fx)

	lines := invoice["lines"].([]any)
	if invoice["totalCents"] != 7000.0 || len(lines) != 2 {
		t.Fatalf("invoice = %v, want two carers' hour and one add-on per carer worth 70,00 €", invoice)
	}
	if main := lines[0].(map[string]any); main["description"] != "Einzelbetreuung, 2 Kräfte" || main["quantityMinutes"] != 120.0 {
		t.Fatalf("main line = %v, want the two carers' time", main)
	}
	wantFlat(t, invoice, 1, "Anfahrtspauschale AP", 2, 500, 1000)
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE invoice_id=$1 AND addon_cents=500`, invoice["id"]); got != "2" {
		t.Fatalf("%s visits froze their add-on of 5,00 €, want both carers' visits", got)
	}
}

// Story: anfahrtspauschale: Ausfall ohne Pauschale
func TestAnOutageTriggersTheAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, client)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	start := yesterdayAt(14, 0)
	e.outageOn(t, fx, client, start)
	d := start.Format(dayLayout)

	invoice := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d, "outagesOnly": true})

	if got := lineTexts(invoice); len(got) != 2 || invoice["totalCents"] != 2000.0 {
		t.Fatalf("lines %v total %v, want the outage planned for half an hour and the add-on", got, invoice["totalCents"])
	}
	wantFlat(t, invoice, 0, "Anfahrtspauschale AP", 1, 500, 500)
}

// The add-on of an outage belongs to the private outage invoice: it leaves the
// Entlastungsbetrag alone, before and after the invoice, and a cancelled double
// staffing owes it for each planned carer.
func TestAnOutageAddonLeavesTheBudgetAlone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	start := yesterdayAt(14, 0)
	first := e.outageOn(t, fx, fx.ClientID, start)
	second := e.outageOn(t, fx, fx.ClientID, start)
	e.exec(t, `UPDATE visits SET staffing_pair_key=gen_random_uuid() WHERE id=$1`, first)
	e.exec(t, `UPDATE visits SET staffing_pair_key=(SELECT staffing_pair_key FROM visits WHERE id=$1) WHERE id=$2`, first, second)
	if got := e.pendingOf(t, fx); got != 0 {
		t.Fatalf("pending = %v cents before the invoice, want the outages to count for nothing", got)
	}

	d := start.Format(dayLayout)
	invoice := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": fx.ClientID, "periodStart": d, "periodEnd": d, "outagesOnly": true})
	e.expect(t, 200, "POST", "/api/v1/invoices/"+invoice["id"].(string)+"/issue", fx.Tokens["office"], nil)

	if invoice["totalCents"] != 4000.0 || invoice["payerId"] != "" {
		t.Fatalf("invoice = %v, want two outages of half an hour and two add-ons worth 40,00 € without a payer", invoice)
	}
	wantFlat(t, invoice, 0, "Anfahrtspauschale AP", 2, 500, 1000)
	if got := e.pendingOf(t, fx); got != 0 {
		t.Fatalf("pending = %v cents after the invoice, want the outages to count for nothing", got)
	}
	account := e.budgetAccount(t, fx, fx.ClientID, start.Year())
	if got := month(account, int(start.Month())-1)["billedCents"]; got != 0.0 {
		t.Fatalf("billed = %v, want the private outage invoice to use no Entlastungsbetrag", got)
	}
}

// Story: anfahrtspauschale: Preisänderung im Monat
func TestAddonIsBilledAtThePriceOfTheVisitDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	e.withAddon(t, fx, flat)
	changed := flatServiceBody("AP", "Anfahrtspauschale AP", 600)
	changed["validFrom"] = "2026-03-15"
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+flat, fx.Tokens["office"], changed)
	for _, day := range []int{3, 10, 16, 24} {
		e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, day, 9, 0, 0, 0, time.UTC), 60)
	}

	invoice := e.billMarch(t, fx)

	if invoice["totalCents"] != 12000.0+2200.0 || len(invoice["lines"].([]any)) != 3 {
		t.Fatalf("invoice = %v, want the hours worth 120,00 € and two add-on lines worth 22,00 €", invoice)
	}
	wantFlat(t, invoice, 1, "Anfahrtspauschale AP", 2, 500, 1000)
	wantFlat(t, invoice, 2, "Anfahrtspauschale AP", 2, 600, 1200)
}

// Story: anfahrtspauschale: Storno gibt die Pauschale frei
func TestCancellingAnInvoiceReleasesTheAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 60)
	first := e.billMarch(t, fx)
	id := first["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], map[string]any{"overrideBudget": true, "overrideReason": "Test"})

	credit := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/cancel", fx.Tokens["office"], map[string]string{"reason": "Preis falsch"})

	creditLines := credit["lines"].([]any)
	if credit["totalCents"] != -7000.0 || creditLines[1].(map[string]any)["quantity"] != -2.0 {
		t.Fatalf("credit note = %v, want the add-on line reversed with its count", credit)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND (invoice_id IS NOT NULL OR addon_cents IS NOT NULL)`, fx.ClientID); got != "0" {
		t.Fatalf("%s visits stay bound or keep their add-on after the cancellation, want 0", got)
	}
	second := e.billMarch(t, fx)
	if second["totalCents"] != 7000.0 {
		t.Fatalf("new invoice = %v, want the same 70,00 € with the add-on twice and nothing billed double", second)
	}
	wantFlat(t, second, 1, "Anfahrtspauschale AP", 2, 500, 1000)
}

// Story: anfahrtspauschale: Fahrten ohne Pauschale
func TestTripsNeverBecomeAnAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addFlatService(t, fx, "AP", 500)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addTrip(t, fx, "2026-03-02", "Büro", "Karl Kunde", 4.2, 126)
	e.addTrip(t, fx, "2026-03-02", "Karl Kunde", "Büro", 4.2, 126)

	invoice := e.billMarch(t, fx)

	if lines := invoice["lines"].([]any); len(lines) != 1 || invoice["totalCents"] != 3000.0 {
		t.Fatalf("invoice = %v, want only the visit's hour: trips are no add-on", invoice)
	}
}

// An invoice made before the add-on was named stays as it is, and its visits
// carry no add-on.
func TestInvoiceBeforeTheAddonStaysUnchanged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	before := e.billMarch(t, fx)

	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))

	after := e.expect(t, 200, "GET", "/api/v1/invoices/"+before["id"].(string), fx.Tokens["office"], nil)
	if after["totalCents"] != 3000.0 || len(after["lines"].([]any)) != 1 {
		t.Fatalf("invoice = %v, want the invoice from before the add-on unchanged", after)
	}
	if got := e.scalar(t, `SELECT COALESCE(addon_cents::text, '-') FROM visits WHERE invoice_id=$1`, before["id"]); got != "-" {
		t.Fatalf("visit add-on = %s, want none", got)
	}
}

// Story: anfahrtspauschale: Pauschale im Rechnungs-PDF
func TestInvoicePDFShowsTheCountOfAFlatLine(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	for i := 0; i < 4; i++ {
		e.addFlatVisit(t, fx, flat, march.AddDate(0, 0, i), 30+i*20, 500)
	}
	invoice := e.billMarch(t, fx)

	text := e.pdfText(t, "/api/v1/invoices/"+invoice["id"].(string)+"/pdf", fx.Tokens["office"])

	for _, want := range []string{"Anfahrtspauschale AP", "4 Einsätze", "5,00 € / Einsatz", "20,00"} {
		if !strings.Contains(text, want) {
			t.Errorf("invoice PDF lacks %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "Std.") {
		t.Errorf("invoice PDF shows hours for the flat line\n%s", text)
	}
}
