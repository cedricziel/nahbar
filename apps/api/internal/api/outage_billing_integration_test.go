package api

import (
	"fmt"
	"testing"
	"time"
)

// outageOn is a planned visit of the client that the client cancelled on its
// own day, so it is an outage.
func (e *itEnv) outageOn(t *testing.T, fx tenantFx, client string, start time.Time) string {
	t.Helper()
	return e.outageOnAt(t, fx, client, start)
}

// outageOnAt is outageOn for any day, also one that lies in the past.
func (e *itEnv) outageOnAt(t *testing.T, fx tenantFx, client string, start time.Time) string {
	t.Helper()
	return e.outageOfMinutes(t, fx, client, start, 30)
}

// outageOfMinutes is an outage of a visit planned for the given length.
func (e *itEnv) outageOfMinutes(t *testing.T, fx tenantFx, client string, start time.Time, minutes int) string {
	t.Helper()
	visit := e.addVisit(t, fx, client, "planned", start, minutes)
	e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, signature_data='' WHERE id=$1`, visit)
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", fx.Tokens["office"],
		cancelBody("client", "Arzttermin", start.Add(-90*time.Minute)))
	return visit
}

func (e *itEnv) generateInvoiceAs(t *testing.T, fx tenantFx, status int, body map[string]any) map[string]any {
	t.Helper()
	return e.expect(t, status, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], body)
}

func lineTexts(invoice map[string]any) []string {
	var out []string
	for _, l := range invoice["lines"].([]any) {
		line := l.(map[string]any)
		out = append(out, fmt.Sprintf("%v/%v", line["description"], line["quantityMinutes"]))
	}
	return out
}

// Story: rechnungsstellung: Rechnung an Selbstzahler
func TestAnOutageIsItsOwnLineOnThePrivateInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, client)
	start := yesterdayAt(10, 0)
	e.addVisit(t, fx, client, "completed", start, 60)
	e.outageOn(t, fx, client, yesterdayAt(14, 0))
	d := start.Format(dayLayout)

	invoice := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d})

	want := []string{"Einzelbetreuung/60", "Ausfall am " + start.Format("02.01.2006") + " (30 Minuten)/30"}
	got := lineTexts(invoice)
	if len(got) != 2 || got[1] != want[1] || invoice["payerId"] != "" {
		t.Fatalf("lines %v, payer %v, want %v on a private invoice", got, invoice["payerId"], want)
	}
	if invoice["totalCents"] != 4500.0 {
		t.Fatalf("total %v, want the hour and the half hour of the outage", invoice["totalCents"])
	}
}

// Story: einsatzkorrekturen: Ausfall steht in der Rechnung
func TestAnOutageBillsItsPlannedDurationInStartedQuarterHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, client)
	start := yesterdayAt(14, 0)
	e.outageOfMinutes(t, fx, client, start, 50)
	d := start.Format(dayLayout)

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billable?clientId="+client+"&periodStart="+d+"&periodEnd="+d, fx.Tokens["office"], nil)
	invoice := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d})

	want := "Ausfall am " + start.Format("02.01.2006") + " (60 Minuten)/60"
	if got := lineTexts(invoice); len(got) != 1 || got[0] != want || invoice["totalCents"] != 3000.0 {
		t.Fatalf("lines %v total %v, want %q for 50 planned minutes", got, invoice["totalCents"], want)
	}
	if lines := preview["lines"].([]any); len(lines) != 1 || lines[0].(map[string]any)["quantityMinutes"] != 60.0 {
		t.Fatalf("preview %v, want the outage with 60 minutes", preview)
	}
}

// Story: rechnungsstellung: Rechnung an Pflegekasse
// Story: einsatzkorrekturen: Ausfall geht an den Kunden und nicht an den Kostenträger
func TestAnOutageOfAnAssignmentClientGoesToTheClientNotToThePayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	start := yesterdayAt(10, 0)
	d := start.Format(dayLayout)
	e.addVisit(t, fx, client, "completed", start, 60)
	outage := e.outageOn(t, fx, client, yesterdayAt(14, 0))

	payerInvoice := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d})
	if payerInvoice["payerId"] != fx.PayerID || len(lineTexts(payerInvoice)) != 1 {
		t.Fatalf("payer invoice: %v, want the completed visit only", payerInvoice)
	}
	if got := e.scalar(t, `SELECT coalesce(invoice_id::text,'-') FROM visits WHERE id=$1`, outage); got != "-" {
		t.Fatalf("the outage was linked to the payer invoice %s", got)
	}

	e.generateInvoiceAs(t, fx, 400, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d})
	private := e.generateInvoiceAs(t, fx, 201, map[string]any{"clientId": client, "periodStart": d, "periodEnd": d, "outagesOnly": true})
	if private["payerId"] != "" || len(lineTexts(private)) != 1 || private["totalCents"] != 1500.0 {
		t.Fatalf("private invoice: %v, want the outage alone and no payer", private)
	}
	if got := e.scalar(t, `SELECT invoice_id::text FROM visits WHERE id=$1`, outage); got != private["id"] {
		t.Fatalf("the outage belongs to invoice %s, want %v", got, private["id"])
	}
}

// Story: einsatzkorrekturen: Ausfall mindert den Entlastungsbetrag nicht
func TestAnOutageUsesNoEntlastungsbetrag(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	e.outageOn(t, fx, client, yesterdayAt(14, 0))

	got := e.expect(t, 200, "GET", "/api/v1/clients/"+client, fx.Tokens["office"], nil)["budget"].(map[string]any)

	if got["pendingCents"] != 0.0 {
		t.Fatalf("budget: %v, want an outage to count for nothing", got)
	}
}

func TestTheBillingRunBillsAnOutageOfAnAssignmentClientPrivately(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := e.addClient(t, fx)
	e.exec(t, `UPDATE tenants SET account_holder='Dienst', iban='DE02120300000000202051' WHERE id=$1`, fx.ID)
	e.outageOn(t, fx, client, yesterdayAt(14, 0))
	month := yesterdayAt(14, 0).Format("2006-01")

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billing-run?month="+month, fx.Tokens["office"], nil)

	groups := preview["groups"].([]any)
	if len(groups) != 1 || groups[0].(map[string]any)["payerKey"] != "private" {
		t.Fatalf("preview groups: %v, want the outage under the self-payers", groups)
	}
	run := e.expect(t, 200, "POST", "/api/v1/invoices/billing-run", fx.Tokens["office"],
		map[string]any{"month": month, "clientIds": []string{client}})
	items := run["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["outages"] != true || items[0].(map[string]any)["totalCents"] != 1500.0 {
		t.Fatalf("run: %v, want one private invoice of the outage", run)
	}
}

// Story: einsatzkorrekturen: Monat mit nur einem Ausfall braucht die Unterschrift
func TestAMonthWithOnlyAnOutageNeedsTheClientsSignatureBeforeItLocks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	teamlead := fx.Tokens["teamlead"]
	outage := e.outageOnAt(t, fx, fx.ClientID, month.AddDate(0, 0, 4).Add(9*time.Hour))
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, outage)
	body := map[string]any{"month": monthKey(month)}

	if got := e.careProof(t, teamlead, fx.ClientID, month); got["visitCount"] != 1.0 || got["status"] != "offen" {
		t.Fatalf("proof of a month with an outage: %v, want it counted and open", got)
	}
	if refused := e.expect(t, 409, "POST", "/api/v1/care-proofs/release", teamlead, body); refused["reason"] != "month_open" {
		t.Fatalf("release without the client's signature: %v", refused)
	}

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/care-proof/signature", fx.Tokens["client"],
		map[string]any{"month": monthKey(month), "signatureData": testSignature})
	if released := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", teamlead, body); released["lockedCount"] != 1.0 {
		t.Fatalf("release after the signature: %v", released)
	}
}
