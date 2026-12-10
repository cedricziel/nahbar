package api

import (
	"slices"
	"strings"
	"testing"
)

// day returns the date offset days from the database's today as YYYY-MM-DD.
func (e *itEnv) day(t *testing.T, offset int) string {
	t.Helper()
	return e.scalar(t, `SELECT (CURRENT_DATE + $1::int)::text`, offset)
}

// month returns the month offset months from the database's current month as YYYY-MM.
func (e *itEnv) month(t *testing.T, offset int) string {
	t.Helper()
	return e.scalar(t, `SELECT to_char(date_trunc('month',CURRENT_DATE) + make_interval(months => $1::int),'YYYY-MM')`, offset)
}

func (e *itEnv) addVisitOn(t *testing.T, fx tenantFx, clientID, employeeID string, offsetDays int, published bool) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents, published_at)
		VALUES ($1,$2,$3,$4,(CURRENT_DATE + $5::int + time '11:00')::timestamptz,(CURRENT_DATE + $5::int + time '12:00')::timestamptz,'planned',3000,
		        CASE WHEN $6 THEN now() END) RETURNING id::text`,
		fx.ID, clientID, employeeID, fx.ServiceID, offsetDays, published)
}

func ids(t *testing.T, result map[string]any, list string) []string {
	t.Helper()
	items, ok := result[list].([]any)
	if !ok {
		t.Fatalf("result has no %s list: %v", list, result)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		id, _ := item.(map[string]any)["id"].(string)
		if id == "" {
			t.Fatalf("%s entry lacks id: %v", list, item)
		}
		out = append(out, id)
	}
	return out
}

func sameSet(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[string]bool{}
	for _, id := range got {
		seen[id] = true
	}
	for _, id := range want {
		if !seen[id] {
			return false
		}
	}
	return true
}

// wantToolError asserts a tool call fails and its message contains each fragment.
func (e *itEnv) wantToolError(t *testing.T, token, tool string, args map[string]any, fragments ...string) {
	t.Helper()
	text, isErr := e.mcpTool(t, token, tool, args)
	if !isErr {
		t.Fatalf("%s %v succeeded, want an error: %s", tool, args, text)
	}
	for _, f := range fragments {
		if !strings.Contains(text, f) {
			t.Fatalf("%s %v: error %q lacks %q", tool, args, text, f)
		}
	}
}

// Story: mcp-schnittstelle: Einsätze einer Woche
// Story: mcp-schnittstelle: Zeitraum zu lang
// Story: mcp-schnittstelle: Feldkraft sieht nur eigene Einsätze
// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestListVisitsToolCoversADateRange(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	office, lead, field := fx.Tokens["office"], fx.Tokens["teamlead"], fx.Tokens["field"]
	today := ids(t, e.mcpJSON(t, office, "list_today_visits", nil), "visits")
	if len(today) != 2 {
		t.Fatalf("fixture has %d visits today, want 2", len(today))
	}
	soonA := e.addVisitOn(t, fx.tenantFx, fx.ClientID, fx.EmployeeID, 3, true)
	soonB := e.addVisitOn(t, fx.tenantFx, fx.ClientID, fx.teamBEmployee, 3, true)
	draftA := e.addVisitOn(t, fx.tenantFx, fx.ClientID, fx.EmployeeID, 2, false)
	e.addVisitOn(t, fx.tenantFx, fx.ClientID, fx.EmployeeID, 40, true)
	week := map[string]any{"from": e.day(t, 0), "to": e.day(t, 7)}

	t.Run("without arguments it lists today", func(t *testing.T) {
		got := ids(t, e.mcpJSON(t, office, "list_visits", nil), "visits")
		if !sameSet(got, today...) {
			t.Fatalf("default range returned %v, want today's %v", got, today)
		}
	})
	t.Run("office and pdl see every employee in the range", func(t *testing.T) {
		want := append(append([]string{}, today...), soonA, soonB, draftA)
		for _, role := range []string{"office", "pdl"} {
			if got := ids(t, e.mcpJSON(t, fx.Tokens[role], "list_visits", week), "visits"); !sameSet(got, want...) {
				t.Fatalf("%s sees %v, want %v", role, got, want)
			}
		}
	})
	t.Run("a single date", func(t *testing.T) {
		got := ids(t, e.mcpJSON(t, office, "list_visits", map[string]any{"from": e.day(t, 3)}), "visits")
		if !sameSet(got, soonA, soonB) {
			t.Fatalf("from only returned %v, want %v", got, []string{soonA, soonB})
		}
	})
	t.Run("team lead sees every team", func(t *testing.T) {
		want := append(append([]string{}, today...), soonA, soonB, draftA)
		if got := ids(t, e.mcpJSON(t, lead, "list_visits", week), "visits"); !sameSet(got, want...) {
			t.Fatalf("team lead sees %v, want the visits of both teams %v", got, want)
		}
		for name, args := range map[string]map[string]any{
			"by name": {"employeeName": teamBName}, "by id": {"employeeId": fx.teamBEmployee},
		} {
			got := ids(t, e.mcpJSON(t, lead, "list_visits", merge(week, args)), "visits")
			if len(got) != 2 || !slices.Contains(got, soonB) {
				t.Fatalf("team lead filtering Bernd %s sees %v, want his two visits", name, got)
			}
		}
	})
	t.Run("field sees own published visits only", func(t *testing.T) {
		got := ids(t, e.mcpJSON(t, field, "list_visits", week), "visits")
		if len(got) != 2 {
			t.Fatalf("field sees %v, want today's and the published visit in 3 days", got)
		}
		for _, id := range got {
			if id == draftA || id == soonB {
				t.Fatalf("field sees %s, which is a draft or belongs to Team B", id)
			}
		}
		// Naming someone else does not widen what a field user sees.
		other := e.mcpJSON(t, field, "list_visits", merge(week, map[string]any{"employeeId": fx.teamBEmployee}))
		if got := ids(t, other, "visits"); len(got) != 2 {
			t.Fatalf("field with a foreign employeeId sees %v, want the own 2", got)
		}
	})
	t.Run("filters by employee and client", func(t *testing.T) {
		if got := ids(t, e.mcpJSON(t, office, "list_visits", merge(week, map[string]any{"employeeName": "Bernd"})), "visits"); len(got) != 2 {
			t.Fatalf("employeeName Bernd returned %v", got)
		}
		if got := ids(t, e.mcpJSON(t, office, "list_visits", merge(week, map[string]any{"employeeId": fx.EmployeeID})), "visits"); len(got) != 3 {
			t.Fatalf("employeeId returned %v", got)
		}
		other := e.addClient(t, fx.tenantFx)
		e.exec(t, `UPDATE clients SET last_name='Anders' WHERE id=$1`, other)
		onlyOther := e.addVisitOn(t, fx.tenantFx, other, fx.EmployeeID, 1, true)
		if got := ids(t, e.mcpJSON(t, office, "list_visits", merge(week, map[string]any{"clientName": "Anders"})), "visits"); !sameSet(got, onlyOther) {
			t.Fatalf("clientName returned %v, want %s", got, onlyOther)
		}
		if got := ids(t, e.mcpJSON(t, office, "list_visits", merge(week, map[string]any{"clientId": other})), "visits"); !sameSet(got, onlyOther) {
			t.Fatalf("clientId returned %v, want %s", got, onlyOther)
		}
	})
	t.Run("an unknown name is an error", func(t *testing.T) {
		e.wantToolError(t, office, "list_visits", map[string]any{"employeeName": "Niemand"}, "nicht gefunden")
	})
	t.Run("results carry IDs and the date", func(t *testing.T) {
		first := e.mcpJSON(t, office, "list_visits", week)["visits"].([]any)[0].(map[string]any)
		for _, key := range []string{"id", "clientId", "employeeId", "date", "time", "client", "employee", "service", "status"} {
			if first[key] == nil || first[key] == "" {
				t.Fatalf("visit lacks %s: %v", key, first)
			}
		}
	})
	t.Run("the range is validated", func(t *testing.T) {
		e.wantToolError(t, office, "list_visits", map[string]any{"from": "morgen"}, "JJJJ-MM-TT")
		e.wantToolError(t, office, "list_visits", map[string]any{"to": "2030-13-40"}, "JJJJ-MM-TT")
		e.wantToolError(t, office, "list_visits", map[string]any{"from": e.day(t, 5), "to": e.day(t, 1)}, "vor")
		e.wantToolError(t, office, "list_visits", map[string]any{"from": e.day(t, 0), "to": e.day(t, 31)}, "31 Tage")
		e.mcpJSON(t, office, "list_visits", map[string]any{"from": e.day(t, 0), "to": e.day(t, 30)})
	})
	t.Run("a client may not use it", func(t *testing.T) {
		e.wantToolError(t, fx.Tokens["client"], "list_visits", nil, "not available")
	})
}

func TestListTripsToolTakesAMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, distance_km, amount_cents)
		VALUES ($1,$2,(date_trunc('month',CURRENT_DATE) - interval '1 day')::date,5,150)`, fx.ID, fx.EmployeeID)
	count := func(token string, args map[string]any) float64 {
		return e.mcpJSON(t, token, "list_trips", args)["count"].(float64)
	}
	office, lead := fx.Tokens["office"], fx.Tokens["teamlead"]

	if got := count(office, nil); got != 2 {
		t.Fatalf("default month has %v trips, want the 2 of this month", got)
	}
	result := e.mcpJSON(t, office, "list_trips", map[string]any{"month": e.month(t, -1)})
	if result["count"].(float64) != 1 || result["kilometers"].(float64) != 5 || result["month"] != e.month(t, -1) {
		t.Fatalf("previous month: %v", result)
	}
	if got := e.mcpJSON(t, office, "list_trips", nil)["month"]; got != e.month(t, 0) {
		t.Fatalf("the default month is reported as %v, want %s", got, e.month(t, 0))
	}
	if got := count(office, map[string]any{"month": e.month(t, -6)}); got != 0 {
		t.Fatalf("an empty month has %v trips", got)
	}
	if got := count(lead, map[string]any{"month": e.month(t, -1)}); got != 1 {
		t.Fatalf("team lead sees %v trips of the own team last month", got)
	}
	e.wantToolError(t, office, "list_trips", map[string]any{"month": "Mai"}, "JJJJ-MM")
	e.wantToolError(t, fx.Tokens["field"], "list_trips", nil, "not available")
}

// Story: mcp-schnittstelle: Abrechnung finden und genehmigen
// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestListTravelStatementsTool(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE travel_statements SET status='approved' WHERE id=$1`, fx.statementB)
	office, lead, field := fx.Tokens["office"], fx.Tokens["teamlead"], fx.Tokens["field"]

	for _, role := range []string{"office", "pdl"} {
		if got := ids(t, e.mcpJSON(t, fx.Tokens[role], "list_travel_statements", nil), "statements"); !sameSet(got, fx.statementA, fx.statementB) {
			t.Fatalf("%s sees %v", role, got)
		}
	}
	if got := ids(t, e.mcpJSON(t, lead, "list_travel_statements", nil), "statements"); !sameSet(got, fx.statementA) {
		t.Fatalf("team lead sees %v, want only Team A's %s", got, fx.statementA)
	}
	if got := ids(t, e.mcpJSON(t, field, "list_travel_statements", nil), "statements"); !sameSet(got, fx.statementA) {
		t.Fatalf("field sees %v, want only the own %s", got, fx.statementA)
	}
	if got := ids(t, e.mcpJSON(t, office, "list_travel_statements", map[string]any{"status": "submitted"}), "statements"); !sameSet(got, fx.statementA) {
		t.Fatalf("status submitted returned %v", got)
	}
	if got := ids(t, e.mcpJSON(t, office, "list_travel_statements", map[string]any{"status": "all"}), "statements"); len(got) != 2 {
		t.Fatalf("status all returned %v", got)
	}
	if got := ids(t, e.mcpJSON(t, office, "list_travel_statements", map[string]any{"month": "2030-05"}), "statements"); len(got) != 2 {
		t.Fatalf("month 2030-05 returned %v", got)
	}
	if got := ids(t, e.mcpJSON(t, office, "list_travel_statements", map[string]any{"month": "2030-04"}), "statements"); len(got) != 0 {
		t.Fatalf("month 2030-04 returned %v", got)
	}
	first := e.mcpJSON(t, office, "list_travel_statements", map[string]any{"status": "submitted"})["statements"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "employeeId", "employee", "periodStart", "periodEnd", "totalCents", "status"} {
		if first[key] == nil {
			t.Fatalf("statement lacks %s: %v", key, first)
		}
	}
	e.wantToolError(t, office, "list_travel_statements", map[string]any{"status": "offen"}, "status")
	e.wantToolError(t, office, "list_travel_statements", map[string]any{"month": "05/2030"}, "JJJJ-MM")
	e.wantToolError(t, fx.Tokens["client"], "list_travel_statements", nil, "not available")

	// The listed ID feeds approve_travel_statement and approves exactly that statement.
	e.mcpJSON(t, office, "approve_travel_statement", map[string]any{"statementId": first["id"]})
	if got := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, fx.statementA); got != "approved" {
		t.Fatalf("the listed statement is %s, want approved", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM travel_statements WHERE tenant_id=$1 AND status='approved'`, fx.ID); got != "2" {
		t.Fatalf("%s statements are approved, want only the listed one and the one approved up front", got)
	}
}

// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestListAbsencesTool(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE absences SET status='approved' WHERE id=$1`, fx.absenceB)
	office, lead, field := fx.Tokens["office"], fx.Tokens["teamlead"], fx.Tokens["field"]

	for _, role := range []string{"office", "pdl"} {
		if got := ids(t, e.mcpJSON(t, fx.Tokens[role], "list_absences", nil), "absences"); !sameSet(got, fx.absenceA, fx.absenceB) {
			t.Fatalf("%s sees %v", role, got)
		}
	}
	if got := ids(t, e.mcpJSON(t, lead, "list_absences", nil), "absences"); !sameSet(got, fx.absenceA, fx.absenceB) {
		t.Fatalf("team lead sees %v, want the absences of both teams", got)
	}
	if got := ids(t, e.mcpJSON(t, field, "list_absences", nil), "absences"); !sameSet(got, fx.absenceA) {
		t.Fatalf("field sees %v, want only the own", got)
	}
	if got := ids(t, e.mcpJSON(t, field, "list_absences", map[string]any{"employeeId": fx.teamBEmployee}), "absences"); !sameSet(got, fx.absenceA) {
		t.Fatalf("field with a foreign employeeId sees %v", got)
	}
	if got := ids(t, e.mcpJSON(t, lead, "list_absences", map[string]any{"employeeId": fx.teamBEmployee}), "absences"); !sameSet(got, fx.absenceB) {
		t.Fatalf("team lead asking for Bernd sees %v, want his absence", got)
	}

	if got := ids(t, e.mcpJSON(t, office, "list_absences", map[string]any{"status": "requested"}), "absences"); !sameSet(got, fx.absenceA) {
		t.Fatalf("status requested returned %v", got)
	}
	if got := ids(t, e.mcpJSON(t, office, "list_absences", map[string]any{"employeeName": "Bernd"}), "absences"); !sameSet(got, fx.absenceB) {
		t.Fatalf("employeeName returned %v", got)
	}
	// Both fixture absences cover 2030-06-10 and nothing else.
	for from, want := range map[string]int{"2030-06-10": 2, "2030-06-01": 2, "2030-06-11": 0} {
		got := ids(t, e.mcpJSON(t, office, "list_absences", map[string]any{"from": from, "to": "2030-06-30"}), "absences")
		if len(got) != want {
			t.Fatalf("from %s returned %v, want %d", from, got, want)
		}
	}
	if got := ids(t, e.mcpJSON(t, office, "list_absences", map[string]any{"to": "2030-06-09"}), "absences"); len(got) != 0 {
		t.Fatalf("to before the absences returned %v", got)
	}
	first := e.mcpJSON(t, office, "list_absences", map[string]any{"status": "requested"})["absences"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "employeeId", "employee", "type", "start", "end", "days", "status"} {
		if first[key] == nil {
			t.Fatalf("absence lacks %s: %v", key, first)
		}
	}
	e.wantToolError(t, office, "list_absences", map[string]any{"status": "offen"}, "status")
	e.wantToolError(t, office, "list_absences", map[string]any{"from": "2030-06-30", "to": "2030-06-01"}, "vor")
	e.wantToolError(t, office, "list_absences", map[string]any{"from": "2030-01-01", "to": "2031-06-01"}, "366 Tage")
	e.wantToolError(t, office, "list_absences", map[string]any{"from": "soon"}, "JJJJ-MM-TT")
	e.wantToolError(t, fx.Tokens["client"], "list_absences", nil, "not available")
}

// Story: mcp-schnittstelle: Urlaubskonto
// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestAbsenceBalanceTool(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=30, vacation_carryover=2, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE absences SET status='approved', days=4 WHERE id=$1`, fx.absenceA)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
		VALUES ($1,$2,'vacation','2030-07-01','2030-07-02',2)`, fx.ID, fx.EmployeeID)
	office, lead, field := fx.Tokens["office"], fx.Tokens["teamlead"], fx.Tokens["field"]
	year := map[string]any{"year": 2030}

	check := func(who string, got map[string]any) {
		t.Helper()
		want := map[string]float64{"year": 2030, "entitlement": 30, "carryover": 2, "approved": 4, "pending": 2, "remaining": 28, "available": 26}
		for key, value := range want {
			if got[key] != value {
				t.Fatalf("%s: %s = %v, want %v (%v)", who, key, got[key], value, got)
			}
		}
		if got["employeeId"] != fx.EmployeeID || got["employee"] != teamAName {
			t.Fatalf("%s: wrong employee: %v", who, got)
		}
	}
	check("field own", e.mcpJSON(t, field, "absence_balance", year))
	check("office by name", e.mcpJSON(t, office, "absence_balance", merge(year, map[string]any{"employeeName": "Erika"})))
	check("pdl by id", e.mcpJSON(t, fx.Tokens["pdl"], "absence_balance", merge(year, map[string]any{"employeeId": fx.EmployeeID})))
	check("team lead in the own team", e.mcpJSON(t, lead, "absence_balance", merge(year, map[string]any{"employeeId": fx.EmployeeID})))

	// A field user always gets the own balance, whoever the arguments name.
	check("field naming another", e.mcpJSON(t, field, "absence_balance", merge(year, map[string]any{"employeeId": fx.teamBEmployee})))
	for name, args := range map[string]map[string]any{
		"by id": {"employeeId": fx.teamBEmployee}, "by name": {"employeeName": "Bernd"},
	} {
		foreign := e.mcpJSON(t, lead, "absence_balance", merge(year, args))
		if foreign["employeeId"] != fx.teamBEmployee || foreign["entitlement"] == nil {
			t.Fatalf("team lead asking for Bernd's balance %s: %v", name, foreign)
		}
	}

	current := e.mcpJSON(t, field, "absence_balance", nil)
	if current["entitlement"] != 30.0 || current["year"] == nil {
		t.Fatalf("balance of the current year: %v", current)
	}
	// Without a name or ID and without an own employee record there is nobody to report on.
	e.wantToolError(t, office, "absence_balance", nil, "erforderlich")
	e.wantToolError(t, office, "absence_balance", map[string]any{"employeeId": fx.EmployeeID, "year": 1999}, "Jahr")
	e.wantToolError(t, fx.Tokens["client"], "absence_balance", nil, "not available")
}

// Story: mcp-schnittstelle: Kunde sieht nur Eigenes
func TestClientToolsShowOnlyTheOwnPublishedData(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := fx.Tokens["client"]
	other := e.addClient(t, fx)
	invoice := func(clientID, number, status string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, number, period_start, period_end, status, subtotal_cents, total_cents)
			VALUES ($1,$2,$3,'2030-03-01','2030-03-31',$4,5000,5000) RETURNING id::text`, fx.ID, clientID, number, status)
	}
	issued, paid := invoice(fx.ClientID, "R-1", "issued"), invoice(fx.ClientID, "R-2", "paid")
	invoice(fx.ClientID, "", "draft")
	invoice(other, "R-3", "issued")

	t.Run("list_my_invoices", func(t *testing.T) {
		if got := ids(t, e.mcpJSON(t, client, "list_my_invoices", nil), "invoices"); !sameSet(got, issued, paid) {
			t.Fatalf("client sees %v, want its issued and paid invoice and no draft or foreign one", got)
		}
		if got := ids(t, e.mcpJSON(t, client, "list_my_invoices", map[string]any{"status": "paid"}), "invoices"); !sameSet(got, paid) {
			t.Fatalf("status paid returned %v", got)
		}
		if got := ids(t, e.mcpJSON(t, client, "list_my_invoices", map[string]any{"status": "draft"}), "invoices"); len(got) != 0 {
			t.Fatalf("a client asked for drafts and got %v", got)
		}
		first := e.mcpJSON(t, client, "list_my_invoices", map[string]any{"status": "issued"})["invoices"].([]any)[0].(map[string]any)
		for _, key := range []string{"id", "number", "periodStart", "periodEnd", "status", "totalCents"} {
			if first[key] == nil {
				t.Fatalf("invoice lacks %s: %v", key, first)
			}
		}
		e.wantToolError(t, client, "list_my_invoices", map[string]any{"status": "offen"}, "status")
	})

	t.Run("list_my_visits", func(t *testing.T) {
		mine := e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 1, true)
		e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 2, false)
		e.addVisitOn(t, fx, other, fx.EmployeeID, 1, true)
		e.exec(t, `UPDATE visits SET notes='intern' WHERE id=$1`, mine)

		result := e.mcpJSON(t, client, "list_my_visits", map[string]any{"from": e.day(t, 0), "to": e.day(t, 7)})
		if got := ids(t, result, "visits"); !sameSet(got, mine) {
			t.Fatalf("client sees %v, want only its published visit %s", got, mine)
		}
		visit := result["visits"].([]any)[0].(map[string]any)
		if visit["employee"] != "Erika" || visit["notes"] != nil || visit["employeeId"] != nil {
			t.Fatalf("client visit %v, want the carer's first name and nothing internal", visit)
		}
		// The default range looks ahead, so "my next visit" works without arguments.
		if got := ids(t, e.mcpJSON(t, client, "list_my_visits", nil), "visits"); !sameSet(got, mine) {
			t.Fatalf("default range returned %v", got)
		}
		// Other clients cannot be named.
		foreign := e.mcpJSON(t, client, "list_my_visits", map[string]any{"clientId": other, "from": e.day(t, 0), "to": e.day(t, 7)})
		if got := ids(t, foreign, "visits"); !sameSet(got, mine) {
			t.Fatalf("a client naming another client sees %v", got)
		}
		e.wantToolError(t, client, "list_my_visits", map[string]any{"from": e.day(t, 0), "to": e.day(t, 40)}, "31 Tage")
	})

	t.Run("staff cannot use the client tools", func(t *testing.T) {
		for _, role := range []string{"office", "pdl", "teamlead", "field"} {
			for _, tool := range []string{"list_my_invoices", "list_my_visits"} {
				e.wantToolError(t, fx.Tokens[role], tool, nil, "not available")
			}
		}
	})

	t.Run("a client user without a client record gets an error", func(t *testing.T) {
		email := "orphan@" + fx.Slug + ".test"
		e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1,$2,$3,'Orphan','client')`, fx.ID, email, e.hash)
		login := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
		orphan := login["token"].(string)
		e.wantToolError(t, orphan, "list_my_visits", nil, "Kunde")
		e.wantToolError(t, orphan, "list_my_invoices", nil, "Kunde")
	})
}
