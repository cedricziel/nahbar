package api

import (
	"strings"
	"testing"
	"time"
)

func (e *itEnv) book(t *testing.T, want int, token, invoiceID string, body map[string]any) map[string]any {
	t.Helper()
	return e.expect(t, want, "POST", "/api/v1/invoices/"+invoiceID+"/payments", token, body)
}

func payment(cents int, date string) map[string]any {
	return map[string]any{"kind": "payment", "amountCents": cents, "date": date, "method": "ueberweisung", "reference": "RE-Test"}
}

// Story: zahlungseingang: Teilzahlung
// Story: zahlungseingang: Ausgleich durch zweite Zahlung
// Story: zahlungseingang: Überzahlung
func TestPartialPaymentsSettleTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 39300, 5)

	inv := e.book(t, 201, office, id, payment(20000, "2026-11-10"))
	if inv["status"] != "issued" || inv["paymentState"] != "partial" || inv["paidCents"] != 20000.0 || inv["openCents"] != 19300.0 {
		t.Fatalf("after the first payment: %v", inv)
	}
	if out := e.book(t, 422, office, id, payment(20000, "2026-11-20")); out["message"] == nil {
		t.Fatalf("overpayment needs a German message: %v", out)
	}
	inv = e.book(t, 201, office, id, payment(19300, "2026-11-20"))
	if inv["status"] != "paid" || inv["paymentState"] != "paid" || inv["openCents"] != 0.0 {
		t.Fatalf("after settling: %v", inv)
	}
	if paidAt, _ := inv["paidAt"].(string); !strings.HasPrefix(paidAt, "2026-11-20") {
		t.Fatalf("paidAt = %v, want the date of the settling payment", inv["paidAt"])
	}
	detail := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)
	payments := detail["payments"].([]any)
	if len(payments) != 2 {
		t.Fatalf("payments = %v", payments)
	}
	first := payments[0].(map[string]any)
	if first["kind"] != "payment" || first["date"] != "2026-11-10" || first["method"] != "ueberweisung" || first["reference"] != "RE-Test" {
		t.Fatalf("first payment = %v", first)
	}
	if e.book(t, 409, office, id, payment(100, "2026-11-21"))["message"] == nil {
		t.Fatal("booking on a paid invoice needs a German message")
	}
}

// Story: zahlungseingang: Kasse kürzt
// Story: zahlungseingang: Kürzung ohne Grund
func TestCutSettlesTheRestAndNeedsAReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 39300, 5)
	e.book(t, 201, office, id, payment(35000, "2026-11-10"))

	cut := map[string]any{"kind": "cut", "amountCents": 4300, "date": "2026-11-10"}
	if out := e.book(t, 400, office, id, cut); out["message"] == nil {
		t.Fatalf("a cut without reason needs a German message: %v", out)
	}
	cut["reason"] = "Leistung nicht anerkannt"
	inv := e.book(t, 201, office, id, cut)
	if inv["status"] != "paid" || inv["paidCents"] != 35000.0 || inv["cutCents"] != 4300.0 || inv["openCents"] != 0.0 {
		t.Fatalf("after the cut: %v", inv)
	}
}

// Story: zahlungseingang: Falsche Zahlung löschen
func TestDeletingAPaymentReopensTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 5)
	inv := e.book(t, 201, office, id, payment(10000, "2026-11-10"))
	if inv["status"] != "paid" {
		t.Fatalf("not paid: %v", inv)
	}
	paymentID := e.scalar(t, `SELECT id::text FROM invoice_payments WHERE invoice_id=$1`, id)
	e.expect(t, 403, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, fx.Tokens["field"], nil)
	inv = e.expect(t, 200, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, office, nil)
	if inv["status"] != "issued" || inv["paymentState"] != "open" || inv["openCents"] != 10000.0 || inv["paidAt"] != nil {
		t.Fatalf("after deleting: %v", inv)
	}
	e.expect(t, 404, "DELETE", "/api/v1/invoices/"+id+"/payments/"+paymentID, office, nil)
}

func TestPaymentsAreRefusedWhereNothingIsOwed(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	issued := e.overdueInvoice(t, fx, "issued", 10000, 5)
	for name, body := range map[string]map[string]any{
		"zero amount":  payment(0, "2026-11-10"),
		"no date":      {"kind": "payment", "amountCents": 100},
		"unknown kind": {"kind": "gift", "amountCents": 100, "date": "2026-11-10"},
		"bad method":   {"kind": "payment", "amountCents": 100, "date": "2026-11-10", "method": "crypto"},
	} {
		if out := e.book(t, 400, office, issued, body); out["message"] == nil {
			t.Errorf("%s: no German message: %v", name, out)
		}
	}
	for _, status := range []string{"draft", "cancelled"} {
		id := e.overdueInvoice(t, fx, status, 10000, 5)
		e.book(t, 409, office, id, payment(100, "2026-11-10"))
	}
	credit := e.overdueInvoice(t, fx, "issued", -10000, 5)
	e.book(t, 409, office, credit, payment(100, "2026-11-10"))

	e.book(t, 403, fx.Tokens["field"], issued, payment(100, "2026-11-10"))
	foreign := e.newTenant(t)
	e.book(t, 404, foreign.Tokens["office"], issued, payment(100, "2026-11-10"))
}

// Story: zahlungseingang: Restbetrag nach Teilzahlung
func TestPayRecordsTheOpenAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 39300, 5)
	e.book(t, 201, office, id, payment(20000, "2026-11-10"))

	inv := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/pay", office, map[string]any{"paidAt": "2026-11-12T10:00:00Z"})
	if inv["status"] != "paid" || inv["paidCents"] != 39300.0 {
		t.Fatalf("after pay: %v", inv)
	}
	if got := e.scalar(t, `SELECT amount_cents::text || ' ' || method || ' ' || paid_on::text FROM invoice_payments
		WHERE invoice_id=$1 ORDER BY created_at DESC LIMIT 1`, id); got != "19300 sonstige 2026-11-12" {
		t.Fatalf("recorded rest = %q", got)
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/pay", office, nil)
	if n := e.scalar(t, `SELECT count(*)::text FROM invoice_payments WHERE invoice_id=$1`, id); n != "2" {
		t.Fatalf("paying a paid invoice again booked something: %s payments", n)
	}
}

// Story: mahnwesen: Teilzahlung
// Story: mahnwesen: Mahnung nach Teilzahlung
// Story: mahnwesen: Ausgleich durch Kürzung
func TestDunningUsesTheOpenAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 39300, 20)
	e.book(t, 201, office, id, payment(20000, "2026-11-10"))

	item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
	if item == nil || item["totalCents"] != 39300.0 || item["paidCents"] != 20000.0 || item["openCents"] != 19300.0 {
		t.Fatalf("dunning item = %v", item)
	}
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
	_, body := e.letter(office, id, 1)
	for _, want := range []string{"Bereits gezahlt", "200,00", "193,00"} {
		if !strings.Contains(body, want) {
			t.Errorf("letter is missing %q\n%s", want, body)
		}
	}

	e.book(t, 201, office, id, map[string]any{"kind": "cut", "amountCents": 19300, "date": "2026-11-11", "reason": "Kürzung"})
	if dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id) != nil {
		t.Fatal("a settled invoice must leave the dunning list")
	}
}

// Story: budgetkonto: Kasse kürzt
func TestCutsReduceTheBudgetUse(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.billMonth(t, fx, fx.ClientID, time.Date(2026, 3, 3, 9, 0, 0, 0, time.UTC), 13100)
	id := e.scalar(t, `SELECT id::text FROM invoices WHERE client_id=$1 AND status='issued'`, fx.ClientID)

	e.book(t, 201, office, id, map[string]any{"kind": "cut", "amountCents": 4000, "date": "2026-04-10", "reason": "Kürzung"})
	if mar := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 2); mar["billedCents"] != 9100.0 {
		t.Fatalf("march use after the cut = %v", mar["billedCents"])
	}
}

func TestClientSeesPaymentsOfOwnInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.overdueInvoice(t, fx, "issued", 10000, 5)
	e.book(t, 201, fx.Tokens["office"], id, payment(4000, "2026-11-10"))
	inv := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, fx.Tokens["client"], nil)
	if inv["openCents"] != 6000.0 || len(inv["payments"].([]any)) != 1 {
		t.Fatalf("client view = %v", inv)
	}
	e.book(t, 403, fx.Tokens["client"], id, payment(100, "2026-11-10"))
}
