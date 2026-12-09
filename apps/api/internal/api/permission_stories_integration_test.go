package api

import (
	"slices"
	"testing"
)

// holdOnly gives the login of email exactly the roles keys, through the API as the office does.
func (e *itEnv) holdOnly(t *testing.T, office, email string, keys ...string) string {
	t.Helper()
	e.expect(t, 200, "PUT", "/api/v1/users/"+e.userID(t, email)+"/roles", office, map[string]any{"roles": keys})
	return e.token(t, email)
}

func (e *itEnv) newRole(t *testing.T, office, key string, permissions ...string) {
	t.Helper()
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{
		"key": key, "name": key, "kind": "personal", "permissions": permissions})
}

func (e *itEnv) invoiceWith(t *testing.T, fx tenantFx, status string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status)
		VALUES ($1,$2,'2026-03-01','2026-03-31',$3) RETURNING id::text`, fx.ID, fx.ClientID, status)
}

func listedIDs(t *testing.T, list map[string]any) []string {
	t.Helper()
	var ids []string
	for _, item := range list["items"].([]any) {
		ids = append(ids, item.(map[string]any)["id"].(string))
	}
	return ids
}

// publishedVisit plans a published visit of the employee.
func (e *itEnv) publishedVisit(t *testing.T, fx tenantFx, employeeID string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents, published_at)
		VALUES ($1,$2,$3,$4,now() + interval '1 day', now() + interval '1 day 1 hour','planned',3000, now()) RETURNING id::text`,
		fx.ID, fx.ClientID, employeeID, fx.ServiceID)
}

// Story: module-und-berechtigungen: Wieder einschalten
func TestSwitchedOffModuleKeepsItsData(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	invoice := e.invoiceWith(t, fx, "issued")
	off, on := map[string]any{"enabled": false}, map[string]any{"enabled": true}

	if !slices.Contains(listedIDs(t, e.expect(t, 200, "GET", "/api/v1/invoices", office, nil)), invoice) {
		t.Fatal("the invoice is not listed before switching off")
	}
	e.expect(t, 200, "PUT", "/api/v1/modules/mahnwesen", office, off)
	e.expect(t, 200, "PUT", "/api/v1/modules/buchhaltungsexport", office, off)
	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, off)
	e.expect(t, 404, "GET", "/api/v1/invoices/"+invoice, office, nil)
	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE id=$1`, invoice); n != "1" {
		t.Fatalf("switching off removed the invoice: %s rows", n)
	}

	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, on)
	if !slices.Contains(listedIDs(t, e.expect(t, 200, "GET", "/api/v1/invoices", office, nil)), invoice) {
		t.Error("the invoice is gone after switching on again")
	}
	e.expect(t, 200, "GET", "/api/v1/invoices/"+invoice, office, nil)
}

// Story: module-und-berechtigungen: Neues Modul mit ausgeschalteter Voraussetzung
func TestNewModuleStaysOffWhileItsPrerequisiteIsOff(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	// The tenant switched abrechnung off before the release that adds mahnwesen,
	// so mahnwesen is not among its disabled modules.
	e.exec(t, `UPDATE tenants SET disabled_modules='{abrechnung}' WHERE id=$1`, fx.ID)

	if states := e.moduleStates(t, office); states["mahnwesen"] || states["abrechnung"] {
		t.Fatalf("states %v, want mahnwesen and abrechnung off", states)
	}
	e.expect(t, 404, "GET", "/api/v1/dunning", office, nil)

	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, map[string]any{"enabled": true})
	if states := e.moduleStates(t, office); !states["mahnwesen"] {
		t.Errorf("states %v, want mahnwesen on with its prerequisite", states)
	}
	e.expect(t, 200, "GET", "/api/v1/dunning", office, nil)
}

// Story: module-und-berechtigungen: Berechtigung fehlt
func TestMissingPermissionRefusesAndChangesNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	invoice := e.invoiceWith(t, fx, "draft")
	e.newRole(t, office, "nurlesen", "rechnungen.lesen:alle")
	reader := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "nurlesen")

	e.expect(t, 200, "GET", "/api/v1/invoices/"+invoice, reader, nil)
	e.expect(t, 403, "POST", "/api/v1/invoices/"+invoice+"/issue", reader, nil)
	if got := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, invoice); got != "draft" {
		t.Errorf("invoice is %q after the refused issue, want draft", got)
	}
}

// Story: module-und-berechtigungen: Rolle Abrechnungskraft
func TestBillingClerkRoleBillsButDoesNotPlan(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	invoice := e.invoiceWith(t, fx, "draft")
	e.newRole(t, office, "abrechnungskraft", "rechnungen.lesen:alle", "rechnungen.ausstellen")
	clerk := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "abrechnungskraft")

	if !slices.Contains(listedIDs(t, e.expect(t, 200, "GET", "/api/v1/invoices", clerk, nil)), invoice) {
		t.Error("the clerk does not see the invoice")
	}
	if status, _ := e.call(t, "POST", "/api/v1/invoices/"+invoice+"/issue", clerk, nil); status == 403 {
		t.Error("the clerk may not issue invoices")
	}
	e.expect(t, 403, "GET", "/api/v1/schedule", clerk, nil)
	e.expect(t, 403, "POST", "/api/v1/schedule/publish", clerk, map[string]any{})
}

// Story: module-und-berechtigungen: Reichweite eigene
func TestOwnScopeListsOnlyPublishedVisitsOfTheLinkedPerson(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	other := e.addEmployee(t, fx.ID, "Team A")
	own := e.publishedVisit(t, fx, fx.EmployeeID)
	foreign := e.publishedVisit(t, fx, other)
	draft := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,now() + interval '2 day', now() + interval '2 day 1 hour','planned',3000) RETURNING id::text`,
		fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID)
	e.newRole(t, office, "eigene", "einsaetze.lesen:eigene")
	token := e.holdOnly(t, office, "field@"+fx.Slug+".test", "eigene")

	got := listedIDs(t, e.expect(t, 200, "GET", "/api/v1/visits", token, nil))
	if !slices.Equal(got, []string{own}) {
		t.Errorf("visits %v, want only %s (not %s or the unpublished %s)", got, own, foreign, draft)
	}
}

// Story: module-und-berechtigungen: Reichweite team
func TestTeamScopeTreatsVisitsOutsideTheTeamsAsMissing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	inTeam := e.publishedVisit(t, fx, fx.EmployeeID)
	outside := e.publishedVisit(t, fx, e.addEmployee(t, fx.ID, "Team B"))
	// The system role of a team lead reads every team; a role of the tenant can still confine reading to the team.
	e.newRole(t, fx.Tokens["office"], "teamsicht", "einsaetze.lesen:team")
	lead := e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "teamsicht")

	e.expect(t, 200, "GET", "/api/v1/visits/"+inTeam, lead, nil)
	e.expect(t, 404, "GET", "/api/v1/visits/"+outside, lead, nil)
	e.expect(t, 200, "GET", "/api/v1/visits/"+outside, fx.Tokens["office"], nil)
}

// Story: module-und-berechtigungen: Weiteste Reichweite
func TestWidestScopeOfSeveralRolesWins(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	ownEmployee := e.addEmployee(t, fx.ID, "Team B")
	inTeam := e.publishedVisit(t, fx, fx.EmployeeID)
	own := e.publishedVisit(t, fx, ownEmployee)
	foreign := e.publishedVisit(t, fx, e.addEmployee(t, fx.ID, "Team B"))
	// The team lead drives visits herself, as an employee of another team.
	e.exec(t, `UPDATE users SET employee_id=$2 WHERE email=$1`, "teamlead@"+fx.Slug+".test", ownEmployee)
	e.newRole(t, office, "eigene", "einsaetze.lesen:eigene")
	e.newRole(t, office, "teamsicht", "einsaetze.lesen:team")
	lead := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "eigene", "teamsicht")

	got := listedIDs(t, e.expect(t, 200, "GET", "/api/v1/visits", lead, nil))
	if !slices.Contains(got, inTeam) || !slices.Contains(got, own) || slices.Contains(got, foreign) {
		t.Errorf("visits %v, want those of the team (%s) and her own (%s) but not %s", got, inTeam, own, foreign)
	}
	permissions := stringsOf(t, e.expect(t, 200, "GET", "/api/v1/me", lead, nil), "permissions")
	if !slices.Contains(permissions, "einsaetze.lesen:team") || slices.Contains(permissions, "einsaetze.lesen:eigene") {
		t.Errorf("permissions %v, want einsaetze.lesen at the team scope only", permissions)
	}
}

// Story: module-und-berechtigungen: Werkzeuge nach Rechten
func TestToolListFollowsPermissionsAndModules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "nurlesen", "rechnungen.lesen:alle")
	reader := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "nurlesen")

	_, body, _ := e.mcpRaw(reader, toolsList)
	if got := toolNamesIn(body); !slices.Equal(slices.Sorted(slices.Values(got)), []string{"list_open_invoices", "whoami"}) {
		t.Errorf("tools %v, want list_open_invoices and whoami", got)
	}

	e.expect(t, 200, "PUT", "/api/v1/modules/mahnwesen", office, map[string]any{"enabled": false})
	e.expect(t, 200, "PUT", "/api/v1/modules/buchhaltungsexport", office, map[string]any{"enabled": false})
	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, map[string]any{"enabled": false})
	_, body, _ = e.mcpRaw(reader, toolsList)
	if got := toolNamesIn(body); !slices.Equal(got, []string{"whoami"}) {
		t.Errorf("tools with abrechnung off %v, want whoami only", got)
	}
}
