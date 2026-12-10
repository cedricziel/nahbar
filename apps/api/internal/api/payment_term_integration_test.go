package api

import (
	"strings"
	"testing"
)

// issueMarch generates and issues March's invoice of the client.
func (e *itEnv) issueMarch(t *testing.T, fx tenantFx) map[string]any {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	return e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
}

// dayText is the date offset days from today in the German format of the PDF.
func (e *itEnv) dayText(t *testing.T, days int) (iso, german string) {
	t.Helper()
	iso = e.scalar(t, `SELECT to_char(CURRENT_DATE + $1::int, 'YYYY-MM-DD')`, days)
	german = e.scalar(t, `SELECT to_char(CURRENT_DATE + $1::int, 'DD.MM.YYYY')`, days)
	return iso, german
}

// Story: zahlungsziel: Zahlungsziel 30 Tage
func TestPaymentTermSetsTheDueDateOfNewInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 14), 60)
	e.setBankDetails(t, fx.ID)
	first := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)

	body := billingBody()
	body["paymentTermDays"] = 30
	if got := e.expect(t, 200, "PUT", "/api/v1/tenant", office, body); got["paymentTermDays"] != 30.0 {
		t.Fatalf("payment term after saving: %v", got["paymentTermDays"])
	}
	issued := e.expect(t, 200, "POST", "/api/v1/invoices/"+first+"/issue", office, nil)

	iso, german := e.dayText(t, 30)
	if got, _ := issued["dueDate"].(string); !strings.HasPrefix(got, iso) {
		t.Errorf("due date %q, want %s", got, iso)
	}
	text := e.pdfText(t, "/api/v1/invoices/"+first+"/pdf", office)
	if !strings.Contains(text, german) {
		t.Errorf("the PDF does not name %s as the Zahlungsziel\n%s", german, text)
	}
}

func TestPaymentTermChangeLeavesIssuedInvoicesAlone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	issued := e.issueMarch(t, fx)

	body := billingBody()
	body["paymentTermDays"] = 60
	e.expect(t, 200, "PUT", "/api/v1/tenant", office, body)

	iso, _ := e.dayText(t, 14)
	got := e.expect(t, 200, "GET", "/api/v1/invoices/"+issued["id"].(string), office, nil)
	if due, _ := got["dueDate"].(string); !strings.HasPrefix(due, iso) {
		t.Errorf("due date moved to %q after a new payment term, want %s", due, iso)
	}
	if kept := e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody()); kept["paymentTermDays"] != 60.0 {
		t.Errorf("saving the bank details without a term reset it to %v", kept["paymentTermDays"])
	}
}

// Story: zahlungsziel: Unzulässiges Zahlungsziel
func TestPaymentTermOutOfRangeIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, days := range []int{120, -1} {
		body := billingBody()
		body["paymentTermDays"] = days
		out := e.expect(t, 422, "PUT", "/api/v1/tenant", office, body)
		if fields, _ := out["fields"].(map[string]any); fields["paymentTermDays"] != "out_of_range" {
			t.Errorf("%d days: fields %v", days, out["fields"])
		}
	}
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil)["paymentTermDays"]; got != 14.0 {
		t.Errorf("payment term %v after a refused change, want 14", got)
	}
}
