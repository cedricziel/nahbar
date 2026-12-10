package api

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

func carryoverBooking(date string) map[string]any {
	return map[string]any{"kind": "carryover", "date": date}
}

func (e *itEnv) openCarryovers(t *testing.T, token, clientID string) []any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/clients/"+clientID+"/carryovers", token, nil)["items"].([]any)
}

// carryOver pays part of an invoice over 262,00 EUR and carries the rest over.
func (e *itEnv) carryOver(t *testing.T, fx tenantFx) (invoiceID, paymentID string) {
	t.Helper()
	invoiceID = e.overdueInvoice(t, fx, "issued", 26200, 5)
	e.book(t, 201, fx.Tokens["office"], invoiceID, payment(20000, "2026-11-10"))
	out := e.book(t, 201, fx.Tokens["office"], invoiceID, carryoverBooking("2026-11-12"))
	for _, raw := range out["payments"].([]any) {
		if p := raw.(map[string]any); p["kind"] == "carryover" {
			paymentID = p["id"].(string)
		}
	}
	if paymentID == "" {
		t.Fatalf("no carry-over booking on the invoice: %v", out)
	}
	return invoiceID, paymentID
}

// carryLine puts the carry-over on a draft invoice the way invoice generation does.
func (e *itEnv) carryLine(t *testing.T, fx tenantFx, status, paymentID string, cents int) string {
	t.Helper()
	draft := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,'2027-01-01','2027-01-31',$3,$4,$4) RETURNING id::text`, fx.ID, fx.ClientID, status, cents)
	e.exec(t, `INSERT INTO invoice_lines (tenant_id, invoice_id, description, quantity_minutes, unit_price_cents, amount_cents, line_no, carryover, carryover_payment_id)
		VALUES ($1,$2,'Übertrag aus Rechnung X',0,0,$3,1,true,$4)`, fx.ID, draft, cents, paymentID)
	return draft
}

// Story: rechnungsuebertrag: Teilzahlung und Übertrag
func TestCarryOverClosesTheRestOfTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	id, _ := e.carryOver(t, fx)

	inv := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)
	if inv["status"] != "paid" || inv["paymentState"] != "carried" || inv["openCents"] != 0.0 || inv["carriedCents"] != 6200.0 {
		t.Errorf("invoice after the carry-over: status %v state %v open %v carried %v",
			inv["status"], inv["paymentState"], inv["openCents"], inv["carriedCents"])
	}
	open := e.openCarryovers(t, office, fx.ClientID)
	if len(open) != 1 {
		t.Fatalf("open carry-overs %v, want one", open)
	}
	if item := open[0].(map[string]any); item["amountCents"] != 6200.0 || item["invoiceId"] != id {
		t.Errorf("open carry-over %v, want 6200 cents from the invoice", item)
	}
	if list := e.expect(t, 200, "GET", "/api/v1/dunning", office, nil); dunningItem(list, id) != nil {
		t.Error("a carried invoice is on the dunning list")
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='carryover'`, fx.ID, id); got != "1" {
		t.Errorf("%s audit entries for the carry-over, want 1", got)
	}
}

func TestCarryOverTakesOnlyTheWholeOpenAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 5)

	body := carryoverBooking("2026-11-12")
	body["amountCents"] = 100
	if out := e.book(t, 422, office, id, body); out["message"] == nil {
		t.Errorf("a partial carry-over needs a German message: %v", out)
	}
	body["amountCents"] = 26200
	e.book(t, 201, office, id, body)
	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 1 {
		t.Errorf("%d open carry-overs, want 1", n)
	}
}

// Story: rechnungsuebertrag: Bezahlte Rechnung übertragen
func TestPaidInvoiceCannotBeCarriedOver(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 26200, 5)
	e.book(t, 201, office, id, payment(26200, "2026-11-10"))

	if out := e.book(t, 409, office, id, carryoverBooking("2026-11-12")); out["message"] == nil {
		t.Errorf("refusal needs a German message: %v", out)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM invoice_payments WHERE tenant_id=$1 AND invoice_id=$2 AND kind='carryover'`, fx.ID, id); got != "0" {
		t.Errorf("%s carry-over bookings after the refusal, want 0", got)
	}
}

// Story: rechnungsuebertrag: Übertrag vor dem Ausstellen zurücknehmen
func TestCarryOverIsTakenBackWhileTheFollowUpIsADraft(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id, paymentID := e.carryOver(t, fx)
	draft := e.carryLine(t, fx, "draft", paymentID, 6200)

	inv := e.expect(t, 200, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, office, nil)
	if inv["status"] != "issued" || inv["openCents"] != 6200.0 {
		t.Errorf("old invoice after taking the carry-over back: status %v open %v, want issued with 6200 open", inv["status"], inv["openCents"])
	}
	next := e.expect(t, 200, "GET", "/api/v1/invoices/"+draft, office, nil)
	if lines, _ := next["lines"].([]any); len(lines) != 0 || next["totalCents"] != 0.0 {
		t.Errorf("draft keeps the carry-over: lines %v total %v", next["lines"], next["totalCents"])
	}
	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 0 {
		t.Errorf("%d open carry-overs after taking it back, want 0", n)
	}
}

// Story: rechnungsuebertrag: Übertrag nach dem Ausstellen
func TestCarryOverStaysOnceTheFollowUpIsIssued(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id, paymentID := e.carryOver(t, fx)
	e.carryLine(t, fx, "issued", paymentID, 6200)

	if out := e.expect(t, 409, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, office, nil); out["message"] == nil {
		t.Errorf("refusal needs a German message: %v", out)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["paymentState"]; got != "carried" {
		t.Errorf("old invoice state %v after the refused delete, want carried", got)
	}
}

func TestCarryOverOfACancelledFollowUpIsOpenAgainAndRemovable(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id, paymentID := e.carryOver(t, fx)
	e.carryLine(t, fx, "cancelled", paymentID, 6200)

	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 1 {
		t.Fatalf("%d open carry-overs after the follow-up was cancelled, want 1", n)
	}
	inv := e.expect(t, 200, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, office, nil)
	if inv["status"] != "issued" || inv["openCents"] != 6200.0 {
		t.Errorf("old invoice after taking the carry-over back: status %v open %v", inv["status"], inv["openCents"])
	}
}

// Story: rechnungsuebertrag: Storno der alten Rechnung
func TestInvoiceWithACarryOverCannotBeCancelled(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, _ := e.carryOver(t, fx)

	out := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/cancel", fx.Tokens["office"], map[string]any{"reason": "Irrtum"})
	if msg, _ := out["message"].(string); !strings.Contains(msg, "Übertrag") {
		t.Errorf("message %q, want the hint to take the carry-over back first", msg)
	}
	if got := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, id); got != "paid" {
		t.Errorf("status %s after the refused cancel, want paid", got)
	}
}

func (e *itEnv) datevText(t *testing.T, token string) string {
	t.Helper()
	rec := e.raw("GET", marchExport+"datev", token)
	if rec.Code != 200 {
		t.Fatalf("DATEV export: status %d: %s", rec.Code, rec.Body.String())
	}
	text, err := charmap.Windows1252.NewDecoder().Bytes(rec.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func carryoverLines(inv map[string]any) []map[string]any {
	var out []map[string]any
	for _, raw := range inv["lines"].([]any) {
		if l := raw.(map[string]any); strings.HasPrefix(l["description"].(string), "Übertrag aus Rechnung") {
			out = append(out, l)
		}
	}
	return out
}

// privateCarryover carries 62,00 EUR of a private client's invoice over.
func (e *itEnv) privateCarryover(t *testing.T, fx tenantFx) (number string) {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, fx.ClientID)
	id, _ := e.carryOver(t, fx)
	return e.scalar(t, `SELECT number FROM invoices WHERE id=$1`, id)
}

// Story: rechnungsuebertrag: Übertrag in der Januarrechnung
func TestNextInvoiceCarriesTheRestOver(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	number := e.privateCarryover(t, fx)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billable?clientId="+fx.ClientID+"&periodStart=2026-03-01&periodEnd=2026-03-31", office, nil)
	if preview["totalCents"] != 9200.0 {
		t.Errorf("preview total %v, want the visit plus the carry-over (9200)", preview["totalCents"])
	}
	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	lines := carryoverLines(inv)
	if len(lines) != 1 || lines[0]["description"] != "Übertrag aus Rechnung "+number || lines[0]["amountCents"] != 6200.0 {
		t.Fatalf("carry-over lines %v, want one over 62,00 EUR from %s", lines, number)
	}
	if inv["totalCents"] != 9200.0 {
		t.Errorf("total %v, want 9200", inv["totalCents"])
	}
	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 0 {
		t.Errorf("%d carry-overs still open while the draft carries them, want 0", n)
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+inv["id"].(string)+"/issue", office, nil)
	text := e.pdfText(t, "/api/v1/invoices/"+inv["id"].(string)+"/pdf", office)
	if !strings.Contains(text, "Übertrag aus Rechnung "+number) {
		t.Errorf("invoice PDF lacks the carry-over line\n%s", text)
	}
}

// Story: rechnungsuebertrag: Storno der Folgerechnung
func TestCancellingTheFollowUpGivesTheCarryOverBack(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.privateCarryover(t, fx)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	first := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+first+"/issue", office, nil)

	e.expect(t, 201, "POST", "/api/v1/invoices/"+first+"/cancel", office, map[string]any{"reason": "falscher Monat"})
	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 1 {
		t.Fatalf("%d open carry-overs after the cancel, want 1", n)
	}
	second := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if lines := carryoverLines(second); len(lines) != 1 || lines[0]["amountCents"] != 6200.0 {
		t.Errorf("carry-over lines of the new invoice %v, want exactly one over 62,00 EUR", lines)
	}
}

// Story: rechnungsuebertrag: Anderer Empfänger
func TestCarryOverStaysOffTheInvoiceToAnotherRecipient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.privateCarryover(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='assignment', payer_id=$2 WHERE id=$1`, fx.ClientID, fx.PayerID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if lines := carryoverLines(inv); len(lines) != 0 {
		t.Errorf("the invoice to the Pflegekasse carries %v, want no carry-over", lines)
	}
	if inv["totalCents"] != 3000.0 {
		t.Errorf("total %v, want 3000", inv["totalCents"])
	}
	if n := len(e.openCarryovers(t, office, fx.ClientID)); n != 1 {
		t.Errorf("%d open carry-overs, want the private one to stay open", n)
	}
}

// Story: rechnungsuebertrag: Budget bleibt unberührt
func TestCarryOverLineDoesNotUseTheBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	id, _ := e.carryOver(t, fx)
	e.exec(t, `UPDATE invoices SET payer_id=$2 WHERE id=$1`, id, fx.PayerID)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC), 60)

	january := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-01-01", "periodEnd": "2026-01-31"})
	if len(carryoverLines(january)) != 1 || january["totalCents"] != 9200.0 {
		t.Fatalf("January invoice: %v lines, total %v, want the carry-over and 9200", january["lines"], january["totalCents"])
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+january["id"].(string)+"/issue", office, nil)

	if jan := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 0); jan["billedCents"] != 3000.0 {
		t.Errorf("January billed %v, want only the visits (3000)", jan["billedCents"])
	}
}

// Story: rechnungsuebertrag: Buchhaltungsexport ohne doppelten Erlös
func TestAccountingExportBooksRevenueWithoutTheCarryOver(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.privateCarryover(t, fx)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	e.exec(t, `UPDATE invoices SET issued_at='2026-03-20 10:00+01' WHERE id=$1`, id)
	number := e.scalar(t, `SELECT number FROM invoices WHERE id=$1`, id)

	var posting string
	for _, line := range strings.Split(e.datevText(t, office), "\n") {
		if strings.Contains(line, `"`+number+`"`) {
			posting = line
		}
	}
	if !strings.HasPrefix(posting, `30,00;"S"`) {
		t.Errorf("posting for %s = %q, want revenue 30,00 without the carry-over of 62,00", number, posting)
	}
}
