package api

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// overdueInvoice inserts an invoice with the given status whose due date lies daysOverdue days in the past.
func (e *itEnv) overdueInvoice(t *testing.T, fx tenantFx, status string, totalCents, daysOverdue int) string {
	t.Helper()
	return e.scalar(t, `
		INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents, issued_at, due_date)
		VALUES ($1, $2, $3, CURRENT_DATE - 60, CURRENT_DATE - 30, $4, $5, $5, now() - interval '40 days', CURRENT_DATE - $6::int)
		RETURNING id::text`,
		fx.ID, fmt.Sprintf("T-%d", time.Now().UnixNano()), fx.ClientID, status, totalCents, daysOverdue)
}

func dunningItem(list map[string]any, invoiceID string) map[string]any {
	for _, raw := range list["items"].([]any) {
		if item := raw.(map[string]any); item["invoiceId"] == invoiceID {
			return item
		}
	}
	return nil
}

func dunningHistory(t *testing.T, e *itEnv, token, invoiceID string) []any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/invoices/"+invoiceID+"/dunning", token, nil)["items"].([]any)
}

// Story: mahnwesen: Rechnung wird überfällig
// Story: mahnwesen: Erste Mahnung
func TestDunningEscalation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)

	item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
	if item == nil {
		t.Fatal("overdue invoice missing from dunning list")
	}
	if item["level"] != 0.0 || item["daysOverdue"] != 20.0 || item["openCents"] != 10000.0 || item["nextFeeCents"] != 0.0 {
		t.Fatalf("initial state: %v", item)
	}

	fees := []float64{0, 500, 1000}
	for level := 1; level <= 3; level++ {
		entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office,
			map[string]any{"fromLevel": level - 1, "note": "Brief verschickt"})
		if entry["level"] != float64(level) || entry["feeCents"] != fees[level-1] || entry["note"] != "Brief verschickt" {
			t.Fatalf("level %d entry: %v", level, entry)
		}
	}

	item = dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
	if item["level"] != 3.0 || item["feesCents"] != 1500.0 || item["openCents"] != 11500.0 {
		t.Fatalf("after escalation: %v", item)
	}

	history := dunningHistory(t, e, office, id)
	if len(history) != 3 || history[0].(map[string]any)["level"] != 3.0 {
		t.Fatalf("history should list newest first: %v", history)
	}
}

// Story: mahnwesen: Stufe über das Maximum
func TestDunningRefusedBeyondLevelThree(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	for level := range 3 {
		e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
	}
	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 3})
	if history := dunningHistory(t, e, office, id); len(history) != 3 {
		t.Fatalf("refused escalation must not add history: %v", history)
	}
}

// Story: mahnwesen: Gutschrift
func TestDunningRefusedForNonOverdueInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, id := range map[string]string{
		"paid":        e.overdueInvoice(t, fx, "paid", 5000, 10),
		"cancelled":   e.overdueInvoice(t, fx, "cancelled", 5000, 10),
		"draft":       e.overdueInvoice(t, fx, "draft", 5000, 10),
		"not due":     e.overdueInvoice(t, fx, "issued", 5000, -3),
		"credit note": e.overdueInvoice(t, fx, "issued", -5000, 10),
	} {
		t.Run(name, func(t *testing.T) {
			e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
			if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item != nil {
				t.Fatalf("listed as overdue: %v", item)
			}
		})
	}
}

// Story: mahnwesen: Bezahlte Rechnung
func TestDunningEndsWhenInvoiceIsPaid(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/pay", office, nil)

	if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id); item != nil {
		t.Fatalf("paid invoice still in dunning list: %v", item)
	}
	e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 1})
	if history := dunningHistory(t, e, office, id); len(history) != 1 {
		t.Fatalf("history must stay available after payment: %v", history)
	}
}

// Story: mahnwesen: Abweichende Mandantengebühr
func TestDunningUsesTenantFeeSettings(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE tenants SET dunning_fee1_cents=250, dunning_fee2_cents=750, dunning_fee3_cents=1250 WHERE id=$1`, fx.ID)
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
	if entry["feeCents"] != 250.0 {
		t.Fatalf("tenant fee ignored: %v", entry)
	}
	item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
	if item["nextFeeCents"] != 750.0 {
		t.Fatalf("next fee: %v", item)
	}
}

// Story: mahnwesen: Feldkraft ruft Mahnliste auf
func TestDunningRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	field := fx.Tokens["field"]
	e.expect(t, 403, "GET", "/api/v1/dunning", field, nil)
	e.expect(t, 403, "GET", "/api/v1/invoices/"+id+"/dunning", field, nil)
	e.expect(t, 403, "POST", "/api/v1/invoices/"+id+"/dunning", field, map[string]any{"fromLevel": 0})
	e.expect(t, 400, "POST", "/api/v1/invoices/not-a-uuid/dunning", fx.Tokens["office"], map[string]any{"fromLevel": 0})
}

// Story: mahnwesen: Fremde Rechnung mahnen
func TestDunningTenantIsolation(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	id := e.overdueInvoice(t, a, "issued", 5000, 10)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", a.Tokens["office"], map[string]any{"fromLevel": 0})

	if item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", b.Tokens["office"], nil), id); item != nil {
		t.Fatalf("tenant B sees tenant A invoice: %v", item)
	}
	e.expect(t, 404, "POST", "/api/v1/invoices/"+id+"/dunning", b.Tokens["office"], map[string]any{"fromLevel": 0})
	e.expect(t, 404, "GET", "/api/v1/invoices/"+id+"/dunning", b.Tokens["office"], nil)
	if got := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", a.Tokens["office"], nil), id); got == nil || got["level"] != 1.0 {
		t.Fatalf("tenant A lost its entry: %v", got)
	}
}

// Story: mahnwesen: Wiederholte Anfrage
func TestDunningRejectsStaleLevel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	path := "/api/v1/invoices/" + id + "/dunning"
	e.expect(t, 201, "POST", path, office, map[string]any{"fromLevel": 0})

	// A retry of the same request must not add a second reminder or fee.
	e.expect(t, 409, "POST", path, office, map[string]any{"fromLevel": 0})
	// Escalating from a level that is ahead of the stored one is refused as well.
	e.expect(t, 409, "POST", path, office, map[string]any{"fromLevel": 2})

	if history := dunningHistory(t, e, office, id); len(history) != 1 {
		t.Fatalf("stale escalation must not add history: %v", history)
	}
	item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
	if item["level"] != 1.0 || item["feesCents"] != 0.0 {
		t.Fatalf("level or fees changed by stale escalation: %v", item)
	}
}

func TestDunningRequiresValidFromLevel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)
	path := "/api/v1/invoices/" + id + "/dunning"
	for name, body := range map[string]any{
		"missing":       map[string]any{"note": "x"},
		"negative":      map[string]any{"fromLevel": -1},
		"above maximum": map[string]any{"fromLevel": 4},
		"not a number":  map[string]any{"fromLevel": "0"},
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, 400, "POST", path, office, body) })
	}
	if history := dunningHistory(t, e, office, id); len(history) != 0 {
		t.Fatalf("invalid request must not add history: %v", history)
	}
}

// Story: mahnwesen: Wiederholte Anfrage
func TestDunningConcurrentEscalationAppliesOnce(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 5000, 10)

	const attempts = 6
	statuses := make([]int, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i], _ = e.call(t, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})
		}()
	}
	wg.Wait()

	created := 0
	for _, status := range statuses {
		switch status {
		case 201:
			created++
		case 409:
		default:
			t.Fatalf("unexpected status %d in %v", status, statuses)
		}
	}
	if created != 1 {
		t.Fatalf("want exactly one escalation, got %d: %v", created, statuses)
	}
	if history := dunningHistory(t, e, office, id); len(history) != 1 {
		t.Fatalf("concurrent escalation left %d entries", len(history))
	}
}

func (e *itEnv) invoiceForPayer(t *testing.T, fx tenantFx, payerType string) string {
	t.Helper()
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)
	payer := e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,$2,$2) RETURNING id::text`, fx.ID, payerType)
	e.exec(t, `UPDATE invoices SET payer_id=$1 WHERE id=$2`, payer, id)
	return id
}

func TestDunningFeesDependOnPayerType(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for payerType, public := range map[string]bool{
		"pflegekasse": true, "social_welfare": true, "municipality": true,
		"private_insurance": false, "self_payer": false, "other": false,
	} {
		id := e.invoiceForPayer(t, fx, payerType)
		wantFees := []float64{0, 500, 1000}
		if public {
			wantFees = []float64{0, 0, 0}
		}
		item := dunningItem(e.expect(t, 200, "GET", "/api/v1/dunning", office, nil), id)
		if item["publicPayer"] != public {
			t.Fatalf("%s: %v", payerType, item)
		}
		for level, want := range wantFees {
			entry := e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": level})
			if entry["feeCents"] != want {
				t.Fatalf("%s level %d: fee %v, want %v", payerType, level+1, entry["feeCents"], want)
			}
		}
	}
}
