package api

import (
	"fmt"
	"testing"
	"time"
)

// forecastClient prepares Frau Meier: 100,00 € Entlastungsbetrag a month from
// January 2026, 600,00 € billed in March, and a Tuesday series of 90 minutes
// at 30,00 € an hour, that is 45,00 € a visit.
func (e *itEnv) forecastClient(t *testing.T, fx tenantFx, billed int, validTo string) string {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=10000 WHERE id=$1`, fx.ClientID)
	e.billMonth(t, fx, fx.ClientID, time.Date(2026, 3, 3, 9, 0, 0, 0, time.UTC), billed)
	return e.exec2(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from, valid_to)
		VALUES ($1,$2,$3,$4,2,'09:00','10:30','2026-01-06',NULLIF($5,'')::date) RETURNING id::text`,
		fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, validTo)
}

func (e *itEnv) exec2(t *testing.T, sql string, args ...any) string {
	t.Helper()
	return e.scalar(t, sql, args...)
}

func (e *itEnv) forecastOf(t *testing.T, fx tenantFx, token string, year int) map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", fmt.Sprintf("/api/v1/clients/%s/budget-account?year=%d", fx.ClientID, year), token, nil)
	f, _ := out["forecast"].(map[string]any)
	return f
}

func wantForecast(t *testing.T, f map[string]any, planned, rest float64, exhausted string) {
	t.Helper()
	if f == nil {
		t.Fatal("the account has no forecast")
	}
	got, _ := f["exhaustedOn"].(string)
	if f["plannedCents"] != planned || f["restCents"] != rest || got != exhausted {
		t.Fatalf("forecast = %v, want planned %v, rest %v, exhausted %q", f, planned, rest, exhausted)
	}
}

// Story: budgetprognose: Plan reicht bis Jahresende
func TestBudgetForecastPlanReachesYearEnd(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 60000, "2026-12-22")
	e.at("2026-10-01T08:00:00+02:00")
	f := e.forecastOf(t, fx, fx.Tokens["office"], 2026)
	wantForecast(t, f, 54000, 6000, "")
	if f["usedCents"] != 60000.0 || f["entitlementCents"] != 120000.0 {
		t.Fatalf("forecast = %v", f)
	}
}

// Story: budgetprognose: Plan erschöpft das Budget
func TestBudgetForecastPlanExhaustsTheBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 90000, "")
	e.at("2026-10-01T08:00:00+02:00")
	wantForecast(t, e.forecastOf(t, fx, fx.Tokens["office"], 2026), 58500, -28500, "2026-11-17")
}

// Story: budgetprognose: Erbrachte, noch nicht abgerechnete Einsätze
func TestBudgetForecastCountsDeliveredUnbilledVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	series := e.forecastClient(t, fx, 60000, "2026-01-06")
	e.exec(t, `UPDATE assignments SET active=false WHERE id=$1`, series)
	for _, d := range []int{3, 10, 17} {
		e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 11, d, 9, 0, 0, 0, time.Local), 90)
	}
	e.at("2026-11-25T08:00:00+01:00")
	f := e.forecastOf(t, fx, fx.Tokens["office"], 2026)
	if f["deliveredCents"] != 13500.0 || f["usedCents"] != 60000.0 || f["restCents"] != 46500.0 {
		t.Fatalf("forecast = %v", f)
	}
}

// Story: budgetprognose: Zusatzleistung zählt in der Prognose
func TestBudgetForecastCountsTheAddonOfDeliveredAndPlannedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	series := e.forecastClient(t, fx, 60000, "2026-01-06")
	e.exec(t, `UPDATE assignments SET active=false WHERE id=$1`, series)
	addon := e.addFlatService(t, fx, "AP", 500)
	e.withAddon(t, fx, addon)
	// From December the client's agreement lowers the 5,00 € to 2,50 €.
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(addon, 250, "2026-12-01", "", ""))
	// Delivered: a visit and a double staffing of 45,00 €, each carer with the add-on.
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 11, 3, 9, 0, 0, 0, time.Local), 90)
	e.addPair(t, fx, fx.ClientID, time.Date(2026, 11, 17, 9, 0, 0, 0, time.Local), 90)
	// Planned: one at the catalogue add-on, one under the agreement.
	e.addVisit(t, fx, fx.ClientID, "planned", time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local), 90)
	e.addVisit(t, fx, fx.ClientID, "planned", time.Date(2026, 12, 8, 9, 0, 0, 0, time.Local), 90)
	e.at("2026-11-25T08:00:00+01:00")

	f := e.forecastOf(t, fx, fx.Tokens["office"], 2026)

	// The account counts the delivered visits at 150,00 €: 3 × (45,00 € + 5,00 €).
	if pending := e.pendingOf(t, fx); pending != 15000 {
		t.Fatalf("the account's pending = %v, want 15000", pending)
	}
	if f["deliveredCents"] != 15000.0 {
		t.Fatalf("forecast = %v, want the delivered visits at the account's 150,00 €", f)
	}
	// Planned: 50,00 € and 47,50 €; 1200,00 € less 600,00 € billed, 150,00 € delivered and 97,50 € planned.
	wantForecast(t, f, 9750, 35250, "")
}

// Story: budgetprognose: Zusatzleistung zählt in der Prognose
func TestBudgetForecastCountsTheAddonOfSeriesVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 60000, "2026-10-20")
	addon := e.addFlatService(t, fx, "AP", 500)
	e.withAddon(t, fx, addon)
	e.expect(t, 201, "POST", addonPricePath(fx.ClientID), fx.Tokens["office"], addonPriceBody(addon, 250, "2026-10-14", "", ""))
	e.at("2026-10-01T08:00:00+02:00")

	// The 6th and 13th at 45,00 € and 5,00 €, the 20th under the agreement at 2,50 €.
	wantForecast(t, e.forecastOf(t, fx, fx.Tokens["office"], 2026), 14750, 45250, "")
}

// Story: budgetprognose: Privat abgerechnete und abgesagte Einsätze
func TestBudgetForecastSkipsCancelledAndPrivateVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	series := e.forecastClient(t, fx, 60000, "2026-10-20")
	planned := e.addVisit(t, fx, fx.ClientID, "planned", time.Date(2026, 10, 6, 9, 0, 0, 0, time.Local), 90)
	cancelled := e.addVisit(t, fx, fx.ClientID, "cancelled", time.Date(2026, 10, 13, 9, 0, 0, 0, time.Local), 90)
	e.exec(t, `UPDATE visits SET assignment_id=$1 WHERE id IN ($2,$3)`, series, planned, cancelled)
	e.at("2026-10-01T08:00:00+02:00")
	// The 13th is cancelled and keeps its week; the 6th and the series' 20th count.
	wantForecast(t, e.forecastOf(t, fx, fx.Tokens["office"], 2026), 9000, 51000, "")

	private := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='private', start_date='2026-01-01' WHERE id=$1`, private)
	out := e.expect(t, 200, "GET", "/api/v1/clients/"+private+"/budget-account", fx.Tokens["office"], nil)
	if _, has := out["forecast"]; has {
		t.Fatalf("a privately billed client has a forecast: %v", out["forecast"])
	}
}

// Story: budgetprognose: Kundin sieht keine Prognose
func TestBudgetForecastIsHiddenFromClientsAndCarers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 60000, "")
	e.at("2026-10-01T08:00:00+02:00")
	for _, role := range []string{"office", "pdl", "teamlead"} {
		if e.forecastOf(t, fx, fx.Tokens[role], 2026) == nil {
			t.Fatalf("%s sees no forecast", role)
		}
	}
	own := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID+"/budget-account", fx.Tokens["client"], nil)
	if _, has := own["forecast"]; has || own["accruedCents"] == nil {
		t.Fatalf("the client's own account: %v", own)
	}
	list := e.expect(t, 200, "GET", "/api/v1/clients", fx.Tokens["client"], nil)
	for _, item := range list["items"].([]any) {
		if b, _ := item.(map[string]any)["budget"].(map[string]any); b != nil && b["forecast"] != nil {
			t.Fatalf("the client's list shows a forecast: %v", b)
		}
	}
	e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID+"/budget-account", fx.Tokens["field"], nil)
}

// Story: budgetprognose: Vergangenes Jahr
func TestBudgetForecastOnlyForTheCurrentYear(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 60000, "")
	e.at("2026-10-01T08:00:00+02:00")
	if e.forecastOf(t, fx, fx.Tokens["office"], 2026) == nil {
		t.Fatal("the current year has no forecast")
	}
	for _, year := range []int{2025, 2027} {
		if f := e.forecastOf(t, fx, fx.Tokens["office"], year); f != nil {
			t.Fatalf("%d has a forecast: %v", year, f)
		}
	}
}

func TestBudgetListCarriesTheForecast(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.forecastClient(t, fx, 90000, "")
	e.at("2026-10-01T08:00:00+02:00")
	list := e.expect(t, 200, "GET", "/api/v1/clients", fx.Tokens["office"], nil)
	for _, item := range list["items"].([]any) {
		c := item.(map[string]any)
		if c["id"] != fx.ClientID {
			continue
		}
		f, _ := c["budget"].(map[string]any)["forecast"].(map[string]any)
		wantForecast(t, f, 58500, -28500, "2026-11-17")
		return
	}
	t.Fatal("client missing from the list")
}
