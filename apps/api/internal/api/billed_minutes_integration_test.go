package api

import (
	"testing"
	"time"
)

func TestAVisitOfSecondsBillsOneQuarterHour(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	v := e.addVisit(t, fx, fx.ClientID, "completed", march, 1)
	e.exec(t, `UPDATE visits SET actual_end = actual_start + interval '30 seconds' WHERE id=$1`, v)

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(fx.ClientID))
	lines := inv["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["quantityMinutes"] != 15.0 || inv["totalCents"] != 750.0 {
		t.Fatalf("30 seconds: lines %v total %v, want one quarter hour at 7,50 €", lines, inv["totalCents"])
	}
}

// Two visits in two months on one invoice: the invoice total is split by the
// visits' amounts, so the minutes they count with decide who carries what.
func TestBudgetDebitFollowsTheMinutesOfTheInvoice(t *testing.T) {
	for _, tc := range []struct {
		name     string
		legacy   bool
		mar, apr float64
	}{
		{"new invoice debits the quarter hours", false, 1500, 6000},
		{"invoice from before the quarter hour keeps its exact minutes", true, 1000, 5000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			fx := e.newTenant(t)
			e.setBankDetails(t, fx.ID)
			e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
			for _, visit := range []struct {
				start   time.Time
				minutes int
			}{{time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC), 10}, {time.Date(2026, 4, 7, 9, 0, 0, 0, time.UTC), 50}} {
				v := e.addVisit(t, fx, fx.ClientID, "completed", visit.start, visit.minutes)
				e.exec(t, `UPDATE visits SET price_cents=6000 WHERE id=$1`, v)
			}
			id := e.generate(t, fx, fx.ClientID, "2026-03-01", "2026-04-30")
			if tc.legacy {
				e.exec(t, `UPDATE visits SET billed_minutes=NULL WHERE invoice_id=$1`, id)
				e.exec(t, `UPDATE invoice_lines SET quantity_minutes=60, amount_cents=6000 WHERE invoice_id=$1`, id)
				e.exec(t, `UPDATE invoices SET subtotal_cents=6000, total_cents=6000 WHERE id=$1`, id)
			}
			e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"],
				map[string]any{"overrideBudget": true, "overrideReason": "Test"})

			account := e.budgetAccount(t, fx, fx.ClientID, 2026)
			mar, apr := month(account, 2)["billedCents"], month(account, 3)["billedCents"]
			if mar != tc.mar || apr != tc.apr {
				t.Fatalf("march %v, april %v, want %v and %v", mar, apr, tc.mar, tc.apr)
			}
		})
	}
}
