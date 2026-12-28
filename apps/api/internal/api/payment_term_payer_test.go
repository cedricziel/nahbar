package api

import "testing"

// Story: zahlungsziel: Kasse und Eigenanteil
func TestPaymentTermDiffersForPayerAndPrivateInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overBudgetDraft(t, fx)
	issued := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, map[string]any{"splitBudget": true})

	payerDue, _ := e.dayText(t, 28)
	if got, _ := e.dueDate(t, office, id); got != payerDue {
		t.Errorf("invoice to the payer is due %s, want %s", got, payerDue)
	}
	privateDue, _ := e.dayText(t, 10)
	if got, _ := e.dueDate(t, office, issued["splitInvoiceId"].(string)); got != privateDue {
		t.Errorf("private invoice is due %s, want %s", got, privateDue)
	}
}

// Story: zahlungsziel: Eigenes Zahlungsziel einer Kasse
func TestPaymentTermOfThePayerWins(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overBudgetDraft(t, fx)
	payerID := e.scalar(t, `SELECT payer_id::text FROM invoices WHERE id=$1`, id)
	path := "/api/v1/payers/" + payerID
	stored := e.expect(t, 200, "GET", path, office, nil)
	body := func(days any) map[string]any {
		return map[string]any{"name": stored["name"], "type": stored["type"], "paymentTermDays": days}
	}
	out := e.expect(t, 422, "PUT", path, office, body(120))
	if fields, _ := out["fields"].(map[string]any); fields["paymentTermDays"] != "out_of_range" {
		t.Errorf("fields = %v", out["fields"])
	}
	e.expect(t, 200, "PUT", path, office, body(45))
	kept := e.expect(t, 200, "PUT", path, office, map[string]any{"name": stored["name"], "type": stored["type"]})
	if kept["paymentTermDays"] != 45.0 {
		t.Errorf("a request without the term changed it to %v", kept["paymentTermDays"])
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, map[string]any{"splitBudget": true})
	want, _ := e.dayText(t, 45)
	if got, _ := e.dueDate(t, office, id); got != want {
		t.Errorf("due %s, want %s", got, want)
	}
	if cleared := e.expect(t, 200, "PUT", path, office, body(nil)); cleared["paymentTermDays"] != nil {
		t.Errorf("null kept the own term %v", cleared["paymentTermDays"])
	}
}
