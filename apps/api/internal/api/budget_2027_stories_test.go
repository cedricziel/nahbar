package api

import (
	"testing"
	"time"
)

// quarterClient2027 is a client since January 2027 with the legal amounts and nothing left from 2026.
func (e *itEnv) quarterClient2027(t *testing.T) tenantFx {
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	return fx
}

// Story: budgetkonto: Monatliche Freigabe im Quartal
func TestEachMonthReleasesItsAmountOfTheQuarter(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.issueMonth(t, fx, time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC), 10000, nil)
	for day, want := range map[string]float64{"2027-01-20": 3100, "2027-02-20": 16200, "2027-03-20": 29300} {
		e.at(day + "T10:00:00+01:00")
		account := e.budgetAccount(t, fx, fx.ClientID, 2027)
		quarter := account["quarter"].(map[string]any)
		if account["availableCents"] != want || quarter["availableCents"] != want || quarter["cents"] != 39300.0 || quarter["expiresOn"] != "2027-03-31" {
			t.Errorf("%s: account = %v, want %v available", day, account, want)
		}
	}
	if old := e.budgetAccount(t, fx, fx.ClientID, 2026); old["quarter"] != nil {
		t.Fatalf("2026 has a quarter: %v", old)
	}
}

// Story: budgetkonto: Volles Quartal im letzten Monat
func TestTheWholeQuarterIsAvailableInItsLastMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	e.at("2027-03-20T10:00:00+01:00")
	if account := e.budgetAccount(t, fx, fx.ClientID, 2027); account["availableCents"] != 39300.0 {
		t.Fatalf("march = %v, want 393,00 €", account)
	}
	e.issueMonth(t, fx, time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC), 39300, nil)
}

// Story: budgetkonto: Januar über dem Monatsbetrag
func TestAJanuaryInvoiceBeyondItsMonthNeedsAReason(t *testing.T) {
	e := newEnv(t)
	fx := e.quarterClient2027(t)
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=39300 WHERE id=$1`, v)
	// Asked in March, January's own release still decides, for the warning too.
	e.at("2027-03-10T10:00:00+01:00")
	warnings := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)["budgetWarnings"].([]any)
	if len(warnings) != 1 || warnings[0].(map[string]any)["percent"].(float64) < 100 {
		t.Fatalf("warnings = %v", warnings)
	}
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
	for m := time.January; m <= time.March; m++ {
		v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2027, m, 5, 9, 0, 0, 0, time.UTC), 60)
		e.exec(t, `UPDATE visits SET price_cents=13100 WHERE id=$1`, v)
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
func TestTheQuarterIsSpentBeforeTheRestOf2026(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-11-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.issueMonth(t, fx, time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC), 20000, nil)

	e.at("2027-02-20T10:00:00+01:00")
	account := e.budgetAccount(t, fx, fx.ClientID, 2027)
	quarter := account["quarter"].(map[string]any)
	if quarter["availableCents"] != 6200.0 || quarter["expiresOn"] != "2027-03-31" {
		t.Fatalf("quarter = %v, want 62,00 € until 31 March", quarter)
	}
	if account["carryOverRemainingCents"] != 26200.0 || account["carryOverExpiresOn"] != "2027-06-30" || account["availableCents"] != 32400.0 {
		t.Fatalf("account = %v, want the rest of 2026 untouched", account)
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
		e.exec(t, `UPDATE client_care_levels SET care_level=$2 WHERE client_id=$1`, fx.ClientID, level)
		e.exec(t, `UPDATE clients SET start_date='2026-01-01', verhinderung_budget_cents=NULL WHERE id=$1`, fx.ClientID)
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
	e.exec(t, `UPDATE client_care_levels SET care_level=3 WHERE client_id=$1`, fx.ClientID)
	e.exec(t, `UPDATE clients SET start_date='2027-01-01', budget_cents=NULL, verhinderung_budget_cents=NULL WHERE id=$1`, fx.ClientID)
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
