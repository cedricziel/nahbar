package api

import (
	"fmt"
	"testing"
	"time"
)

// billMonth bills one completed visit of the given amount in the month of day
// to the payer and issues the invoice, confirming any overrun.
func (e *itEnv) billMonth(t *testing.T, fx tenantFx, clientID string, day time.Time, cents int) {
	t.Helper()
	visit := e.addVisit(t, fx, clientID, "completed", day, 60)
	e.exec(t, `UPDATE visits SET price_cents=$1 WHERE id=$2`, cents, visit)
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], map[string]string{
		"clientId": clientID, "periodStart": first.Format(dayLayout), "periodEnd": first.AddDate(0, 1, -1).Format(dayLayout),
	})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"],
		map[string]any{"overrideBudget": true, "overrideReason": "Test"})
}

func (e *itEnv) budgetAccount(t *testing.T, fx tenantFx, clientID string, year int) map[string]any {
	t.Helper()
	return e.expect(t, 200, "GET", fmt.Sprintf("/api/v1/clients/%s/budget-account?year=%d", clientID, year), fx.Tokens["office"], nil)
}

func month(account map[string]any, i int) map[string]any {
	return account["months"].([]any)[i].(map[string]any)
}

// Story: budgetkonto: Jahreswechsel
func TestBudgetAccountCarriesOverTheRemainderUntilJune(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2025-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.billMonth(t, fx, fx.ClientID, time.Date(2025, 11, 3, 9, 0, 0, 0, time.UTC), 127200)
	e.billMonth(t, fx, fx.ClientID, time.Date(2026, 2, 2, 9, 0, 0, 0, time.UTC), 20000)

	y2025 := e.budgetAccount(t, fx, fx.ClientID, 2025)
	if y2025["accruedCents"] != 157200.0 || y2025["billedCents"] != 127200.0 || y2025["availableCents"] != 30000.0 {
		t.Fatalf("2025: %v", y2025)
	}
	y2026 := e.budgetAccount(t, fx, fx.ClientID, 2026)
	if y2026["carryOverCents"] != 30000.0 || y2026["carryOverExpiresOn"] != "2026-06-30" {
		t.Fatalf("carry-over: %v", y2026)
	}
	if feb := month(y2026, 1); feb["fromCarryOverCents"] != 20000.0 || feb["billedCents"] != 20000.0 {
		t.Fatalf("february is not paid from the carry-over: %v", feb)
	}
	// Today lies after 30 June 2026, so the unused 100,00 € have lapsed.
	if y2026["carryOverUsedCents"] != 20000.0 || y2026["carryOverLapsedCents"] != 10000.0 {
		t.Fatalf("lapse: %v", y2026)
	}
	if jul := month(y2026, 6); jul["availableCents"] != 7*13100.0 {
		t.Fatalf("july keeps the lapsed carry-over: %v", jul)
	}
	if y2026["monthlyRateCents"] != 13100.0 || y2026["verhinderung"].(map[string]any)["yearlyCents"] != 0.0 {
		t.Fatalf("rates: %v", y2026)
	}
}

// Story: budgetkonto: Kunde liest fremdes Konto
func TestBudgetAccountRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID + "/budget-account"
	for _, role := range []string{"office", "pdl", "teamlead", "client"} {
		e.expect(t, 200, "GET", path, fx.Tokens[role], nil)
	}
	e.expect(t, 403, "GET", path, fx.Tokens["field"], nil)
	other := e.addClient(t, fx)
	e.expect(t, 403, "GET", "/api/v1/clients/"+other+"/budget-account", fx.Tokens["client"], nil)
	if out := e.expect(t, 400, "GET", path+"?year=20x6", fx.Tokens["office"], nil); out["message"] == nil {
		t.Fatalf("no German message: %v", out)
	}
	foreign := e.newTenant(t)
	e.expect(t, 404, "GET", "/api/v1/clients/"+foreign.ClientID+"/budget-account", fx.Tokens["office"], nil)
}

// Story: budgetkonto: Quartalsrechnung im Rahmen
// Story: budgetkonto: Überschreitung mit Freigabe
func TestIssueChecksTheAvailableBalanceOfTheServiceMonths(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	for m := 1; m <= 3; m++ {
		v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, time.Month(m), 5, 9, 0, 0, 0, time.UTC), 60)
		e.exec(t, `UPDATE visits SET price_cents=13100 WHERE id=$1`, v)
	}
	quarter := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-01-01", "periodEnd": "2026-03-31"})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+quarter+"/issue", office, nil)

	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=18100 WHERE id=$1`, v)
	april := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-04-01", "periodEnd": "2026-04-30"})["id"].(string)
	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+april+"/issue", office, nil)
	if refused["reason"] != "budget_exceeded" || refused["totalCents"] != 18100.0 || refused["budgetCents"] != 13100.0 || refused["message"] == nil {
		t.Fatalf("refusal: %v", refused)
	}
	e.expect(t, 200, "POST", "/api/v1/invoices/"+april+"/issue", office,
		map[string]any{"overrideBudget": true, "overrideReason": "Zusätzliche Begleitung"})
	if apr := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 3); apr["uncoveredCents"] != 5000.0 || apr["availableCents"] != 0.0 {
		t.Fatalf("april: %v", apr)
	}
}

func TestPrivateInvoicesDoNotUseTheBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL, billing_mode='private' WHERE id=$1`, fx.ClientID)
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=50000 WHERE id=$1`, v)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"],
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-01-01", "periodEnd": "2026-01-31"})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
	if jan := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 0); jan["billedCents"] != 0.0 {
		t.Fatalf("private invoice used the budget: %v", jan)
	}
}

// Story: budgetkonto: Gemeinsamer Jahresbetrag
func TestVerhinderungspflegeCountsAgainstTheYearlyAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE client_care_levels SET care_level=3 WHERE client_id=$1`, fx.ClientID)
	e.exec(t, `UPDATE service_types SET category='verhinderungspflege' WHERE id=$1`, fx.ServiceID)
	e.billMonth(t, fx, fx.ClientID, time.Date(2026, 5, 4, 9, 0, 0, 0, time.UTC), 100000)

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)
	vp := account["verhinderung"].(map[string]any)
	if vp["yearlyCents"] != 353900.0 || vp["billedCents"] != 100000.0 || vp["availableCents"] != 253900.0 {
		t.Fatalf("verhinderung: %v", vp)
	}
	if account["billedCents"] != 0.0 || account["availableCents"] != account["accruedCents"] {
		t.Fatalf("Entlastungsbetrag used: %v", account)
	}
}

func TestTenantBudgetRateAppliesFromItsDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date='2025-12-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.expect(t, 403, "POST", "/api/v1/budget-rates", fx.Tokens["teamlead"],
		map[string]any{"kind": "entlastung", "validFrom": "2026-02-01", "amountCents": 14000})
	e.expect(t, 400, "POST", "/api/v1/budget-rates", fx.Tokens["office"],
		map[string]any{"kind": "pflegegeld", "validFrom": "2026-02-01", "amountCents": 14000})
	e.expect(t, 201, "POST", "/api/v1/budget-rates", fx.Tokens["office"],
		map[string]any{"kind": "entlastung", "validFrom": "2026-02-01", "amountCents": 14000})

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)
	if month(account, 0)["accruedCents"] != 13100.0 || month(account, 1)["accruedCents"] != 14000.0 || account["carryOverCents"] != 13100.0 {
		t.Fatalf("rates: %v", account)
	}
	rates := e.expect(t, 200, "GET", "/api/v1/budget-rates", fx.Tokens["office"], nil)
	if len(rates["items"].([]any)) != 1 || len(rates["defaults"].([]any)) < 5 {
		t.Fatalf("listing: %v", rates)
	}
}

func (e *itEnv) generate(t *testing.T, fx tenantFx, clientID, from, to string) string {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"],
		map[string]string{"clientId": clientID, "periodStart": from, "periodEnd": to})["id"].(string)
}

func TestInvoiceUsesTheBudgetWithTheInvoicedAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=2252 WHERE id=$1`, fx.ClientID)
	// Each 15-minute visit at 30,03 €/h rounds to 7,51 €; the line bills 45 minutes as 22,52 €.
	for d := 2; d <= 4; d++ {
		v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, d, 9, 0, 0, 0, time.UTC), 15)
		e.exec(t, `UPDATE visits SET price_cents=3003 WHERE id=$1`, v)
	}
	id := e.generate(t, fx, fx.ClientID, "2026-03-01", "2026-03-31")
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
	if mar := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 2); mar["billedCents"] != 2252.0 || mar["uncoveredCents"] != 0.0 {
		t.Fatalf("march: %v", mar)
	}
}

func TestServiceMonthFollowsTheServiceCalendar(t *testing.T) {
	for _, name := range serviceZones {
		t.Run(name, func(t *testing.T) {
			useZone(t, name)
			e := newEnv(t)
			fx := e.newTenant(t)
			e.setBankDetails(t, fx.ID)
			e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
			v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 1, 0, 30, 0, 0, time.Local), 60)
			e.exec(t, `UPDATE visits SET price_cents=13100 WHERE id=$1`, v)
			id := e.generate(t, fx, fx.ClientID, "2026-02-15", "2026-03-15")
			e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
			if mar := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 2); mar["billedCents"] != 13100.0 {
				t.Fatalf("march: %v", mar)
			}
		})
	}
}

func TestVisitsOnDraftInvoicesCountAsOpen(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=5000 WHERE id=$1`, v)
	e.generate(t, fx, fx.ClientID, "2026-03-01", "2026-03-31")
	client := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if client["budgetUsedCents"] != 5000.0 {
		t.Fatalf("draft visits are not open: %v", client["budgetUsedCents"])
	}
}

func TestConcurrentIssuesCannotBothUseTheSameBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=10000 WHERE id=$1`, fx.ClientID)
	ids := make([]string, 2)
	for i := range ids {
		v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 2+i, 9, 0, 0, 0, time.UTC), 60)
		e.exec(t, `UPDATE visits SET price_cents=8000 WHERE id=$1`, v)
		day := fmt.Sprintf("2026-03-%02d", 2+i)
		ids[i] = e.generate(t, fx, fx.ClientID, day, day)
	}
	codes := make(chan int, len(ids))
	for _, id := range ids {
		go func() {
			code, _ := e.call(t, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], nil)
			codes <- code
		}()
	}
	got := map[int]int{}
	for range ids {
		got[<-codes]++
	}
	if got[200] != 1 || got[409] != 1 {
		t.Fatalf("want one issued and one refused, got %v", got)
	}
}
