package api

import (
	"testing"
	"time"
)

func sumMonths(account map[string]any, field string, through int) float64 {
	total := 0.0
	for i := 0; i <= through; i++ {
		total += month(account, i)[field].(float64)
	}
	return total
}

func (e *itEnv) issueMonth(t *testing.T, fx tenantFx, day time.Time, cents int, issueBody any) {
	t.Helper()
	v := e.addVisit(t, fx, fx.ClientID, "completed", day, 60)
	e.exec(t, `UPDATE visits SET price_cents=$1 WHERE id=$2`, cents, v)
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	id := e.generate(t, fx, fx.ClientID, first.Format(dayLayout), first.AddDate(0, 1, -1).Format(dayLayout))
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], issueBody)
}

// Story: budgetkonto: Ansparen im Jahr
func TestUnusedMonthsAccrueForALaterInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)

	e.issueMonth(t, fx, time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC), 40000, nil)

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)
	april := month(account, 3)
	if got := sumMonths(account, "accruedCents", 3); got != 52400.0 {
		t.Fatalf("accrued through April = %v, want 524,00 €", got)
	}
	if april["billedCents"] != 40000.0 || april["availableCents"] != 12400.0 || april["uncoveredCents"] != 0.0 {
		t.Fatalf("april = %v, want 400,00 € billed, 124,00 € available and nothing uncovered", april)
	}
}

// Story: budgetkonto: Leistungsbeginn im Jahr
func TestAccrualStartsWithTheMonthOfTheFirstService(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2026-03-15', budget_cents=NULL WHERE id=$1`, fx.ClientID)

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)

	if month(account, 1)["accruedCents"] != 0.0 || month(account, 2)["accruedCents"] != 13100.0 {
		t.Fatalf("february = %v, march = %v, want accrual to start in March", month(account, 1), month(account, 2))
	}
	if account["accruedCents"] != 131000.0 {
		t.Fatalf("accrued for the year = %v, want 10 × 131,00 €", account["accruedCents"])
	}
}

// Story: budgetkonto: Ältestes Geld zuerst
func TestTheOldestMoneyIsSpentFirst(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2025-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.issueMonth(t, fx, time.Date(2025, 11, 3, 9, 0, 0, 0, time.UTC), 127200, map[string]any{"overrideBudget": true, "overrideReason": "Test"})
	e.issueMonth(t, fx, time.Date(2026, 2, 2, 9, 0, 0, 0, time.UTC), 20000, nil)

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)

	if feb := month(account, 1); feb["fromCarryOverCents"] != 20000.0 || feb["billedCents"] != 20000.0 {
		t.Fatalf("february = %v, want the 200,00 € from the carry-over", feb)
	}
	if account["carryOverCents"] != 30000.0 || account["carryOverUsedCents"] != 20000.0 {
		t.Fatalf("carry-over = %v, want 200,00 € of 300,00 € used", account)
	}
	// The 2026 claim of February is still whole: the next 131,00 € need no confirmation.
	e.issueMonth(t, fx, time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC), 13100, nil)
}

// Story: budgetkonto: Verfall am 30.06.
func TestTheCarryOverLapsesAfterJune(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2025-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.issueMonth(t, fx, time.Date(2025, 11, 3, 9, 0, 0, 0, time.UTC), 127200, map[string]any{"overrideBudget": true, "overrideReason": "Test"})
	e.issueMonth(t, fx, time.Date(2026, 2, 2, 9, 0, 0, 0, time.UTC), 10000, nil)

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)
	if account["carryOverLapsedCents"] != 20000.0 || account["carryOverExpiresOn"] != "2026-06-30" {
		t.Fatalf("carry-over = %v, want 200,00 € lapsed on 30.06.2026", account)
	}

	// The 2026 claim is 7 × 131,00 € through July and February came from the carry-over. Only the
	// lapsed 200,00 € could have covered 950,00 €, so the invoice is held back at 917,00 €.
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 7, 6, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=95000 WHERE id=$1`, v)
	id := e.generate(t, fx, fx.ClientID, "2026-07-01", "2026-07-31")
	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
	if refused["reason"] != "budget_exceeded" || refused["budgetCents"] != 91700.0 {
		t.Fatalf("july = %v, want only the 917,00 € of the 2026 claim to cover it", refused)
	}
}

// Story: budgetkonto: Erhöhung zum Jahreswechsel
func TestTheStatutoryAmountChangesWithItsValidityDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2024-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)

	december2024 := month(e.budgetAccount(t, fx, fx.ClientID, 2024), 11)
	january2025 := month(e.budgetAccount(t, fx, fx.ClientID, 2025), 0)

	if december2024["accruedCents"] != 12500.0 || january2025["accruedCents"] != 13100.0 {
		t.Fatalf("december 2024 = %v, january 2025 = %v, want 125,00 € and 131,00 €", december2024, january2025)
	}
}

// Story: budgetkonto: Eigener Betrag des Mandanten
func TestATenantAmountReplacesTheStatutoryOneFromItsDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2026-06-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.expect(t, 201, "POST", "/api/v1/budget-rates", fx.Tokens["office"],
		map[string]any{"kind": "entlastung", "validFrom": "2027-01-01", "amountCents": 14000})

	december2026 := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 11)
	january2027 := month(e.budgetAccount(t, fx, fx.ClientID, 2027), 0)

	if december2026["accruedCents"] != 13100.0 || january2027["accruedCents"] != 14000.0 {
		t.Fatalf("december 2026 = %v, january 2027 = %v, want 131,00 € before and 140,00 € from January", december2026, january2027)
	}
}

// Story: budgetkonto: Kein Verbrauch im Vormonat
func TestNoWarningWhileTheUnusedLastMonthStillCoversTheVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	// The client started last month and used nothing then: 2 × 131,00 € are available.
	e.exec(t, `UPDATE clients SET start_date=date_trunc('month', CURRENT_DATE - interval '1 month'), budget_cents=NULL WHERE id=$1`, fx.ClientID)
	// 400 minutes at 30,00 € per hour are 200,00 €, not yet billed.
	e.addCompletedVisitFor(t, fx, fx.ClientID, time.Now().Format("2006-01-02")+" 06:00+00", 400)

	out := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)

	if warnings := out["budgetWarnings"].([]any); len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none while 262,00 € are available", warnings)
	}
}
