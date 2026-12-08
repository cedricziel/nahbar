package api

import (
	"strings"
	"testing"
)

const demoIBAN = "DE89370400440532013000"

func billingBody() map[string]any {
	return map[string]any{
		"taxId": "106/5817/3901", "ikNumber": "510321234",
		"accountHolder": "Nahbar Betreuung GmbH", "iban": "DE89 3704 0044 0532 0130 00",
		"bic": "COBADEFFXXX", "bankName": "Commerzbank Köln",
		"invoiceFooter": "Geschäftsführung: Erika Muster · Amtsgericht Düsseldorf HRB 12345",
	}
}

// Story: rechnungsstellung: Gültige Bankverbindung speichern
func TestOfficeUpdatesBillingDetails(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	got := e.expect(t, 200, "PUT", "/api/v1/tenant", fx.Tokens["office"], billingBody())
	if got["iban"] != demoIBAN {
		t.Errorf("iban is stored without spaces, got %v", got["iban"])
	}
	read := e.expect(t, 200, "GET", "/api/v1/tenant", fx.Tokens["office"], nil)
	for field, want := range map[string]string{
		"accountHolder": "Nahbar Betreuung GmbH", "iban": demoIBAN, "bic": "COBADEFFXXX",
		"bankName": "Commerzbank Köln", "taxId": "106/5817/3901", "ikNumber": "510321234",
		"invoiceFooter": "Geschäftsführung: Erika Muster · Amtsgericht Düsseldorf HRB 12345",
	} {
		if read[field] != want {
			t.Errorf("GET /tenant %s = %v, want %q", field, read[field], want)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='tenant'`, fx.ID); n != "1" {
		t.Errorf("expected one audit entry, got %s", n)
	}
}

// Story: rechnungsstellung: Änderung ohne Büro-Rolle
func TestOnlyOfficeMayWriteBillingDetails(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"pdl", "teamlead", "field", "client"} {
		e.expect(t, 403, "PUT", "/api/v1/tenant", fx.Tokens[role], billingBody())
	}
	e.expect(t, 401, "PUT", "/api/v1/tenant", "", billingBody())
	if iban := e.scalar(t, `SELECT iban FROM tenants WHERE id=$1`, fx.ID); iban != "" {
		t.Fatalf("rejected writes must not change the tenant, iban is %q", iban)
	}
}

// Story: rechnungsstellung: IBAN mit falscher Prüfsumme
func TestBillingDetailsValidation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	cases := []struct {
		name   string
		change map[string]any
		field  string
		code   string
		german string
	}{
		{"checksum", map[string]any{"iban": "DE89370400440532013001"}, "iban", "invalid", "Prüfsumme"},
		{"IBAN shape", map[string]any{"iban": "keine IBAN"}, "iban", "invalid", "IBAN"},
		{"holder missing", map[string]any{"accountHolder": " "}, "accountHolder", "required", "Kontoinhaber"},
		{"BIC", map[string]any{"bic": "COBA"}, "bic", "invalid", "BIC"},
		{"IK", map[string]any{"ikNumber": "12345"}, "ikNumber", "invalid", "9"},
		{"footer length", map[string]any{"invoiceFooter": strings.Repeat("x", 501)}, "invoiceFooter", "out_of_range", "500"},
	}
	for _, tc := range cases {
		body := billingBody()
		for k, v := range tc.change {
			body[k] = v
		}
		out := e.expect(t, 422, "PUT", "/api/v1/tenant", office, body)
		if fields, _ := out["fields"].(map[string]any); fields[tc.field] != tc.code {
			t.Errorf("%s: fields = %v, want %s=%s", tc.name, out["fields"], tc.field, tc.code)
		}
		if msg, _ := out["messages"].(map[string]any)[tc.field].(string); !strings.Contains(msg, tc.german) {
			t.Errorf("%s: message %q should mention %q", tc.name, msg, tc.german)
		}
	}
	if iban := e.scalar(t, `SELECT iban FROM tenants WHERE id=$1`, fx.ID); iban != "" {
		t.Fatalf("invalid payloads must not be stored, iban is %q", iban)
	}
}

func TestBillingDetailsCanBeCleared(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody())
	cleared := map[string]any{"taxId": "", "ikNumber": "", "accountHolder": "", "iban": "", "bic": "", "bankName": "", "invoiceFooter": ""}
	e.expect(t, 200, "PUT", "/api/v1/tenant", office, cleared)
	if iban := e.scalar(t, `SELECT iban FROM tenants WHERE id=$1`, fx.ID); iban != "" {
		t.Fatalf("iban should be empty, got %q", iban)
	}
}

func TestTenantUpdateRejectsUnknownFields(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	body := billingBody()
	body["slug"] = "hijacked"
	e.expect(t, 400, "PUT", "/api/v1/tenant", fx.Tokens["office"], body)
}

func TestOnlyBillingReadersSeeThePaymentAccount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/tenant", fx.Tokens["office"], billingBody())

	for role, sees := range map[string]bool{"office": true, "pdl": true, "client": true, "teamlead": false, "field": false} {
		got := e.expect(t, 200, "GET", "/api/v1/tenant", fx.Tokens[role], nil)
		for _, field := range []string{"accountHolder", "iban", "bic", "bankName"} {
			if shown := got[field] != ""; shown != sees {
				t.Errorf("%s: %s shown = %v, want %v", role, field, shown, sees)
			}
		}
	}
}
