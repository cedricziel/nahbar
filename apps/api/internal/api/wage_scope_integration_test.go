package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

// wageScopeFx is a tenant with a wage for an employee of Team A (the team of the
// team lead) and one of Team B.
type wageScopeFx struct {
	tenantFx
	inA, inB         string
	wageInA, wageInB string
}

func (e *itEnv) newWageScopeFx(t *testing.T) wageScopeFx {
	t.Helper()
	fx := wageScopeFx{tenantFx: e.newTenant(t)}
	fx.inA, fx.inB = fx.EmployeeID, e.addEmployee(t, fx.ID, "Team B")
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", wagesPath(fx.inA), office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1500})
	e.expect(t, 201, "POST", wagesPath(fx.inB), office, map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1700})
	fx.wageInA = wageItems(t, e, office, fx.inA)[0].(map[string]any)["id"].(string)
	fx.wageInB = wageItems(t, e, office, fx.inB)[0].(map[string]any)["id"].(string)
	return fx
}

// withRole gives the login of the template role the single custom role and returns its new token.
func (e *itEnv) withRole(t *testing.T, fx tenantFx, login, key string, permissions ...string) string {
	t.Helper()
	e.exec(t, `INSERT INTO roles (tenant_id, key, name, kind, permissions) VALUES ($1, $2, $2, 'personal', $3)`, fx.ID, key, permissions)
	email := login + "@" + fx.Slug + ".test"
	e.exec(t, `DELETE FROM user_roles WHERE user_id = (SELECT id FROM users WHERE email=$1)`, email)
	e.assignRole(t, fx, email, key)
	return e.token(t, email)
}

func employeeWage(t *testing.T, e *itEnv, token, id string) (map[string]any, bool) {
	t.Helper()
	wage, ok := e.expect(t, 200, "GET", "/api/v1/employees/"+id, token, nil)["currentWage"].(map[string]any)
	return wage, ok
}

// Story: lohn-und-befristung: PDL sieht alle Löhne
func TestThePDLSeesEveryWageButMayNotChangeThem(t *testing.T) {
	e := newEnv(t)
	fx := e.newWageScopeFx(t)
	pdl := fx.Tokens["pdl"]

	for id, cents := range map[string]float64{fx.inA: 1500, fx.inB: 1700} {
		if wage, ok := employeeWage(t, e, pdl, id); !ok || wage["hourlyCents"] != cents {
			t.Errorf("the PDL sees the wage %v of %s, want %v", wage, id, cents)
		}
		if items := wageItems(t, e, pdl, id); len(items) != 1 {
			t.Errorf("the PDL sees %d wage entries of %s, want 1", len(items), id)
		}
		e.expect(t, 403, "POST", wagesPath(id), pdl, map[string]any{"validFrom": "2027-01-01", "hourlyCents": 9900})
	}
	for _, item := range e.expect(t, 200, "GET", "/api/v1/employees", pdl, nil)["items"].([]any) {
		if _, ok := item.(map[string]any)["currentWage"]; !ok {
			t.Errorf("the PDL list lacks the wage: %v", item)
		}
	}
	e.expect(t, 200, "GET", "/api/v1/history/employee_wage/"+fx.wageInB, pdl, nil)
	if raw := fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?entity=employee_wage&limit=50", pdl, nil)); !strings.Contains(raw, fx.wageInA) || !strings.Contains(raw, fx.wageInB) {
		t.Errorf("the PDL change log lacks wage entries: %s", raw)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_wages WHERE tenant_id=$1`, fx.ID); n != "2" {
		t.Errorf("%s wage entries after the refused saves, want 2", n)
	}
}

// Story: lohn-und-befristung: Teamleitung sieht die Löhne ihres Teams
func TestATeamLeadSeesTheWagesOfTheOwnTeamOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newWageScopeFx(t)
	lead := fx.Tokens["teamlead"]

	if wage, ok := employeeWage(t, e, lead, fx.inA); !ok || wage["hourlyCents"] != 1500.0 {
		t.Errorf("the team lead sees the wage %v of the own team, want 1500", wage)
	}
	if wage, ok := employeeWage(t, e, lead, fx.inB); ok {
		t.Errorf("the team lead sees the wage %v of Team B", wage)
	}
	if items := wageItems(t, e, lead, fx.inA); len(items) != 1 {
		t.Errorf("the team lead sees %d wage entries of the own team, want 1", len(items))
	}
	e.expect(t, 403, "GET", wagesPath(fx.inB), lead, nil)
	for _, id := range []string{fx.inA, fx.inB} {
		e.expect(t, 403, "POST", wagesPath(id), lead, map[string]any{"validFrom": "2027-01-01", "hourlyCents": 9900})
	}
	for _, item := range e.expect(t, 200, "GET", "/api/v1/employees", lead, nil)["items"].([]any) {
		row := item.(map[string]any)
		_, has := row["currentWage"]
		if want := row["team"] == "Team A"; has != want {
			t.Errorf("the list shows the wage of %v in %v: %v, want %v", row["id"], row["team"], has, want)
		}
	}
}

func TestATeamLeadWithoutATeamSeesNoWage(t *testing.T) {
	e := newEnv(t)
	fx := e.newWageScopeFx(t)
	e.exec(t, `UPDATE employees SET team='' WHERE id=$1`, fx.inB)
	e.exec(t, `UPDATE users SET team='' WHERE email=$1`, "teamlead@"+fx.Slug+".test")
	lead := e.token(t, "teamlead@"+fx.Slug+".test")
	for _, id := range []string{fx.inA, fx.inB} {
		if wage, ok := employeeWage(t, e, lead, id); ok {
			t.Errorf("a team lead without a team sees the wage %v of %s", wage, id)
		}
		e.expect(t, 403, "GET", wagesPath(id), lead, nil)
	}
}

// The reach per employee also holds for the change log, the history of a wage
// and the data access export.
func TestTheTeamScopeOfWagesHoldsInChangeLogHistoryAndExport(t *testing.T) {
	e := newEnv(t)
	fx := e.newWageScopeFx(t)
	reader := e.withRole(t, fx.tenantFx, "teamlead", "lohn-team",
		"aenderungen.lesen", "datenschutz.verwalten", "mitarbeitende.lesen:alle", "verguetung.lesen:team")

	feed := fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?limit=200", reader, nil))
	if !strings.Contains(feed, fx.wageInA) || strings.Contains(feed, fx.wageInB) {
		t.Errorf("the change log shows the wage of Team A %v and of Team B %v, want only Team A",
			strings.Contains(feed, fx.wageInA), strings.Contains(feed, fx.wageInB))
	}
	filtered := fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?entity=employee_wage&limit=200", reader, nil))
	if strings.Contains(filtered, fx.wageInB) || strings.Contains(filtered, "1700") {
		t.Errorf("filtering for wages finds Team B: %s", filtered)
	}
	e.expect(t, 200, "GET", "/api/v1/history/employee_wage/"+fx.wageInA, reader, nil)
	e.expect(t, 404, "GET", "/api/v1/history/employee_wage/"+fx.wageInB, reader, nil)
	e.expect(t, 404, "GET", "/api/v1/history/employee_wage/"+fx.wageInB+"/1", reader, nil)

	files := func(id string) string {
		req := httptest.NewRequest("GET", "/api/v1/employees/"+id+"/export", nil)
		req.Header.Set("Authorization", "Bearer "+reader)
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
	if got := files(fx.inA); !strings.Contains(got, "verguetung.json") {
		t.Errorf("the export of Team A lacks the wages: %s", got)
	}
	if got := files(fx.inB); strings.Contains(got, "verguetung.json") {
		t.Errorf("the export of Team B holds the wages: %s", got)
	}
}
