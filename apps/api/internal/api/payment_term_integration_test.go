package api

import (
	"bytes"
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
	body["payerPaymentTermDays"] = 30
	if got := e.expect(t, 200, "PUT", "/api/v1/tenant", office, body); got["payerPaymentTermDays"] != 30.0 {
		t.Fatalf("payment term after saving: %v", got["payerPaymentTermDays"])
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
	body["payerPaymentTermDays"] = 60
	e.expect(t, 200, "PUT", "/api/v1/tenant", office, body)

	iso, _ := e.dayText(t, 28)
	got := e.expect(t, 200, "GET", "/api/v1/invoices/"+issued["id"].(string), office, nil)
	if due, _ := got["dueDate"].(string); !strings.HasPrefix(due, iso) {
		t.Errorf("due date moved to %q after a new payment term, want %s", due, iso)
	}
	if kept := e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody()); kept["payerPaymentTermDays"] != 60.0 {
		t.Errorf("saving the bank details without a term reset it to %v", kept["payerPaymentTermDays"])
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
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil)["paymentTermDays"]; got != 10.0 {
		t.Errorf("payment term %v after a refused change, want 10", got)
	}
}

// dueDate reads the due date of an invoice.
func (e *itEnv) dueDate(t *testing.T, token, id string) (due, original string) {
	t.Helper()
	inv := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, token, nil)
	due, _ = inv["dueDate"].(string)
	original, _ = inv["originalDueDate"].(string)
	return strings.TrimSuffix(due, "T00:00:00Z"), strings.TrimSuffix(original, "T00:00:00Z")
}

// Story: zahlungsziel: Frau Meier zahlt zum Monatsende
func TestDueDateMovesToTheAgreedPaymentDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.issueMarch(t, fx)["id"].(string)
	e.exec(t, `UPDATE invoices SET issued_at=now() - interval '24 days', due_date=CURRENT_DATE - 10 WHERE id=$1`, id)
	if dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id) == nil {
		t.Fatal("the overdue invoice is not in the dunning list")
	}
	pdfBefore := e.raw("GET", "/api/v1/invoices/"+id+"/pdf", office).Body.Bytes()
	overdue, _ := e.dayText(t, -10)

	later, _ := e.dayText(t, 20)
	inv := e.expect(t, 200, "PUT", "/api/v1/invoices/"+id+"/due-date", office,
		map[string]any{"dueDate": later, "note": "zahlt zum Monatsende"})

	if due, _ := inv["dueDate"].(string); !strings.HasPrefix(due, later) {
		t.Errorf("due date %q, want %s", due, later)
	}
	if orig, _ := inv["originalDueDate"].(string); !strings.HasPrefix(orig, overdue) {
		t.Errorf("original due date %q, want %s", orig, overdue)
	}
	if dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id) != nil {
		t.Error("the invoice is still in the dunning list after the new payment date")
	}
	if pdfAfter := e.raw("GET", "/api/v1/invoices/"+id+"/pdf", office).Body.Bytes(); !bytes.Equal(pdfBefore, pdfAfter) {
		t.Error("the frozen invoice PDF changed with the payment date")
	}
	entry := e.scalar(t, `SELECT (before->>'dueDate') || ' -> ' || (after->>'dueDate') || ' ' || (after->>'note')
		FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='due_date'`, fx.ID, id)
	if want := overdue + " -> " + later + " zahlt zum Monatsende"; entry != want {
		t.Errorf("history entry %q, want %q", entry, want)
	}

	back := e.expect(t, 200, "PUT", "/api/v1/invoices/"+id+"/due-date", office, map[string]any{"dueDate": overdue})
	if _, has := back["originalDueDate"]; has {
		t.Errorf("moving back to the original date still shows an original date: %v", back["originalDueDate"])
	}
}

// Story: zahlungsziel: Zahltermin vor dem Ausstellungstag
func TestDueDateBeforeTheIssueDayIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.issueMarch(t, fx)["id"].(string)
	before, _ := e.dueDate(t, office, id)

	yesterday, _ := e.dayText(t, -1)
	out := e.expect(t, 422, "PUT", "/api/v1/invoices/"+id+"/due-date", office, map[string]any{"dueDate": yesterday})
	if fields, _ := out["fields"].(map[string]any); fields["dueDate"] != "before_issue" {
		t.Errorf("fields %v, want a before_issue error on dueDate", out["fields"])
	}
	if after, _ := e.dueDate(t, office, id); after != before {
		t.Errorf("due date moved from %s to %s", before, after)
	}
	e.issueRefused(t, id, office)
}

// issueRefused checks the garbage inputs of the endpoint.
func (e *itEnv) issueRefused(t *testing.T, id, token string) {
	t.Helper()
	for _, body := range []map[string]any{{"dueDate": "morgen"}, {"dueDate": ""}} {
		e.expect(t, 422, "PUT", "/api/v1/invoices/"+id+"/due-date", token, body)
	}
}

// Story: zahlungsziel: Bezahlte Rechnung
func TestDueDateOfAPaidOrDraftInvoiceIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.setBankDetails(t, fx.ID)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	later, _ := e.dayText(t, 30)
	body := map[string]any{"dueDate": later}

	e.expect(t, 409, "PUT", "/api/v1/invoices/"+draft+"/due-date", office, body)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+draft+"/issue", office, nil)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+draft+"/pay", office, nil)
	e.expect(t, 409, "PUT", "/api/v1/invoices/"+draft+"/due-date", office, body)
}
