package api

import (
	"strings"
	"testing"
	"time"
)

// The billing of the change anfahrtspauschale-abweichend: for the days of an
// agreement the amount of the client replaces the catalogue price of the
// add-on, on the invoice, in the budget and on the proofs.

const (
	catalogLine = "Anfahrtspauschale"
	agreedLine  = "Anfahrtspauschale (abweichende Vereinbarung)"
)

// householdFx is a tenant whose service "Einzelbetreuung" names the
// "Anfahrtspauschale" of 5,00 € as its add-on, with Herr Meier (fx.ClientID)
// and Frau Meier, who share a household.
type householdFx struct {
	tenantFx
	flat, herr, frau string
}

func (e *itEnv) newHousehold(t *testing.T) householdFx {
	t.Helper()
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	flat := e.expect(t, 201, "POST", "/api/v1/service-types", fx.Tokens["office"], flatServiceBody("AP", catalogLine, 500))["id"].(string)
	e.withAddon(t, fx, flat)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	frau := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, frau)
	return householdFx{fx, flat, fx.ClientID, frau}
}

func (e *itEnv) agree(t *testing.T, h householdFx, cents int, from, to, note string) map[string]any {
	t.Helper()
	return e.expect(t, 201, "POST", addonPricePath(h.herr), h.Tokens["office"], addonPriceBody(h.flat, cents, from, to, note))
}

// visitsOn gives the client one completed hour on each of the days of the month.
func (e *itEnv) visitsOn(t *testing.T, h householdFx, client string, month time.Month, days ...int) {
	t.Helper()
	for _, day := range days {
		e.addVisit(t, h.tenantFx, client, "completed", time.Date(2026, month, day, 9, 0, 0, 0, time.UTC), 60)
	}
}

// bill generates the invoice of the month of the client.
func (e *itEnv) bill(t *testing.T, h householdFx, client string, month time.Month) map[string]any {
	t.Helper()
	first := time.Date(2026, month, 1, 0, 0, 0, 0, time.UTC)
	return e.expect(t, 201, "POST", "/api/v1/invoices/generate", h.Tokens["office"],
		map[string]string{"clientId": client, "periodStart": first.Format(dayLayout), "periodEnd": first.AddDate(0, 1, -1).Format(dayLayout)})
}

// Story: anfahrtspauschale: Zweiter Kunde im Haushalt zahlt den vereinbarten Betrag
func TestTheSecondClientOfAHouseholdPaysTheAgreedAmount(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-01", "", "gleicher Haushalt wie Frau Meier")
	e.visitsOn(t, h, h.frau, time.March, 3, 10, 17, 24)
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 17, 24)

	frau, herr := e.bill(t, h, h.frau, time.March), e.bill(t, h, h.herr, time.March)

	wantFlat(t, frau, 1, catalogLine, 4, 500, 2000)
	wantFlat(t, herr, 1, agreedLine, 4, 250, 1000)
	if frau["totalCents"] != 14000.0 || herr["totalCents"] != 13000.0 || len(herr["lines"].([]any)) != 2 {
		t.Fatalf("totals %v and %v, want 140,00 € for Frau Meier and 130,00 € for Herrn Meier", frau["totalCents"], herr["totalCents"])
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE invoice_id=$1 AND addon_cents=250`, herr["id"]); got != "4" {
		t.Fatalf("%s visits froze the agreed 2,50 €, want 4", got)
	}
}

// Story: anfahrtspauschale: Vereinbarung über 0,00 € ohne Position
func TestAnAgreementOfZeroBillsNoAddonAndCountsNothing(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 0, "2026-03-01", "", "")
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 17, 24)
	if got := e.pendingOf(t, h.tenantFx); got != 12000 {
		t.Fatalf("pending = %v cents, want the four hours without any add-on", got)
	}

	invoice := e.bill(t, h, h.herr, time.March)

	lines := invoice["lines"].([]any)
	if len(lines) != 1 || invoice["totalCents"] != 12000.0 || strings.Contains(lines[0].(map[string]any)["description"].(string), catalogLine) {
		t.Fatalf("invoice = %v, want the hours alone and no line for the add-on", invoice)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE invoice_id=$1 AND addon_cents=0`, invoice["id"]); got != "4" {
		t.Fatalf("%s visits froze an add-on of 0,00 €, want 4", got)
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+invoice["id"].(string)+"/issue", h.Tokens["office"], nil)
	text := e.pdfText(t, "/api/v1/invoices/"+invoice["id"].(string)+"/proof.pdf", h.Tokens["office"])
	if strings.Contains(text, "Anfahrt") {
		t.Errorf("the proof of an agreement of 0,00 € mentions an Anfahrt\n%s", text)
	}
}

// Story: anfahrtspauschale: Vereinbarung ab Monatsmitte
func TestAnAgreementFromTheMiddleOfTheMonthSplitsTheAddon(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-15", "", "")
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 16, 24)

	invoice := e.bill(t, h, h.herr, time.March)

	wantFlat(t, invoice, 1, catalogLine, 2, 500, 1000)
	wantFlat(t, invoice, 2, agreedLine, 2, 250, 500)
	if invoice["totalCents"] != 12000.0+1500.0 {
		t.Fatalf("total = %v, want the hours and 15,00 € of add-on", invoice["totalCents"])
	}
}

// Story: anfahrtspauschale: Vereinbarung endet
func TestAnEndedAgreementLeavesTheCatalogPriceAgain(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-01", "2026-03-31", "")
	e.visitsOn(t, h, h.herr, time.March, 31)
	e.visitsOn(t, h, h.herr, time.April, 1, 14)

	march, april := e.bill(t, h, h.herr, time.March), e.bill(t, h, h.herr, time.April)

	wantFlat(t, march, 1, agreedLine, 1, 250, 250)
	wantFlat(t, april, 1, catalogLine, 2, 500, 1000)
	if len(april["lines"].([]any)) != 2 {
		t.Fatalf("april = %v, want no line of the ended agreement", april)
	}
}

// Story: anfahrtspauschale: Katalogpreis ändert die Vereinbarung nicht
func TestACatalogPriceChangeLeavesTheAgreementAlone(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-01", "", "")
	changed := flatServiceBody("AP", catalogLine, 600)
	changed["validFrom"] = "2026-04-01"
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+h.flat, h.Tokens["office"], changed)
	e.visitsOn(t, h, h.herr, time.April, 7, 21)
	e.visitsOn(t, h, h.frau, time.April, 7, 21)

	herr, frau := e.bill(t, h, h.herr, time.April), e.bill(t, h, h.frau, time.April)

	wantFlat(t, herr, 1, agreedLine, 2, 250, 500)
	wantFlat(t, frau, 1, catalogLine, 2, 600, 1200)
}

// Story: anfahrtspauschale: Vereinbarung bei Doppelbesetzung und Ausfall
func TestAnAgreementAppliesPerCarerAndToAnOutage(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-01", "", "")
	e.addPair(t, h.tenantFx, h.herr, time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC), 60)
	e.outageOnAt(t, h.tenantFx, h.herr, time.Date(2026, 3, 17, 14, 0, 0, 0, time.UTC))

	invoice := e.bill(t, h, h.herr, time.March)
	outage := e.generateInvoiceAs(t, h.tenantFx, 201, map[string]any{
		"clientId": h.herr, "periodStart": "2026-03-17", "periodEnd": "2026-03-17", "outagesOnly": true})

	wantFlat(t, invoice, 1, agreedLine, 2, 250, 500)
	if len(invoice["lines"].([]any)) != 2 {
		t.Fatalf("march = %v, want the pair's hours and two agreed add-ons", invoice)
	}
	wantFlat(t, outage, 0, agreedLine, 1, 250, 250)
	if outage["totalCents"] != 1750.0 {
		t.Fatalf("outage invoice = %v, want the outage's 30 minutes and one agreed add-on", outage)
	}
}

// Story: anfahrtspauschale: Ausgestellte Rechnung bleibt
func TestAnIssuedInvoiceKeepsItsAddonWhenAnAgreementFollows(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 17, 24)
	invoice := e.bill(t, h, h.herr, time.March)
	id := invoice["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", h.Tokens["office"], map[string]any{"overrideBudget": true, "overrideReason": "Test"})

	e.agree(t, h, 250, "2026-03-01", "", "")

	kept := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, h.Tokens["office"], nil)
	wantFlat(t, kept, 1, catalogLine, 4, 500, 2000)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/cancel", h.Tokens["office"], map[string]string{"reason": "Vereinbarung vergessen"})
	again := e.bill(t, h, h.herr, time.March)
	wantFlat(t, again, 1, agreedLine, 4, 250, 1000)
}

// Story: anfahrtspauschale: Budget zählt den vereinbarten Betrag
func TestTheBudgetCountsTheAgreedAmount(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.exec(t, `UPDATE clients SET start_date='2026-03-01' WHERE id=$1`, h.herr)
	e.agree(t, h, 250, "2026-03-01", "", "")
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 17, 24)
	if got := e.pendingOf(t, h.tenantFx); got != 13000 {
		t.Fatalf("pending = %v cents, want four hours and four agreed add-ons: 130,00 €", got)
	}
	invoice := e.bill(t, h, h.herr, time.March)

	issued := e.expect(t, 200, "POST", "/api/v1/invoices/"+invoice["id"].(string)+"/issue", h.Tokens["office"], nil)

	if issued["status"] != "issued" || issued["totalCents"] != 13000.0 {
		t.Fatalf("issued = %v, want 130,00 € to fit the 131,00 € of March without a split", issued)
	}
	march := month(e.budgetAccount(t, h.tenantFx, h.herr, 2026), 2)
	if march["billedCents"] != 13000.0 || march["availableCents"] != 100.0 {
		t.Fatalf("march = %v, want 130,00 € used and 1,00 € available", march)
	}
}

// Story: anfahrtspauschale: Vereinbarung im PDF und im Leistungsnachweis
func TestTheAgreementShowsInTheInvoicePDFAndTheProof(t *testing.T) {
	e := newEnv(t)
	h := e.newHousehold(t)
	e.agree(t, h, 250, "2026-03-01", "", "")
	e.visitsOn(t, h, h.herr, time.March, 3, 10, 17, 24)
	e.visitsOn(t, h, h.frau, time.March, 5)
	invoice := e.bill(t, h, h.herr, time.March)
	id := invoice["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", h.Tokens["office"], nil)

	pdf := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", h.Tokens["office"])), " ")
	proof := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", h.Tokens["office"])), " ")

	for _, want := range []string{agreedLine, "4 Einsätze", "2,50 € / Einsatz", "10,00"} {
		if !strings.Contains(pdf, want) {
			t.Errorf("invoice PDF lacks %q\n%s", want, pdf)
		}
	}
	for _, want := range []string{"Anfahrt 1 1 1 1 4", "Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz"} {
		if !strings.Contains(proof, want) {
			t.Errorf("proof lacks %q\n%s", want, proof)
		}
	}
	month := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/clients/"+h.herr+"/proof.pdf?month=2026-03", h.Tokens["office"])), " ")
	if !strings.Contains(month, "Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz") {
		t.Errorf("the proof of the month lacks the note\n%s", month)
	}
	other := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/clients/"+h.frau+"/proof.pdf?month=2026-03", h.Tokens["office"])), " ")
	if strings.Contains(other, "abweichend vereinbart") {
		t.Errorf("the proof of another client carries the note\n%s", other)
	}
}
