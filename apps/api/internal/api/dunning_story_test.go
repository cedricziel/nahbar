package api

import (
	"strings"
	"testing"
	"time"
)

// Story: mahnwesen: Inhalt
func TestDunningLetterNamesEveryDetailOfTheClaim(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE tenants SET street='Hauptstr. 1', zip='40213', city='Düsseldorf' WHERE id=$1`, fx.ID)
	id := e.overdueInvoice(t, fx, "issued", 128000, 20)
	e.exec(t, `UPDATE invoices SET issued_at='2026-02-03 12:00:00+00', due_date='2026-02-17' WHERE id=$1`, id)
	number := e.scalar(t, `SELECT number FROM invoices WHERE id=$1`, id)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})

	_, body := e.letter(office, id, 1)
	sent := time.Now()
	for what, want := range map[string]string{
		"letterhead":       "Hauptstr. 1",
		"invoice number":   number,
		"invoice date":     "vom 03.02.2026",
		"original due":     "17.02.2026",
		"invoice amount":   "1.280,00",
		"open amount":      "1.280,00",
		"bank":             "Commerzbank Köln",
		"footer":           "Amtsgericht Düsseldorf HRB 12345",
		"dunning date":     sent.Format("02.01.2006"),
		"payment deadline": "bis zum " + sent.AddDate(0, 0, 7).Format("02.01.2006"),
	} {
		if !strings.Contains(body, want) {
			t.Errorf("letter lacks the %s %q", what, want)
		}
	}
}

// Story: mahnwesen: Pflegekasse
func TestDunningPublicPayerPaysNoFeesEvenWithTenantFees(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE tenants SET dunning_fee1_cents=250, dunning_fee2_cents=750, dunning_fee3_cents=1250 WHERE id=$1`, fx.ID)
	for _, payerType := range []string{"pflegekasse", "social_welfare"} {
		id := e.invoiceForPayer(t, fx, payerType)
		for level := range 3 {
			item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
			if item["publicPayer"] != true || item["nextFeeCents"] != 0.0 {
				t.Fatalf("%s before level %d: %v", payerType, level+1, item)
			}
			entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
			if entry["feeCents"] != 0.0 {
				t.Fatalf("%s level %d: fee %v", payerType, level+1, entry["feeCents"])
			}
		}
		if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item["feesCents"] != 0.0 {
			t.Fatalf("%s: fees %v", payerType, item["feesCents"])
		}
	}
}

// Story: mahnwesen: Private Versicherung
func TestDunningPrivatePayerPaysTheTenantFees(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE tenants SET dunning_fee1_cents=250, dunning_fee2_cents=750, dunning_fee3_cents=1250 WHERE id=$1`, fx.ID)
	for _, payerType := range []string{"private_insurance", "self_payer"} {
		id := e.invoiceForPayer(t, fx, payerType)
		if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item["publicPayer"] != false {
			t.Fatalf("%s listed as public payer: %v", payerType, item)
		}
		for level, want := range []float64{250, 750, 1250} {
			entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
			if entry["feeCents"] != want {
				t.Fatalf("%s level %d: fee %v, want %v", payerType, level+1, entry["feeCents"], want)
			}
		}
	}
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)
	if entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0}); entry["feeCents"] != 250.0 {
		t.Fatalf("invoice without payer: fee %v", entry["feeCents"])
	}
}
