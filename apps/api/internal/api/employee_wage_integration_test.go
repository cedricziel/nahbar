package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func wagesPath(id string) string { return "/api/v1/employees/" + id + "/wages" }

func wageItems(t *testing.T, e *itEnv, token, employeeID string) []any {
	t.Helper()
	items, _ := e.expect(t, 200, "GET", wagesPath(employeeID), token, nil)["items"].([]any)
	return items
}

// Story: lohn-und-befristung: Stundenlohn erfassen
// Story: lohn-und-befristung: Lohnerhöhung ab einem Datum
// Story: lohn-und-befristung: Monatsgehalt statt Stundenlohn
func TestEmployeeWageHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := wagesPath(fx.EmployeeID)
	today := time.Now().Format("2006-01-02")

	t.Run("an hourly wage becomes the current wage", func(t *testing.T) {
		e.expect(t, 201, "POST", path, office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1500})
		wage, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) || wage["monthlyCents"] != nil || wage["validFrom"] != "2020-01-01" {
			t.Fatalf("currentWage = %v", wage)
		}
	})

	t.Run("a raise applies from its date, newest first in the history", func(t *testing.T) {
		e.expect(t, 201, "POST", path, office, map[string]any{"validFrom": "2999-04-01", "hourlyCents": 1560})
		items := wageItems(t, e, office, fx.EmployeeID)
		if len(items) != 2 || items[0].(map[string]any)["hourlyCents"] != float64(1560) {
			t.Fatalf("history = %v", items)
		}
		wage, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) {
			t.Errorf("future raise already current: %v", wage)
		}
		if got := e.scalar(t, `SELECT hourly_cents::text FROM employee_wages WHERE employee_id=$1 AND valid_from <= '2999-03-31' ORDER BY valid_from DESC LIMIT 1`, fx.EmployeeID); got != "1500" {
			t.Errorf("wage on 2999-03-31 = %s", got)
		}
	})

	t.Run("the same date replaces the entry", func(t *testing.T) {
		e.expect(t, 201, "POST", path, office, map[string]any{"validFrom": "2999-04-01", "hourlyCents": 1600})
		items := wageItems(t, e, office, fx.EmployeeID)
		if len(items) != 2 || items[0].(map[string]any)["hourlyCents"] != float64(1600) {
			t.Fatalf("history = %v", items)
		}
	})

	t.Run("a monthly salary without an hourly wage", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		e.expect(t, 201, "POST", wagesPath(other), office, map[string]any{"validFrom": today, "monthlyCents": 55600})
		wage, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+other, office, nil)["currentWage"].(map[string]any)
		if wage["monthlyCents"] != float64(55600) || wage["hourlyCents"] != nil {
			t.Fatalf("currentWage = %v", wage)
		}
	})

	t.Run("the wages of an unknown employee are 404", func(t *testing.T) {
		e.expect(t, 404, "GET", wagesPath("00000000-0000-0000-0000-000000000001"), office, nil)
		e.expect(t, 404, "POST", wagesPath("00000000-0000-0000-0000-000000000001"), office, map[string]any{"validFrom": today, "hourlyCents": 1500})
	})

	t.Run("a deleted entry leaves the history", func(t *testing.T) {
		id, _ := wageItems(t, e, office, fx.EmployeeID)[0].(map[string]any)["id"].(string)
		e.expect(t, 204, "DELETE", path+"/"+id, office, nil)
		if n := len(wageItems(t, e, office, fx.EmployeeID)); n != 1 {
			t.Errorf("%d entries after the delete", n)
		}
	})

	t.Run("the change history names the user and the amount", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/changes?entity=employee_wage", office, nil)
		items, _ := out["items"].([]any)
		if len(items) == 0 {
			t.Fatalf("no history entries: %v", out)
		}
		first, _ := items[0].(map[string]any)
		raw := fmt.Sprint(first)
		if !strings.Contains(raw, "office") || !strings.Contains(raw, "hourly_cents") {
			t.Errorf("entry lacks user or amount: %s", raw)
		}
	})
}

// Story: lohn-und-befristung: Lohn ohne Betrag
func TestEmployeeWageNeedsAnAmount(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, body := range map[string]map[string]any{
		"no amount":    {"validFrom": "2027-01-01"},
		"zero hourly":  {"validFrom": "2027-01-01", "hourlyCents": 0},
		"zero monthly": {"validFrom": "2027-01-01", "monthlyCents": 0},
		"both zero":    {"validFrom": "2027-01-01", "hourlyCents": 0, "monthlyCents": 0},
	} {
		t.Run(name, func(t *testing.T) {
			got, out := e.call(t, "POST", wagesPath(fx.EmployeeID), office, body)
			if got != 400 || out["message"] != "Bitte einen Stundenlohn oder ein Monatsgehalt angeben" {
				t.Fatalf("status %d: %v", got, out)
			}
		})
	}
	if n := len(wageItems(t, e, office, fx.EmployeeID)); n != 0 {
		t.Errorf("%d entries saved", n)
	}
}

// Story: lohn-und-befristung: Lohn nur für Berechtigte
func TestWagesAreVisibleOnlyWithThePermission(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1500})
	colleague := e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 201, "POST", wagesPath(colleague), office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1700})

	// The PDL reads wages since lohn-zulage-und-einsicht; a login whose role
	// lacks verguetung.lesen but may read the history and run the export stands in.
	e.exec(t, `INSERT INTO roles (tenant_id, key, name, kind, permissions)
		VALUES ($1, 'ohne-lohn', 'Ohne Lohn', 'personal', '{datenschutz.verwalten,aenderungen.lesen,mitarbeitende.lesen:alle}')`, fx.ID)
	noWageEmail := "pdl@" + fx.Slug + ".test"
	e.exec(t, `DELETE FROM user_roles WHERE user_id = (SELECT id FROM users WHERE email=$1)`, noWageEmail)
	e.assignRole(t, fx, noWageEmail, "ohne-lohn")
	noWage := e.token(t, noWageEmail)

	hasWage := func(out map[string]any) bool { _, ok := out["currentWage"]; return ok }

	t.Run("roles with the permission", func(t *testing.T) {
		if !hasWage(e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)) {
			t.Error("the office role does not see currentWage")
		}
		for _, item := range e.expect(t, 200, "GET", "/api/v1/employees", office, nil)["items"].([]any) {
			if !hasWage(item.(map[string]any)) {
				t.Errorf("list item without currentWage: %v", item)
			}
		}
	})

	for _, role := range []string{"field", "client"} {
		t.Run(role+" gets no wage data", func(t *testing.T) {
			token := fx.Tokens[role]
			for _, path := range []string{wagesPath(fx.EmployeeID), wagesPath(colleague)} {
				e.expect(t, 403, "GET", path, token, nil)
				e.expect(t, 403, "POST", path, token, map[string]any{"validFrom": "2027-01-01", "hourlyCents": 9900})
			}
			e.expect(t, 403, "DELETE", wagesPath(fx.EmployeeID)+"/00000000-0000-0000-0000-000000000001", token, nil)
		})
	}

	t.Run("a carer sees neither the own nor a colleague's wage", func(t *testing.T) {
		field := fx.Tokens["field"]
		if hasWage(e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, field, nil)) {
			t.Error("the carer sees the own wage")
		}
		e.expect(t, 403, "GET", "/api/v1/employees/"+colleague, field, nil)
		e.expect(t, 403, "GET", "/api/v1/employees", field, nil)
	})

	t.Run("the data access export holds the wages only for callers who may read them", func(t *testing.T) {
		export := func(token string) string {
			req := httptest.NewRequest("GET", "/api/v1/employees/"+fx.EmployeeID+"/export", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			e.handler.ServeHTTP(rec, req)
			if rec.Code != 200 {
				t.Fatalf("export status %d", rec.Code)
			}
			zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, f := range zr.File {
				names = append(names, f.Name)
			}
			return strings.Join(names, ",")
		}
		if got := export(office); !strings.Contains(got, "verguetung.json") {
			t.Errorf("office export lacks verguetung.json: %s", got)
		}
		if got := export(noWage); strings.Contains(got, "verguetung.json") {
			t.Errorf("an export without verguetung.lesen holds the wages: %s", got)
		}
	})

	t.Run("the change history of a wage is hidden from callers without the permission", func(t *testing.T) {
		id := wageItems(t, e, office, fx.EmployeeID)[0].(map[string]any)["id"].(string)
		e.expect(t, 200, "GET", "/api/v1/history/employee_wage/"+id, office, nil)
		e.expect(t, 404, "GET", "/api/v1/history/employee_wage/"+id, noWage, nil)
		e.expect(t, 404, "GET", "/api/v1/history/employee_wage/"+id+"/1", noWage, nil)
		out := e.expect(t, 200, "GET", "/api/v1/changes?limit=200", noWage, nil)
		if raw := fmt.Sprint(out); strings.Contains(raw, "employee_wage") || strings.Contains(raw, "hourly") {
			t.Errorf("the pdl change log shows wages: %s", raw)
		}
	})

	// An import writes one event and the wage entries of its employees in one
	// transaction, so the wages travel with an event the PDL may see.
	t.Run("wages imported with employees stay out of the event the import wrote", func(t *testing.T) {
		const secret = 7654321
		e.expect(t, 200, "POST", "/api/v1/import/employees", office, importPayload("lohn.csv",
			"Nachname;Vorname;E-Mail;Stundenlohn\nGeheimlohn;Ida;geheimlohn@example.test;76543,21\n",
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "hourlyWage": "Stundenlohn"}, ""))
		wageVisible := func(token, query string) bool {
			raw := fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?limit=200"+query, token, nil))
			return strings.Contains(raw, fmt.Sprint(secret)) || strings.Contains(raw, "employee_wage")
		}
		if !wageVisible(office, "") {
			t.Fatal("setup: the office change log does not show the imported wage")
		}
		// A filter must not find the event through the wage it wrote either.
		for _, query := range []string{"", "&entity=employee_wage", "&op=create", "&entity=employee"} {
			if wageVisible(noWage, query) {
				t.Errorf("the pdl change log %q shows the imported wage", query)
			}
		}
		if out := e.expect(t, 200, "GET", "/api/v1/changes?entity=employee_wage", noWage, nil); len(out["items"].([]any)) != 0 {
			t.Errorf("the pdl finds events by the wage entity: %v", out["items"])
		}
		for _, role := range []string{"pdl", "office"} {
			feed, isErr := e.callTool(t, map[string]string{"pdl": noWage, "office": office}[role], "list_changes", map[string]any{"limit": 200})
			if isErr {
				continue // the role has no change log tool at all
			}
			if raw := fmt.Sprint(feed); strings.Contains(raw, fmt.Sprint(secret)) || strings.Contains(raw, "employee_wage") {
				t.Errorf("the list_changes tool shows the wage to %s: %s", role, raw)
			}
		}
	})

	t.Run("the permissions go to the roles the design names", func(t *testing.T) {
		for _, role := range []struct {
			key  string
			want bool
		}{{"buero", true}, {"geschaeftsfuehrung", true}, {"verwaltung", true},
			{"pdl", false}, {"teamleitung", false}, {"betreuungskraft", false}, {"kunde", false}} {
			if got := systemRoleGrantsMap[role.key].has("verguetung.bearbeiten"); got != role.want {
				t.Errorf("role %s edits wages = %v, want %v", role.key, got, role.want)
			}
		}
		for key, want := range map[string]Scope{"buero": ScopeAll, "geschaeftsfuehrung": ScopeAll, "verwaltung": ScopeAll,
			"pdl": ScopeAll, "teamleitung": ScopeTeam, "betreuungskraft": ScopeNone, "kunde": ScopeNone} {
			if got := systemRoleGrantsMap[key].scope("verguetung.lesen"); got != want {
				t.Errorf("role %s reads wages at scope %v, want %v", key, got, want)
			}
		}
	})
}

// Story: lohn-und-befristung: Befristung erfassen
// Story: lohn-und-befristung: Befristung vor dem Eintritt
func TestEmployeeContractEnd(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/employees/" + fx.EmployeeID
	e.exec(t, `UPDATE employees SET start_date='2025-02-01' WHERE id=$1`, fx.EmployeeID)

	t.Run("saved without touching the exit date", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", path, office, map[string]any{"contractEnd": "2027-01-31"})
		if got, _ := out["contractEnd"].(string); !strings.HasPrefix(got, "2027-01-31") {
			t.Errorf("contractEnd = %v", out["contractEnd"])
		}
		if out["exitDate"] != nil {
			t.Errorf("exitDate = %v", out["exitDate"])
		}
		if out = e.expect(t, 200, "PUT", path, office, map[string]any{"team": "Team A"}); out["contractEnd"] == nil {
			t.Error("contractEnd lost on an unrelated update")
		}
	})

	t.Run("before the start is refused", func(t *testing.T) {
		got, out := e.call(t, "PUT", path, office, map[string]any{"contractEnd": "2024-12-31"})
		if got != 422 {
			t.Fatalf("status %d: %v", got, out)
		}
		if fields, _ := out["fields"].(map[string]any); fields["contractEnd"] != "before_start" {
			t.Errorf("fields = %v", out["fields"])
		}
		e.expect(t, 422, "PUT", path, office, map[string]any{"contractEnd": "31.01.2027"})
	})

	t.Run("an explicit null clears it", func(t *testing.T) {
		if out := e.expect(t, 200, "PUT", path, office, map[string]any{"contractEnd": nil}); out["contractEnd"] != nil {
			t.Errorf("contractEnd = %v", out["contractEnd"])
		}
	})
}

// Story: lohn-und-befristung: Serie über die Befristung hinaus
func TestContractEndWarnsButDoesNotBlockPlanning(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	day := func(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }
	end := time.Now().AddDate(0, 0, 10)
	e.exec(t, `UPDATE employees SET contract_end=$2 WHERE id=$1`, fx.EmployeeID, end.Format("2006-01-02"))
	want := "Die Befristung von Erika endet am " + end.Format("02.01.2006")

	t.Run("an open-ended series is saved with a warning", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil))
		if w := stringsOf(t, out, "warnings"); !anyContains(w, want) {
			t.Fatalf("warnings %v, want %q", w, want)
		}
	})
	t.Run("a series ending after the contract end warns", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office,
			assignmentBody(fx, fx.EmployeeID, 2, "09:00", "10:00", map[string]any{"validTo": day(30)}))
		if w := stringsOf(t, out, "warnings"); !anyContains(w, want) {
			t.Fatalf("warnings %v, want %q", w, want)
		}
	})
	t.Run("a substitution after the contract end warns and is saved", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','planned',3000) RETURNING id::text`,
			fx.ID, fx.ClientID, other, fx.ServiceID, time.Now().AddDate(0, 0, 14))
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fx.EmployeeID})
		if w := stringsOf(t, out, "warnings"); !anyContains(w, want) {
			t.Fatalf("warnings %v, want %q", w, want)
		}
	})
	t.Run("a series ending on the contract end does not warn", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office,
			assignmentBody(fx, fx.EmployeeID, 3, "09:00", "10:00", map[string]any{"validTo": end.Format("2006-01-02")}))
		if w := stringsOf(t, out, "warnings"); anyContains(w, "Befristung") {
			t.Fatalf("warnings %v", w)
		}
	})
}

// Wages are Beschäftigtendaten; the erasure of the employee deletes them and
// the contract end, in the table and in the change history.
func TestErasingAnEmployeeDeletesWagesAndContractEnd(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1500})
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"contractEnd": "2999-01-31"})
	// A completed visit makes the employee an archive case, so the row stays.
	e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, 0, -3), 60)
	history := `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_wage'`
	if e.scalar(t, history, fx.ID) == "0" {
		t.Fatal("setup: the change history holds no wage")
	}

	e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", office, map[string]string{"confirmName": "Erika Muster"})

	if got := e.scalar(t, `SELECT count(*)::text FROM employee_wages WHERE tenant_id=$1`, fx.ID); got != "0" {
		t.Errorf("%s wage entries remain", got)
	}
	if got := e.scalar(t, history, fx.ID); got != "0" {
		t.Errorf("%s wage history entries remain", got)
	}
	if got := e.scalar(t, `SELECT (archived_at IS NOT NULL)::text FROM employees WHERE id=$1`, fx.EmployeeID); got != "true" {
		t.Fatal("setup: the employee was deleted, not archived")
	}
	if got := e.scalar(t, `SELECT (contract_end IS NULL)::text FROM employees WHERE id=$1`, fx.EmployeeID); got != "true" {
		t.Error("contract_end is still set")
	}
}

// Story: lohn-und-befristung: Grundlohn mit Zulage § 45b
func TestAWageSplitsTheBaseWageFromTheAllowance(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	saved := e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office,
		map[string]any{"validFrom": "2025-02-01", "hourlyCents": 1450, "allowance45bCents": 50})
	if saved["hourlyCents"] != float64(1450) || saved["allowance45bCents"] != float64(50) || saved["totalHourlyCents"] != float64(1500) {
		t.Errorf("the saved wage = %v, want 1450 + 50 = 1500", saved)
	}
	current, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)["currentWage"].(map[string]any)
	if current["hourlyCents"] != float64(1450) || current["allowance45bCents"] != float64(50) || current["totalHourlyCents"] != float64(1500) {
		t.Errorf("currentWage = %v, want 1450 + 50 = 1500", current)
	}
	entry, _ := wageItems(t, e, office, fx.EmployeeID)[0].(map[string]any)
	if entry["allowance45bCents"] != float64(50) || entry["totalHourlyCents"] != float64(1500) {
		t.Errorf("the history entry = %v", entry)
	}

	t.Run("the same day replaces the allowance", func(t *testing.T) {
		e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office,
			map[string]any{"validFrom": "2025-02-01", "hourlyCents": 1450})
		entry, _ := wageItems(t, e, office, fx.EmployeeID)[0].(map[string]any)
		if entry["allowance45bCents"] != nil || entry["totalHourlyCents"] != float64(1450) {
			t.Errorf("the entry keeps the allowance: %v", entry)
		}
	})
}

// Story: lohn-und-befristung: Kraft ohne Zulage
func TestAWageWithoutAnAllowanceTotalsTheBaseWage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, allowance := range map[string]any{"absent": nil, "zero": 0} {
		t.Run(name, func(t *testing.T) {
			body := map[string]any{"validFrom": "2025-02-01", "hourlyCents": 1450}
			if allowance != nil {
				body["allowance45bCents"] = allowance
			}
			saved := e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office, body)
			if saved["allowance45bCents"] != nil || saved["totalHourlyCents"] != float64(1450) {
				t.Errorf("the saved wage = %v, want no allowance and a total of 1450", saved)
			}
			current, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)["currentWage"].(map[string]any)
			if current["allowance45bCents"] != nil || current["totalHourlyCents"] != float64(1450) {
				t.Errorf("currentWage = %v", current)
			}
		})
	}
	t.Run("a monthly salary has no hourly total", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		saved := e.expect(t, 201, "POST", wagesPath(other), office, map[string]any{"validFrom": "2025-02-01", "monthlyCents": 55600})
		if saved["totalHourlyCents"] != nil || saved["allowance45bCents"] != nil {
			t.Errorf("the saved wage = %v", saved)
		}
	})
}

// Story: lohn-und-befristung: Zulage nur mit Stundenlohn
func TestAnAllowanceNeedsAnHourlyWage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, body := range map[string]map[string]any{
		"monthly salary":       {"validFrom": "2025-02-01", "monthlyCents": 55600, "allowance45bCents": 50},
		"zero hourly":          {"validFrom": "2025-02-01", "monthlyCents": 55600, "hourlyCents": 0, "allowance45bCents": 50},
		"allowance on its own": {"validFrom": "2025-02-01", "allowance45bCents": 50},
	} {
		t.Run(name, func(t *testing.T) {
			got, out := e.call(t, "POST", wagesPath(fx.EmployeeID), office, body)
			fields, _ := out["fields"].(map[string]any)
			if got != 422 || fields["allowance45bCents"] != "needs_hourly" ||
				out["message"] != "Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn" {
				t.Fatalf("status %d: %v", got, out)
			}
		})
	}
	if n := len(wageItems(t, e, office, fx.EmployeeID)); n != 0 {
		t.Errorf("%d entries saved", n)
	}
}
