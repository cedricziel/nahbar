package api

import "testing"

// Story: zahlungseingang: Buchungen abrufen
func TestBookingsListPaymentAndCutWithTheirDetails(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 39300, 5)
	e.book(t, 201, office, id, payment(35000, "2026-11-10"))
	e.book(t, 201, office, id, map[string]any{"kind": "cut", "amountCents": 4300, "date": "2026-11-11", "reason": "Leistung nicht anerkannt"})

	bookings := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["payments"].([]any)
	if len(bookings) != 2 {
		t.Fatalf("bookings = %v", bookings)
	}
	byKind := map[string]map[string]any{}
	for _, raw := range bookings {
		b := raw.(map[string]any)
		byKind[b["kind"].(string)] = b
	}
	pay, cut := byKind["payment"], byKind["cut"]
	if pay["amountCents"] != 35000.0 || pay["date"] != "2026-11-10" || pay["method"] != "ueberweisung" || pay["reference"] != "RE-Test" {
		t.Fatalf("payment = %v", pay)
	}
	if cut["amountCents"] != 4300.0 || cut["date"] != "2026-11-11" || cut["reason"] != "Leistung nicht anerkannt" {
		t.Fatalf("cut = %v", cut)
	}
}
