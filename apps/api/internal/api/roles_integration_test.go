package api

import (
	"slices"
	"testing"
)

// token signs in again, e.g. after a role assignment revoked the old token.
func (e *itEnv) token(t *testing.T, email string) string {
	t.Helper()
	return e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
}

// assignRole gives the login an extra role behind the API's back.
func (e *itEnv) assignRole(t *testing.T, fx tenantFx, email, role string) {
	t.Helper()
	e.exec(t, `INSERT INTO user_roles (tenant_id, user_id, role_key) SELECT tenant_id, id, $2 FROM users WHERE email=$1`, email, role)
}

func findRole(t *testing.T, list map[string]any, key string) map[string]any {
	t.Helper()
	for _, item := range list["items"].([]any) {
		if r := item.(map[string]any); r["key"] == key {
			return r
		}
	}
	return nil
}

func TestPermissionCatalogIsGroupedByModule(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	out := e.expect(t, 200, "GET", "/api/v1/permissions", fx.Tokens["field"], nil)
	groups := out["items"].([]any)
	if len(groups) != len(modules) {
		t.Fatalf("%d groups, want %d", len(groups), len(modules))
	}
	kern := groups[0].(map[string]any)
	if kern["key"] != "kern" || kern["name"] != "Kern" {
		t.Fatalf("first group %v", kern)
	}
	var found map[string]any
	for _, p := range kern["permissions"].([]any) {
		if p := p.(map[string]any); p["key"] == "rollen.verwalten" {
			found = p
		}
	}
	if found == nil || found["name"] != "Rollen verwalten" || len(found["scopes"].([]any)) != 0 {
		t.Fatalf("rollen.verwalten listed as %v", found)
	}
	scopes := out["scopes"].([]any)
	if first := scopes[0].(map[string]any); len(scopes) != 3 || first["key"] != "alle" || first["name"] != "Alle" {
		t.Fatalf("scopes %v", scopes)
	}
}

// Story: module-und-berechtigungen: Unbekannte Berechtigung
// Story: module-und-berechtigungen: Systemrolle ändern
// Story: module-und-berechtigungen: Zugeordnete Rolle löschen
func TestOfficeManagesOwnRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	body := map[string]any{"key": "abrechnung", "name": "Abrechnungskraft", "kind": "personal",
		"permissions": []string{"rechnungen.ausstellen", "rechnungen.lesen:alle"}}

	created := e.expect(t, 201, "POST", "/api/v1/roles", office, body)
	if created["system"] != false || created["userCount"] != float64(0) ||
		!slices.Equal(toStrings(created["permissions"]), []string{"rechnungen.lesen:alle", "rechnungen.ausstellen"}) {
		t.Fatalf("created %v", created)
	}
	e.expect(t, 409, "POST", "/api/v1/roles", office, body)
	for name, bad := range map[string]map[string]any{
		"unknown permission": {"key": "x1", "name": "X", "kind": "personal", "permissions": []string{"gibt.es.nicht"}},
		"scope not allowed":  {"key": "x1", "name": "X", "kind": "personal", "permissions": []string{"dienstplan.lesen:eigene"}},
		"scope missing":      {"key": "x1", "name": "X", "kind": "personal", "permissions": []string{"einsaetze.lesen"}},
		"permission twice":   {"key": "x1", "name": "X", "kind": "personal", "permissions": []string{"einsaetze.lesen:alle", "einsaetze.lesen:team"}},
		"system role key":    {"key": "pdl", "name": "X", "kind": "personal"},
		"key not a slug":     {"key": "Groß", "name": "X", "kind": "personal"},
		"unknown kind":       {"key": "x1", "name": "X", "kind": "admin"},
		"missing name":       {"key": "x1", "name": " ", "kind": "personal"},
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, 422, "POST", "/api/v1/roles", office, bad) })
	}
	e.expect(t, 422, "PUT", "/api/v1/roles/abrechnung", office, map[string]any{"name": "X", "kind": "kunde"})

	list := e.expect(t, 200, "GET", "/api/v1/roles", office, nil)
	if pdl := findRole(t, list, "pdl"); pdl["system"] != true || pdl["kind"] != "personal" || pdl["userCount"] != float64(1) {
		t.Fatalf("pdl listed as %v", pdl)
	}
	if kunde := findRole(t, list, "kunde"); kunde["kind"] != "kunde" {
		t.Fatalf("kunde listed as %v", kunde)
	}
	e.expect(t, 403, "PUT", "/api/v1/roles/pdl", office, map[string]any{"name": "PDL"})
	e.expect(t, 403, "DELETE", "/api/v1/roles/buero", office, nil)
	e.expect(t, 404, "PUT", "/api/v1/roles/fehlt", office, map[string]any{"name": "X"})

	renamed := e.expect(t, 200, "PUT", "/api/v1/roles/abrechnung", office,
		map[string]any{"name": "Rechnungen", "permissions": []string{"rechnungen.lesen:alle"}})
	if renamed["name"] != "Rechnungen" || renamed["kind"] != "personal" || len(renamed["permissions"].([]any)) != 1 {
		t.Fatalf("renamed %v", renamed)
	}
	e.assignRole(t, fx, "teamlead@"+fx.Slug+".test", "abrechnung")
	if got := findRole(t, e.expect(t, 200, "GET", "/api/v1/roles", office, nil), "abrechnung"); got["userCount"] != float64(1) {
		t.Fatalf("listed as %v", got)
	}
	e.expect(t, 409, "DELETE", "/api/v1/roles/abrechnung", office, nil)
	e.exec(t, `DELETE FROM user_roles WHERE role_key='abrechnung'`)
	e.expect(t, 204, "DELETE", "/api/v1/roles/abrechnung", office, nil)
	e.expect(t, 404, "DELETE", "/api/v1/roles/abrechnung", office, nil)

	audit := e.scalar(t, `SELECT string_agg(action, ',' ORDER BY created_at) FROM audit_log WHERE tenant_id=$1 AND entity='role'`, fx.ID)
	if audit != "create,update,delete" {
		t.Errorf("audit trail %q", audit)
	}
}

func TestRoleListNeedsLoginOrRoleRights(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 403, "GET", "/api/v1/roles", fx.Tokens["field"], nil)
	e.expect(t, 403, "GET", "/api/v1/roles", fx.Tokens["client"], nil)
	e.expect(t, 200, "GET", "/api/v1/roles", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "GET", "/api/v1/roles", fx.Tokens["pdl"], nil)
	e.expect(t, 403, "POST", "/api/v1/roles", fx.Tokens["pdl"], map[string]any{"key": "x1", "name": "X", "kind": "personal"})
}

// Spec: Eigene Rollen – a change to a role applies with the next request of
// every login that holds it, without a new token.
func TestRoleChangeAppliesWithTheNextRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "abrechnung", "name": "Abrechnung", "kind": "personal"})
	email := "field@" + fx.Slug + ".test"
	e.assignRole(t, fx, email, "abrechnung")
	field := e.token(t, email)

	e.expect(t, 403, "GET", "/api/v1/invoices", field, nil)
	e.expect(t, 200, "PUT", "/api/v1/roles/abrechnung", office,
		map[string]any{"name": "Abrechnung", "permissions": []string{"rechnungen.lesen:alle", "rechnungen.ausstellen"}})
	e.expect(t, 200, "GET", "/api/v1/invoices", field, nil)
	if perms := toStrings(e.expect(t, 200, "GET", "/api/v1/me", field, nil)["permissions"]); !slices.Contains(perms, "rechnungen.ausstellen") {
		t.Fatalf("permissions %v", perms)
	}
	e.expect(t, 403, "POST", "/api/v1/schedule/publish", field, nil)
}

// Spec: Keine Rechteausweitung – Rolle über eigene Rechte hinaus.
// Story: module-und-berechtigungen: Rolle über eigene Rechte hinaus
func TestRoleEditorCannotExceedOwnRights(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "rollenpflege", "name": "Rollenpflege",
		"kind": "personal", "permissions": []string{"rollen.verwalten"}})
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "abrechnung", "name": "Abrechnung",
		"kind": "personal", "permissions": []string{"rechnungen.lesen:alle"}})
	email := "teamlead@" + fx.Slug + ".test"
	e.assignRole(t, fx, email, "rollenpflege")
	lead := e.token(t, email)

	for name, perms := range map[string][]string{
		"a permission it lacks":       {"mandant.verwalten"},
		"its team scope for anybody":  {"einsaetze.umplanen:team"},
		"a wider scope than its own":  {"einsaetze.umplanen:alle"},
		"an own scope for anybody":    {"abwesenheiten.beantragen:eigene"},
		"one bad among good grants":   {"feiertage.lesen", "rechnungen.lesen:alle"},
		"the role editor and billing": {"rollen.verwalten", "rechnungen.erstellen"},
	} {
		t.Run(name, func(t *testing.T) {
			e.expect(t, 403, "POST", "/api/v1/roles", lead, map[string]any{"key": "probe", "name": "Probe", "kind": "personal", "permissions": perms})
		})
	}
	e.expect(t, 201, "POST", "/api/v1/roles", lead, map[string]any{"key": "feiertage", "name": "Feiertage",
		"kind": "personal", "permissions": []string{"feiertage.lesen", "rollen.verwalten"}})
	e.expect(t, 403, "PUT", "/api/v1/roles/feiertage", lead, map[string]any{"name": "Feiertage", "permissions": []string{"mandant.verwalten"}})
	e.expect(t, 403, "PUT", "/api/v1/roles/abrechnung", lead, map[string]any{"name": "Leer"})
	e.expect(t, 403, "DELETE", "/api/v1/roles/abrechnung", lead, nil)
	if got := e.scalar(t, `SELECT array_to_string(permissions, ',') FROM roles WHERE tenant_id=$1 AND key='abrechnung'`, fx.ID); got != "rechnungen.lesen:alle" {
		t.Fatalf("abrechnung changed to %q", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM roles WHERE tenant_id=$1`, fx.ID); n != "3" {
		t.Fatalf("%s roles, want 3", n)
	}
}
