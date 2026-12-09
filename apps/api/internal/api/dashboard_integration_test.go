package api

import (
	"slices"
	"testing"
	"time"
)

// addInvoice creates an invoice of the given status for the fixture client and
// links the visits of employee to it, the way invoice generation does.
func (e *itEnv) addInvoice(t *testing.T, fx tenantFx, employee, status string, cents int) string {
	t.Helper()
	id := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, payer_id, period_start, period_end, status, subtotal_cents, total_cents,
			issued_at, paid_at)
		VALUES ($1,$2,$3,date_trunc('month',now()),date_trunc('month',now()) + interval '1 month' - interval '1 day',$4,$5,$5,
			CASE WHEN $4 IN ('issued','paid') THEN now() END, CASE WHEN $4='paid' THEN now() END)
		RETURNING id::text`, fx.ID, fx.ClientID, fx.PayerID, status, cents)
	e.exec(t, `UPDATE visits SET invoice_id=$1 WHERE tenant_id=$2 AND employee_id=$3`, id, fx.ID, employee)
	return id
}

func dashboardNumber(t *testing.T, out map[string]any, key string) float64 {
	t.Helper()
	v, ok := out[key].(float64)
	if !ok {
		t.Fatalf("dashboard has no number %s: %v", key, out)
	}
	return v
}

// Story: reporting: Teamleitung kann den Zuschnitt nicht erweitern
func TestDashboardFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET location='Neuss' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE employees SET location='Düsseldorf' WHERE id=$1`, fx.teamBEmployee)
	e.addInvoice(t, fx.tenantFx, fx.EmployeeID, "issued", 5000)
	e.addInvoice(t, fx.tenantFx, fx.teamBEmployee, "issued", 7000)

	get := func(token, query string) map[string]any {
		return e.expect(t, 200, "GET", "/api/v1/dashboard"+query, token, nil)
	}
	office := fx.Tokens["office"]

	t.Run("unfiltered", func(t *testing.T) {
		out := get(office, "")
		for key, want := range map[string]float64{"activeEmployees": 2, "plannedHours": 2, "todayVisits": 2,
			"pendingAbsences": 2, "openInvoices": 2, "openInvoiceCents": 12000, "activeClients": 1} {
			if got := dashboardNumber(t, out, key); got != want {
				t.Errorf("%s = %v, want %v", key, got, want)
			}
		}
	})

	t.Run("team narrows every number", func(t *testing.T) {
		out := get(office, "?team=Team+B")
		for key, want := range map[string]float64{"activeEmployees": 1, "plannedHours": 1, "todayVisits": 1,
			"pendingAbsences": 1, "openInvoices": 1, "openInvoiceCents": 7000, "activeClients": 1} {
			if got := dashboardNumber(t, out, key); got != want {
				t.Errorf("%s = %v, want %v", key, got, want)
			}
		}
	})

	t.Run("location narrows like a team", func(t *testing.T) {
		out := get(office, "?location=Neuss")
		if dashboardNumber(t, out, "activeEmployees") != 1 || dashboardNumber(t, out, "openInvoiceCents") != 5000 {
			t.Errorf("location filter: %v", out)
		}
	})

	t.Run("a team without activity shows zeros", func(t *testing.T) {
		out := get(office, "?team=Team+C")
		for _, key := range []string{"activeEmployees", "plannedHours", "todayVisits", "pendingAbsences", "openInvoices", "openInvoiceCents", "activeClients"} {
			if got := dashboardNumber(t, out, key); got != 0 {
				t.Errorf("%s = %v, want 0", key, got)
			}
		}
	})

	t.Run("a team lead filters any team and never sees billing figures", func(t *testing.T) {
		lead := fx.Tokens["teamlead"]
		for query, want := range map[string]float64{"?team=Team+A": 1, "?team=Team+B": 1, "": 2} {
			out := get(lead, query)
			if got := dashboardNumber(t, out, "activeEmployees"); got != want {
				t.Errorf("activeEmployees for %q = %v, want %v", query, got, want)
			}
			if dashboardNumber(t, out, "openInvoices") != 0 || dashboardNumber(t, out, "openInvoiceCents") != 0 {
				t.Errorf("a team lead sees billing figures for %q: %v", query, out)
			}
		}
		other := get(lead, "?team=Team+B")
		for _, key := range []string{"plannedHours", "todayVisits", "pendingAbsences"} {
			if got := dashboardNumber(t, other, key); got != 1 {
				t.Errorf("%s = %v for Team B, want 1", key, got)
			}
		}
	})

	t.Run("filter options", func(t *testing.T) {
		out := get(office, "?team=Team+B")
		var teams []string
		for _, v := range out["teams"].([]any) {
			teams = append(teams, v.(string))
		}
		if !slices.Equal(teams, []string{"Team A", "Team B"}) {
			t.Errorf("teams = %v", teams)
		}
		if _, ok := out["calculatedAt"].(string); !ok {
			t.Errorf("no calculatedAt: %v", out)
		}
		if _, ok := get(fx.Tokens["field"], "")["teams"]; ok && len(get(fx.Tokens["field"], "")["teams"].([]any)) > 0 {
			t.Error("field staff must not receive filter options")
		}
	})

	t.Run("invoice list drilldown uses the same filter", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/invoices?status=issued&team=Team+B", office, nil)
		if out["total"].(float64) != 1 {
			t.Errorf("invoices of Team B: %v", out)
		}
		out = e.expect(t, 200, "GET", "/api/v1/invoices?status=issued", office, nil)
		if out["total"].(float64) != 2 {
			t.Errorf("all open invoices: %v", out)
		}
	})
}

func TestDashboardMonthAndTargetHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)

	out := e.expect(t, 200, "GET", "/api/v1/dashboard?month=2027-02", fx.Tokens["pdl"], nil)
	assertNumber(t, "plannedHours", out["plannedHours"], 102)
	assertNumber(t, "actualHours", out["actualHours"], 102)
	// 102 h against 86.6 h + the pro-rated 43.3 h.
	assertNumber(t, "averageUtilization", out["averageUtilization"], 78.5)

	team := e.expect(t, 200, "GET", "/api/v1/dashboard?month=2027-02&team=Team+B", fx.Tokens["pdl"], nil)
	assertNumber(t, "team actualHours", team["actualHours"], 50)
	assertNumber(t, "team averageUtilization", team["averageUtilization"], 115.5)
}

// Story: reporting: Dashboard öffnen
func TestDashboardKeepsTenantsApart(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)
	e.addInvoice(t, a.tenantFx, a.EmployeeID, "issued", 5000)

	out := e.expect(t, 200, "GET", "/api/v1/dashboard", b.Tokens["pdl"], nil)
	if dashboardNumber(t, out, "openInvoices") != 0 || dashboardNumber(t, out, "activeEmployees") != 2 {
		t.Errorf("tenant B sees tenant A data: %v", out)
	}
	own := e.expect(t, 200, "GET", "/api/v1/dashboard", a.Tokens["pdl"], nil)
	if own["month"] != time.Now().Format("2006-01") || dashboardNumber(t, own, "openInvoices") != 1 ||
		dashboardNumber(t, own, "plannedHours") != 2 {
		t.Errorf("pdl of tenant A does not see the current month of its tenant: %v", own)
	}
	out = e.expect(t, 200, "GET", "/api/v1/dashboard?team=Team+A", b.Tokens["pdl"], nil)
	if dashboardNumber(t, out, "openInvoices") != 0 {
		t.Errorf("tenant B sees tenant A invoices through a team filter: %v", out)
	}
}

func TestDashboardBudgetWarningsFollowTheScope(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	// Team B served the client for 27 h at 30 EUR, not billed yet: 81 % of the
	// 1000 EUR that accrued since the client started this month.
	e.exec(t, `UPDATE clients SET start_date=date_trunc('month', CURRENT_DATE) WHERE id=$1`, fx.ClientID)
	e.addCompletedVisit(t, fx.tenantFx, fx.teamBEmployee, time.Now().Format("2006-01-02")+" 06:00+00", 27*60)
	warnings := func(token, query string) int {
		out := e.expect(t, 200, "GET", "/api/v1/dashboard"+query, token, nil)
		return len(out["budgetWarnings"].([]any))
	}

	if got := warnings(fx.Tokens["office"], ""); got != 1 {
		t.Errorf("office without filter: %d warnings, want 1", got)
	}
	if got := warnings(fx.Tokens["office"], "?team=Team+B"); got != 1 {
		t.Errorf("office for Team B: %d warnings, want 1", got)
	}
	if got := warnings(fx.Tokens["office"], "?team=Team+C"); got != 0 {
		t.Errorf("office for a team that served nobody: %d warnings, want 0", got)
	}
	// A team lead reads the clients of every team already, so Team B's budget warnings show too.
	if got := warnings(fx.Tokens["teamlead"], "?team=Team+B"); got != 1 {
		t.Errorf("team lead for another team: %d warnings, want 1", got)
	}
}

func TestDashboardIsClosedToClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.expect(t, 403, "GET", "/api/v1/dashboard", fx.Tokens["client"], nil)
	e.expect(t, 403, "GET", "/api/v1/dashboard?team=Team+A", fx.Tokens["client"], nil)
	for _, role := range []string{"office", "pdl", "teamlead", "field"} {
		e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens[role], nil)
	}
}

// Story: reporting: Abwesende Mitarbeiter
func TestDashboardNamesTheEmployeesAbsentToday(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'sick',CURRENT_DATE,CURRENT_DATE,1,'approved')`, fx.ID, fx.EmployeeID)
	// An open request for today and an approved absence for tomorrow do not make anyone absent today.
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation',CURRENT_DATE,CURRENT_DATE,1,'requested'), ($1,$2,'vacation',CURRENT_DATE+1,CURRENT_DATE+1,1,'approved')`,
		fx.ID, fx.teamBEmployee)

	absent := func(query string) []string {
		var names []string
		out := e.expect(t, 200, "GET", "/api/v1/dashboard"+query, fx.Tokens["office"], nil)
		for _, item := range out["absentEmployees"].([]any) {
			row := item.(map[string]any)
			names = append(names, row["name"].(string)+"|"+row["type"].(string))
		}
		if got := dashboardNumber(t, out, "absentToday"); int(got) != len(names) {
			t.Errorf("absentToday = %v for the names %v", got, names)
		}
		return names
	}
	if got := absent(""); !slices.Equal(got, []string{"Erika Muster|sick"}) {
		t.Fatalf("absent today = %v, want only Erika Muster, sick", got)
	}
	if got := absent("?team=Team+B"); len(got) != 0 {
		t.Fatalf("absent today in Team B = %v, want nobody", got)
	}
}

// Story: reporting: Keine Daten
func TestDashboardOfATenantWithoutDataShowsOnlyZeros(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE users SET employee_id=NULL, client_id=NULL WHERE tenant_id=$1`, fx.ID)
	e.exec(t, `DELETE FROM clients WHERE tenant_id=$1`, fx.ID)
	e.exec(t, `DELETE FROM employees WHERE tenant_id=$1`, fx.ID)

	out := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)
	for _, key := range []string{"activeClients", "activeEmployees", "todayVisits", "pendingAbsences", "absentToday", "plannedHours", "actualHours", "openInvoices"} {
		if got := dashboardNumber(t, out, key); got != 0 {
			t.Errorf("%s = %v for a tenant without data, want 0", key, got)
		}
	}
	if absent, ok := out["absentEmployees"].([]any); !ok || len(absent) != 0 {
		t.Errorf("absentEmployees = %v, want an empty list", out["absentEmployees"])
	}
}
