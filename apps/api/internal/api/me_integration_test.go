package api

import (
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/auth"
)

func TestMeDescribesRolesPermissionsAndModules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	me := e.expect(t, 200, "GET", "/api/v1/me", fx.Tokens["teamlead"], nil)
	if _, ok := me["role"]; ok {
		t.Errorf("/me still carries role: %v", me)
	}
	for _, field := range []string{"employeeId", "clientId"} {
		if v, ok := me[field]; !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", field, v, ok)
		}
	}
	if me["kind"] != "personal" {
		t.Errorf("kind %v", me["kind"])
	}
	roles := me["roles"].([]any)
	if len(roles) != 1 || roles[0].(map[string]any)["key"] != "teamleitung" ||
		roles[0].(map[string]any)["name"] != "Teamleitung" || roles[0].(map[string]any)["system"] != true {
		t.Errorf("roles %v", roles)
	}
	perms := stringsOf(t, me, "permissions")
	for _, want := range []string{"einsaetze.lesen:alle", "dienstplan.lesen:alle", "abwesenheiten.lesen:alle", "uebersicht.lesen:alle", "dienstplan.bearbeiten:team", "einsaetze.umplanen:team", "feiertage.lesen"} {
		if !slices.Contains(perms, want) {
			t.Errorf("permissions lack %s: %v", want, perms)
		}
	}
	if slices.Contains(perms, "rechnungen.ausstellen") {
		t.Errorf("teamleitung may issue invoices: %v", perms)
	}
	if got := stringsOf(t, me, "modules"); !slices.Equal(got, activeModules(nil)) || len(got) != len(modules) {
		t.Errorf("modules %v", got)
	}

	client := e.expect(t, 200, "GET", "/api/v1/me", fx.Tokens["client"], nil)
	if client["kind"] != "kunde" || client["clientId"] != fx.ClientID {
		t.Errorf("client /me %v", client)
	}
	office := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": "office@" + fx.Slug + ".test", "password": testPassword})
	if perms := stringsOf(t, office["user"].(map[string]any), "permissions"); len(perms) != len(permissions) {
		t.Errorf("buero has %d permissions, the catalog %d", len(perms), len(permissions))
	}
}

// A login with only an own role signs in through the new lookups, gets exactly
// that role's rights on the REST API, and its API key gets the same.
func TestCustomRoleGrantsExactlyItsPermissions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "office@" + fx.Slug + ".test"
	user := e.userID(t, email)
	e.exec(t, `INSERT INTO roles (tenant_id, key, name, kind, permissions)
		VALUES ($1, 'abrechnung', 'Abrechnungskraft', 'personal', '{rechnungen.lesen:alle,rechnungen.ausstellen,unbekannt.recht}')`, fx.ID)
	e.exec(t, `DELETE FROM user_roles WHERE user_id = $1`, user)
	e.exec(t, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'abrechnung')`, fx.ID, user)

	// Changing the roles ends the login's sessions.
	e.expect(t, 401, "GET", "/api/v1/schedule", fx.Tokens["office"], nil)

	session := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
	token := session["token"].(string)
	me := e.expect(t, 200, "GET", "/api/v1/me", token, nil)
	if got := stringsOf(t, me, "permissions"); !slices.Equal(got, []string{"rechnungen.lesen:alle", "rechnungen.ausstellen"}) {
		t.Errorf("permissions %v", got)
	}
	if r := me["roles"].([]any)[0].(map[string]any); r["key"] != "abrechnung" || r["name"] != "Abrechnungskraft" || r["system"] != false {
		t.Errorf("roles %v", me["roles"])
	}
	e.expect(t, 200, "GET", "/api/v1/invoices", token, nil)
	e.expect(t, 403, "GET", "/api/v1/schedule", token, nil)
	e.expect(t, 403, "GET", "/api/v1/users", token, nil)

	const key = "nk_custom-role-test-key"
	e.exec(t, `INSERT INTO api_keys (tenant_id, user_id, name, key_hash) VALUES ($1, $2, 'k', $3)`, fx.ID, user, hashAPIKey(key))
	status, body, _ := e.mcpRaw(key, toolsList)
	tools := toolNamesIn(body)
	if status != 200 || !slices.Contains(tools, "list_open_invoices") || !slices.Contains(tools, "issue_invoice") ||
		slices.Contains(tools, "plan_visit") || slices.Contains(tools, "list_clients") {
		t.Errorf("tools/list for the key: %d %v", status, tools)
	}
	audit := e.scalar(t, `SELECT coalesce(string_agg(DISTINCT role, ','), '') FROM audit_log WHERE user_id = $1`, user)
	if audit != "" && audit != "abrechnung" {
		t.Errorf("audit roles %q", audit)
	}
}

func TestAuditRecordsTheSortedRoleKeys(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "teamlead@" + fx.Slug + ".test"
	user := e.userID(t, email)
	e.exec(t, `UPDATE users SET employee_id = $2 WHERE id = $1`, user, e.addEmployee(t, fx.ID, "Team A"))
	e.exec(t, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'betreuungskraft')`, fx.ID, user)
	token := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
	e.expect(t, 200, "POST", "/api/v1/auth/password", token, map[string]string{"currentPassword": testPassword, "newPassword": "Wolke-Tasse-Baum-7"})
	if got := e.scalar(t, `SELECT role FROM audit_log WHERE user_id = $1 AND action = 'change_password'`, user); got != "betreuungskraft,teamleitung" {
		t.Errorf("audit role %q", got)
	}
}

func TestNewCallerUnitesRolesAtTheWidestScope(t *testing.T) {
	name := "Leitung Plus"
	c := newCaller(auth.Claims{}, sessionAccess{
		RoleKeys:        []string{"betreuungskraft", "plus", "teamleitung"},
		RoleNames:       []*string{nil, &name, nil},
		CustomGrants:    []string{"einsaetze.lesen:alle", "rechnungen.ausstellen", "kaputt", "einsaetze.umplanen:eigene"},
		DisabledModules: []string{"abrechnung"},
	})
	for perm, want := range map[string]Scope{
		"einsaetze.lesen":        ScopeAll,
		"einsaetze.durchfuehren": ScopeTeam,
		"dienstplan.bearbeiten":  ScopeTeam,
		"rechnungen.ausstellen":  ScopeAll,
		"einsaetze.umplanen":     ScopeTeam, // eigene is not allowed for umplanen and is dropped
	} {
		if got := c.Grants[perm]; got != want {
			t.Errorf("%s: %v, want %v", perm, got, want)
		}
	}
	if got := c.roleKeys(); got != "betreuungskraft,plus,teamleitung" {
		t.Errorf("role keys %q", got)
	}
	if got := c.roleNames(); got != "Betreuungskraft, Leitung Plus, Teamleitung" {
		t.Errorf("role names %q", got)
	}
	if slices.Contains(c.Modules, "abrechnung") || slices.Contains(c.Modules, "mahnwesen") || !slices.Contains(c.Modules, "fahrtkosten") {
		t.Errorf("modules %v", c.Modules)
	}
	if strings.Contains(strings.Join(c.Grants.grantStrings(), " "), "kaputt") {
		t.Error("an unknown grant was kept")
	}
}
