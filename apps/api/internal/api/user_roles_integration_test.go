package api

import (
	"slices"
	"testing"
)

func roleKeysIn(t *testing.T, user map[string]any) []string {
	t.Helper()
	var keys []string
	for _, r := range user["roles"].([]any) {
		keys = append(keys, r.(map[string]any)["key"].(string))
	}
	return keys
}

// Spec: Mehrere Rollen je Zugang – Teamleitung fährt selbst Einsätze.
func TestLoginHoldsSeveralRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	email := "lead-field@" + fx.Slug + ".test"
	employee := e.addEmployee(t, fx.ID, "Team A")

	out := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{
		"email": email, "roles": []string{"teamleitung", "betreuungskraft"}, "employeeId": employee})
	user := out["user"].(map[string]any)
	if keys := roleKeysIn(t, user); !slices.Equal(keys, []string{"betreuungskraft", "teamleitung"}) {
		t.Fatalf("created with roles %v", keys)
	}
	if name := user["roles"].([]any)[1].(map[string]any)["name"]; name != "Teamleitung" {
		t.Fatalf("role named %v", name)
	}
	if _, ok := user["role"]; ok {
		t.Fatal("the login still carries a single role")
	}
	if got := e.scalar(t, `SELECT role FROM users WHERE id=$1`, user["id"]); got != "teamlead" {
		t.Errorf("legacy mirror %q, want teamlead", got)
	}

	id := e.userID(t, "pdl@"+fx.Slug+".test")
	pdl := fx.Tokens["pdl"]
	changed := e.expect(t, 200, "PUT", "/api/v1/users/"+id+"/roles", office, map[string]any{"roles": []string{"pdl", "betreuungskraft"}})
	if keys := roleKeysIn(t, changed); !slices.Equal(keys, []string{"betreuungskraft", "pdl"}) {
		t.Fatalf("changed to %v", keys)
	}
	e.expect(t, 401, "GET", "/api/v1/me", pdl, nil)
	if got := e.scalar(t, `SELECT role FROM users WHERE id=$1`, id); got != "pdl" {
		t.Errorf("legacy mirror %q, want pdl", got)
	}
	if got := e.scalar(t, `SELECT role FROM lookup_login($1)`, "pdl@"+fx.Slug+".test"); got != "pdl" {
		t.Errorf("the previous image signs in as %q", got)
	}
	listed := findUser(t, e.expect(t, 200, "GET", "/api/v1/users", office, nil), id)
	if keys := roleKeysIn(t, listed); !slices.Equal(keys, []string{"betreuungskraft", "pdl"}) {
		t.Fatalf("listed with %v", keys)
	}
	audit := e.scalar(t, `SELECT before::text || ' ' || after::text FROM audit_log WHERE entity_id=$1 AND action='change_roles'`, id)
	if audit != `{"roles": ["pdl"]} {"roles": ["betreuungskraft", "pdl"]}` {
		t.Errorf("audit entry %q", audit)
	}
}

// Spec: Mehrere Rollen je Zugang – Arten mischen.
// Story: module-und-berechtigungen: Arten mischen
func TestRolesMatchTheKindOfTheLogin(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "angehoerige", "name": "Angehörige", "kind": "kunde",
		"permissions": []string{"rechnungen.lesen:eigene"}})
	field := e.userID(t, "field@"+fx.Slug+".test")
	client := e.userID(t, "client@"+fx.Slug+".test")
	for name, c := range map[string]struct {
		id    string
		roles []string
	}{
		"client role for staff":     {field, []string{"betreuungskraft", "kunde"}},
		"own client role for staff": {field, []string{"angehoerige"}},
		"staff role for a client":   {client, []string{"kunde", "betreuungskraft"}},
		"no role":                   {field, []string{}},
		"unknown role":              {field, []string{"gibtsnicht"}},
		"a role twice":              {field, []string{"teamleitung", "teamleitung"}},
	} {
		t.Run(name, func(t *testing.T) {
			e.expect(t, 400, "PUT", "/api/v1/users/"+c.id+"/roles", office, map[string]any{"roles": c.roles})
		})
	}
	e.expect(t, 422, "POST", "/api/v1/users", office, map[string]any{
		"email": "k@" + fx.Slug + ".test", "roles": []string{"kunde"}, "employeeId": e.addEmployee(t, fx.ID, "")})
	e.expect(t, 200, "PUT", "/api/v1/users/"+client+"/roles", office, map[string]any{"roles": []string{"kunde", "angehoerige"}})
}

// A login whose roles the previous image cannot represent is locked out of it.
func TestOwnRolesOnlyLockThePreviousImageOut(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "abrechnung", "name": "Abrechnung", "kind": "personal",
		"permissions": []string{"rechnungen.lesen:alle"}})
	email := "teamlead@" + fx.Slug + ".test"
	e.expect(t, 200, "PUT", "/api/v1/users/"+e.userID(t, email)+"/roles", office, map[string]any{"roles": []string{"abrechnung"}})
	if n := e.scalar(t, `SELECT count(*)::text FROM lookup_login($1)`, email); n != "0" {
		t.Errorf("the previous image still signs the login in")
	}
	e.expect(t, 200, "GET", "/api/v1/invoices", e.token(t, email), nil)
}

// Spec: Keine Rechteausweitung – Andere Teams.
// Story: module-und-berechtigungen: Andere Teams
func TestTeamScopedManagersStayInTheirTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "zugaenge", "name": "Zugänge", "kind": "personal",
		"permissions": []string{"zugaenge.verwalten"}})
	leadA := "teamlead@" + fx.Slug + ".test"
	e.expect(t, 200, "PUT", "/api/v1/users/"+e.userID(t, leadA)+"/roles", office, map[string]any{"roles": []string{"teamleitung", "zugaenge"}})
	lead := e.token(t, leadA)

	newLogin := func(team string, roles ...string) string {
		email := "x" + team[len(team)-1:] + roles[0] + "@" + fx.Slug + ".test"
		out := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{
			"email": email, "roles": roles, "employeeId": e.addEmployee(t, fx.ID, team)})
		return out["user"].(map[string]any)["id"].(string)
	}
	leadB := newLogin("Team B", "teamleitung")
	leadInA := newLogin("Team A", "teamleitung")
	fieldB := newLogin("Team B", "betreuungskraft")
	fieldA := e.userID(t, "field@"+fx.Slug+".test")

	for _, id := range []string{leadB, fieldB} {
		e.expect(t, 403, "POST", "/api/v1/users/"+id+"/password-reset", lead, nil)
		e.expect(t, 403, "POST", "/api/v1/users/"+id+"/block", lead, nil)
		e.expect(t, 403, "PUT", "/api/v1/users/"+id+"/roles", lead, map[string]any{"roles": []string{"betreuungskraft"}})
	}
	e.expect(t, 200, "POST", "/api/v1/users/"+leadInA+"/password-reset", lead, nil)
	e.expect(t, 200, "POST", "/api/v1/users/"+fieldA+"/password-reset", lead, nil)
	// Promoting staff of the own team to a team scope is within reach, a
	// staff member of another team is not.
	e.expect(t, 200, "PUT", "/api/v1/users/"+fieldA+"/roles", lead, map[string]any{"roles": []string{"teamleitung"}})
	e.expect(t, 403, "POST", "/api/v1/users", lead, map[string]any{
		"email": "fremd@" + fx.Slug + ".test", "roles": []string{"betreuungskraft"}, "employeeId": e.addEmployee(t, fx.ID, "Team B")})

	listed := e.expect(t, 200, "GET", "/api/v1/users", lead, nil)
	for id, want := range map[string]bool{leadB: false, fieldB: false, leadInA: true} {
		if got := findUser(t, listed, id)["manageable"]; got != want {
			t.Errorf("login %s listed as manageable=%v, want %v", id, got, want)
		}
	}
}

// Spec: Keine Rechteausweitung – Letztes Büro.
// Story: module-und-berechtigungen: Letztes Büro
func TestTheLastOfficeLoginStays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	all := Grants{}
	for _, p := range permissions {
		all[p.Key] = ScopeAll
	}
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "alles", "name": "Alles", "kind": "personal",
		"permissions": all.grantStrings()})
	pdlEmail := "pdl@" + fx.Slug + ".test"
	e.expect(t, 200, "PUT", "/api/v1/users/"+e.userID(t, pdlEmail)+"/roles", office, map[string]any{"roles": []string{"alles"}})
	admin := e.token(t, pdlEmail)
	officeID := e.userID(t, "office@"+fx.Slug+".test")

	e.expect(t, 409, "PUT", "/api/v1/users/"+officeID+"/roles", admin, map[string]any{"roles": []string{"alles"}})
	e.expect(t, 409, "PUT", "/api/v1/users/"+officeID+"/role", admin, map[string]any{"role": "pdl"})
	e.expect(t, 409, "POST", "/api/v1/users/"+officeID+"/block", admin, nil)
	e.expect(t, 200, "PUT", "/api/v1/users/"+officeID+"/roles", admin, map[string]any{"roles": []string{"buero", "alles"}})

	office = e.token(t, "office@"+fx.Slug+".test")
	second := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{
		"email": "buero2@" + fx.Slug + ".test", "roles": []string{"buero"}, "employeeId": e.addEmployee(t, fx.ID, "")})
	e.expect(t, 200, "POST", "/api/v1/users/"+officeID+"/block", admin, nil)
	secondID := second["user"].(map[string]any)["id"].(string)
	e.expect(t, 409, "PUT", "/api/v1/users/"+secondID+"/roles", admin, map[string]any{"roles": []string{"alles"}})
}
