package api

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var march = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func generateMarch(clientID string) map[string]string {
	return map[string]string{"clientId": clientID, "periodStart": "2026-03-01", "periodEnd": "2026-03-31"}
}

// Story: rechnungsstellung: Bereits abgerechneter Einsatz
func TestGenerateInvoiceFromCompletedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	billable := []string{
		e.addVisit(t, fx, fx.ClientID, "completed", march, 60),
		e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 90),
	}
	e.addVisit(t, fx, fx.ClientID, "planned", march.AddDate(0, 0, 2), 60)
	e.addVisit(t, fx, fx.ClientID, "cancelled", march.AddDate(0, 0, 3), 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 60) // April, outside the period

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if inv["status"] != "draft" || inv["number"] != "" || inv["totalCents"] != 7500.0 {
		t.Fatalf("unexpected draft: %v", inv)
	}
	lines := inv["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["quantityMinutes"] != 150.0 {
		t.Fatalf("unexpected lines: %v", lines)
	}
	for _, id := range billable {
		if got := e.scalar(t, `SELECT COALESCE(invoice_id::text,'') FROM visits WHERE id=$1`, id); got != inv["id"] {
			t.Fatalf("visit %s linked to %q", id, got)
		}
	}
	// Visits are consumed: generating again finds nothing to bill.
	e.expect(t, 400, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
}

// Story: rechnungsstellung: Erste Rechnung im Jahr
func TestInvoiceNumbersAreGaplessUnderParallelIssue(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	const n = 10
	ids := make([]string, n)
	for i := range ids {
		clientID := e.addClient(t, fx)
		e.addVisit(t, fx, clientID, "completed", march, 60)
		ids[i] = e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(clientID))["id"].(string)
	}

	numbers := make([]string, n)
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, out := e.call(t, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
			if code != 200 {
				t.Errorf("issue %s: %d %v", id, code, out)
				return
			}
			numbers[i] = out["number"].(string)
		}()
	}
	wg.Wait()

	year := time.Now().Year()
	var want []string
	for i := 1; i <= n; i++ {
		want = append(want, fmt.Sprintf("RE-%d-%04d", year, i))
	}
	slices.Sort(numbers)
	if !slices.Equal(numbers, want) {
		t.Fatalf("numbers = %v, want %v", numbers, want)
	}
}

// Story: rechnungsstellung: Rechnung stornieren
func TestCancelInvoiceCreatesCreditNote(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	visit := e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	id := draft["id"].(string)

	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/cancel", office, nil) // only issued or paid
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	credit := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/cancel", office, map[string]string{"reason": "Fehler"})

	if want := fmt.Sprintf("ST-%d-0001", time.Now().Year()); credit["number"] != want {
		t.Fatalf("credit note number %v, want %s", credit["number"], want)
	}
	if credit["totalCents"] != -3000.0 || credit["status"] != "issued" {
		t.Fatalf("unexpected credit note: %v", credit)
	}
	if got := e.scalar(t, `SELECT COALESCE(cancels_invoice_id::text,'') FROM invoices WHERE id=$1`, credit["id"]); got != id {
		t.Fatalf("credit note references %q, want %s", got, id)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)["status"]; got != "cancelled" {
		t.Fatalf("original status %v", got)
	}
	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/cancel", office, nil)
	if got := e.scalar(t, `SELECT COALESCE(invoice_id::text,'') FROM visits WHERE id=$1`, visit); got != "" {
		t.Fatalf("visit still linked to cancelled invoice %s", got)
	}
	e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID)) // billable again
}

func TestIssuedInvoiceIsImmutable(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	issued := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)

	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	e.expect(t, 405, "PUT", "/api/v1/invoices/"+id, office, map[string]any{"totalCents": 1})
	e.expect(t, 405, "DELETE", "/api/v1/invoices/"+id, office, nil)
	e.expect(t, 400, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID)) // visits stay billed

	again := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil)
	if again["number"] != issued["number"] || again["totalCents"] != issued["totalCents"] || again["issuedAt"] != issued["issuedAt"] {
		t.Fatalf("invoice changed: %v -> %v", issued, again)
	}

	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/pay", office, nil)
	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
}

// Story: rechnungsstellung: Zwei Leistungsarten abrechnen
func TestGenerateInvoiceGroupsVisitsPerServiceType(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	hwID := e.scalar(t, `INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1,'HW','Hauswirtschaft','hauswirtschaft',4500) RETURNING id::text`, fx.ID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 60)
	hw := e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 2), 120)
	e.exec(t, `UPDATE visits SET service_type_id=$1, price_cents=4500 WHERE id=$2`, hwID, hw)

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(fx.ClientID))
	lines := inv["lines"].([]any)
	if len(lines) != 2 || inv["totalCents"] != 15000.0 {
		t.Fatalf("want one line per service type and 150,00 EUR: %v", inv)
	}
	minutes := map[string]float64{}
	for _, raw := range lines {
		l := raw.(map[string]any)
		minutes[l["description"].(string)] = l["quantityMinutes"].(float64)
	}
	if minutes["Einzelbetreuung"] != 120 || minutes["Hauswirtschaft"] != 120 {
		t.Fatalf("minutes per line: %v", minutes)
	}
}

// Story: rechnungsstellung: Freigabe mit Begründung
// Story: rechnungsstellung: Freigabe ohne Begründung
func TestIssueOverBudgetNeedsConfirmationWithReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET budget_cents=1000, start_date='2026-03-01' WHERE id=$1`, fx.ClientID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	issue := "/api/v1/invoices/" + id + "/issue"

	refused := e.expect(t, 409, "POST", issue, office, nil)
	if refused["reason"] != "budget_exceeded" || refused["totalCents"] != 3000.0 || refused["budgetCents"] != 1000.0 {
		t.Fatalf("unexpected refusal: %v", refused)
	}
	e.expect(t, 400, "POST", issue, office, map[string]any{"overrideBudget": true, "overrideReason": "  "})

	e.expect(t, 200, "POST", issue, office, map[string]any{"overrideBudget": true, "overrideReason": "Zusätzliche Begleitung"})
	after := e.scalar(t, `SELECT after::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='issue'`, fx.ID, id)
	for _, want := range []string{`"budgetOverride"`, `"Zusätzliche Begleitung"`, `"budgetCents": 1000`} {
		if !strings.Contains(after, want) {
			t.Errorf("audit entry %s lacks %s", after, want)
		}
	}
	if got := e.scalar(t, `SELECT user_id::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='issue'`, fx.ID, id); got == "" {
		t.Error("audit entry has no user")
	}
}
