package api

import (
	"testing"
	"time"
)

// Story: budgetkonto: Monatsbeträge sammeln sich im Quartal
func TestTheAmountGrowsMonthByMonthAndRestartsWithTheQuarter(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)

	for _, tc := range []struct {
		day, expires string
		want         float64
	}{
		{"2027-01-20", "2027-03-31", 13100},
		{"2027-03-20", "2027-03-31", 39300},
		{"2027-04-20", "2027-06-30", 13100},
	} {
		e.at(tc.day + "T10:00:00Z")
		account := e.budgetAccount(t, fx, fx.ClientID, 2027)
		quarter := account["quarter"].(map[string]any)
		if account["availableCents"] != tc.want || quarter["availableCents"] != tc.want || quarter["expiresOn"] != tc.expires {
			t.Fatalf("%s: account = %v, want %v", tc.day, account, tc.want)
		}
	}
	if old := e.budgetAccount(t, fx, fx.ClientID, 2026); old["quarter"] != nil {
		t.Fatalf("2026 has a quarter: %v", old)
	}
}

// Story: budgetkonto: Mehr als bis dahin angespart
func TestAJanuaryInvoiceBeyondItsMonthNeedsAReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=20000 WHERE id=$1`, v)
	id := e.generate(t, fx, fx.ClientID, "2027-01-01", "2027-01-31")
	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
	if refused["reason"] != "budget_exceeded" || refused["budgetCents"] != 13100.0 {
		t.Fatalf("january = %v, want 131,00 € to cover it", refused)
	}
}

// Story: budgetkonto: Quartalsrechnung 2027
func TestAQuarterlyInvoiceOf2027NeedsNoConfirmation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	for m, cents := range map[time.Month]int{1: 5000, 2: 4300, 3: 30000} {
		v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2027, m, 5, 9, 0, 0, 0, time.UTC), 60)
		e.exec(t, `UPDATE visits SET price_cents=$1 WHERE id=$2`, cents, v)
	}
	// In April the visits still wait for their invoice but burden the first quarter only.
	e.at("2027-04-05T10:00:00+02:00")
	out := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)
	if warnings := out["budgetWarnings"].([]any); len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	id := e.generate(t, fx, fx.ClientID, "2027-01-01", "2027-03-31")
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
}

// Story: budgetkonto: Verfall am Quartalsende
func TestTheRestOfAQuarterIsNotAvailableInTheNext(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.issueMonth(t, fx, time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC), 10000, nil)

	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2027, 4, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=40000 WHERE id=$1`, v)
	id := e.generate(t, fx, fx.ClientID, "2027-04-01", "2027-04-30")
	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
	if refused["reason"] != "budget_exceeded" || refused["budgetCents"] != 13100.0 {
		t.Fatalf("april = %v, want 131,00 € to cover it", refused)
	}
	e.at("2027-04-20T10:00:00+02:00")
	quarter := e.budgetAccount(t, fx, fx.ClientID, 2027)["quarter"].(map[string]any)
	if quarter["lapsedCents"] != 29300.0 || quarter["expiresOn"] != "2027-06-30" {
		t.Fatalf("quarter = %v", quarter)
	}
}

// Story: budgetkonto: Vertrag beginnt im Quartal
func TestOnlyContractMonthsMakeUpTheQuarter(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2027-02-15', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.at("2027-02-20T10:00:00+01:00")
	account := e.budgetAccount(t, fx, fx.ClientID, 2027)
	if account["availableCents"] != 13100.0 || month(account, 0)["availableCents"] != 0.0 || month(account, 2)["availableCents"] != 26200.0 {
		t.Fatalf("account = %v, want 131,00 € in February and 262,00 € in March", account)
	}
}

// Story: budgetkonto: Rest aus 2026 im ersten Halbjahr 2027
func TestTheRestOf2026IsSpentFirstIn2027(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-11-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.issueMonth(t, fx, time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC), 20000, nil)

	e.at("2027-02-20T10:00:00+01:00")
	account := e.budgetAccount(t, fx, fx.ClientID, 2027)
	if account["carryOverRemainingCents"] != 6200.0 || account["carryOverExpiresOn"] != "2027-06-30" || account["availableCents"] != 32400.0 {
		t.Fatalf("account = %v, want 62,00 € of 2026 and the untouched quarter", account)
	}
}

// Story: budgetkonto: Kein Übertrag nach 2028
func TestNoCarryOverInto2028(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.at("2028-01-10T10:00:00+01:00")
	if account := e.budgetAccount(t, fx, fx.ClientID, 2028); account["carryOverCents"] != 0.0 || account["availableCents"] != 13100.0 {
		t.Fatalf("2028 = %v", account)
	}
	path := "/api/v1/clients/" + fx.ClientID + "/budget-adjustments"
	refused := e.expect(t, 400, "POST", path, fx.Tokens["office"], map[string]any{"kind": "carry_over", "year": 2028, "amountCents": 5000})
	if refused["message"] == nil {
		t.Fatalf("no German message: %v", refused)
	}
	e.expect(t, 201, "POST", path, fx.Tokens["office"], map[string]any{"kind": "carry_over", "year": 2027, "amountCents": 5000})
}

// Story: budgetkonto: Höchstbetrag nach Pflegegrad ab 2027
func TestVerhinderungspflegeIsCappedByCareLevelFrom2027(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	yearly := func(level, year int) any {
		e.exec(t, `UPDATE clients SET start_date='2026-01-01', care_level=$2, verhinderung_budget_cents=NULL WHERE id=$1`, fx.ClientID, level)
		return e.budgetAccount(t, fx, fx.ClientID, year)["verhinderung"].(map[string]any)["yearlyCents"]
	}
	for level, want := range map[int]float64{1: 0, 2: 110000, 3: 165000, 4: 237500, 5: 300000} {
		if got := yearly(level, 2027); got != want {
			t.Errorf("Pflegegrad %d in 2027 = %v, want %v", level, got, want)
		}
	}
	if got := yearly(3, 2026); got != 353900.0 {
		t.Errorf("Pflegegrad 3 in 2026 = %v, want the Gemeinsamer Jahresbetrag", got)
	}
}

// Story: budgetkonto: Eigene Beträge ab 2027
func TestOwnAmountsKeepApplyingFrom2027(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', care_level=3, budget_cents=NULL, verhinderung_budget_cents=NULL WHERE id=$1`, fx.ClientID)
	for kind, cents := range map[string]int{"entlastung": 14000, "verhinderung": 200000} {
		from := map[string]string{"entlastung": "2026-01-01", "verhinderung": "2027-01-01"}[kind]
		e.expect(t, 201, "POST", "/api/v1/budget-rates", fx.Tokens["office"], map[string]any{"kind": kind, "validFrom": from, "amountCents": cents})
	}
	e.at("2027-03-20T10:00:00+01:00")
	account := e.budgetAccount(t, fx, fx.ClientID, 2027)
	if account["availableCents"] != 42000.0 || account["verhinderung"].(map[string]any)["yearlyCents"] != 200000.0 {
		t.Fatalf("tenant amounts: %v", account)
	}
	e.exec(t, `UPDATE clients SET budget_cents=10000, verhinderung_budget_cents=50000 WHERE id=$1`, fx.ClientID)
	account = e.budgetAccount(t, fx, fx.ClientID, 2027)
	if account["availableCents"] != 30000.0 || account["verhinderung"].(map[string]any)["yearlyCents"] != 50000.0 {
		t.Fatalf("client amounts: %v", account)
	}
}

// Story: budgetprognose: Quartal reicht nicht
func TestTheForecastKeepsTheQuartersOf2027Apart(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 10000, "2027-03-30")
	e.exec(t, `UPDATE clients SET start_date='2027-01-01' WHERE id=$1`, fx.ClientID)
	e.at("2027-01-01T08:00:00+01:00")
	f := e.forecastOf(t, fx, fx.Tokens["office"], 2027)
	// 13 Tuesdays of 45,00 € against 300,00 € of the first quarter.
	wantForecast(t, f, 58500, -28500, "2027-02-16")
}
