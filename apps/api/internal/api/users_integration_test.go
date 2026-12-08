package api

import (
	"strings"
	"testing"
)

func (e *itEnv) userID(t *testing.T, email string) string {
	t.Helper()
	return e.scalar(t, `SELECT id::text FROM users WHERE email=$1`, email)
}

func findUser(t *testing.T, list map[string]any, id string) map[string]any {
	t.Helper()
	for _, item := range list["items"].([]any) {
		if u := item.(map[string]any); u["id"] == id {
			return u
		}
	}
	return nil
}

func TestOfficeInvitesAnEmployee(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	employee := e.addEmployee(t, fx.ID, "Team B")
	email := "neu@" + fx.Slug + ".test"

	out := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{"email": email, "role": "field", "employeeId": employee})
	user, link := out["user"].(map[string]any), out["link"].(map[string]any)
	if user["name"] != "Erika Muster" || user["team"] != "Team B" || user["hasPassword"] != false || link["purpose"] != "invite" {
		t.Fatalf("unexpected answer: %v", out)
	}
	listed := findUser(t, e.expect(t, 200, "GET", "/api/v1/users", office, nil), user["id"].(string))
	if listed == nil || listed["linkExpiresAt"] == nil || listed["manageable"] != true {
		t.Fatalf("listed as %v", listed)
	}

	e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link["token"].(string), "password": newPassword})
	session := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": newPassword})
	if me := session["user"].(map[string]any); me["roles"].([]any)[0].(map[string]any)["key"] != "betreuungskraft" || me["employeeId"] != employee {
		t.Fatalf("signed in as %v", me)
	}

	audit := e.scalar(t, `SELECT string_agg(action || ' ' || coalesce(after::text, ''), ' | ' ORDER BY created_at, action)
		FROM audit_log WHERE tenant_id=$1 AND entity='user'`, fx.ID)
	for _, want := range []string{"create ", "issue_link ", `"purpose": "invite"`, "set_password "} {
		if !strings.Contains(audit, want) {
			t.Errorf("audit trail %q lacks %q", audit, want)
		}
	}
	if strings.Contains(audit, link["token"].(string)) || strings.Contains(audit, newPassword) {
		t.Errorf("audit trail %q contains a secret", audit)
	}
}

func TestCreatingALoginValidatesItsLink(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	office := fx.Tokens["office"]
	free := e.addEmployee(t, fx.ID, "")
	for name, c := range map[string]struct {
		status int
		body   map[string]any
	}{
		"unknown role":            {422, map[string]any{"email": "a@x.test", "role": "admin", "employeeId": free}},
		"missing email":           {422, map[string]any{"email": "kein-at", "role": "field", "employeeId": free}},
		"staff without employee":  {422, map[string]any{"email": "a@x.test", "role": "field"}},
		"client with employee":    {422, map[string]any{"email": "a@x.test", "role": "client", "employeeId": free}},
		"staff with client":       {422, map[string]any{"email": "a@x.test", "role": "field", "employeeId": free, "clientId": fx.ClientID}},
		"another tenant's staff":  {422, map[string]any{"email": "a@x.test", "role": "field", "employeeId": other.EmployeeID}},
		"another tenant's client": {422, map[string]any{"email": "a@x.test", "role": "client", "clientId": other.ClientID}},
		"employee with a login":   {409, map[string]any{"email": "a@x.test", "role": "field", "employeeId": fx.EmployeeID}},
		"client with a login":     {409, map[string]any{"email": "a@x.test", "role": "client", "clientId": fx.ClientID}},
		"address of other tenant": {409, map[string]any{"email": "OFFICE@" + other.Slug + ".test", "role": "field", "employeeId": free}},
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, c.status, "POST", "/api/v1/users", office, c.body) })
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM users WHERE tenant_id IN ($1,$2)`, fx.ID, other.ID); n != "10" {
		t.Fatalf("%s users after rejected requests, want 10", n)
	}
}

// Spec: Keine Rechteausweitung – PDL vergibt Büro. pdl may grant and manage
// pdl, whose rights do not exceed its own, but never buero.
// Story: module-und-berechtigungen: PDL vergibt Büro
func TestPDLCannotGrantOrTakeOverHigherRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	free := e.addEmployee(t, fx.ID, "")
	other := e.addEmployee(t, fx.ID, "")
	officeID := e.userID(t, "office@"+fx.Slug+".test")
	pdlID := e.userID(t, "pdl@"+fx.Slug+".test")
	fieldID := e.userID(t, "field@"+fx.Slug+".test")

	e.expect(t, 403, "POST", "/api/v1/users", pdl, map[string]any{"email": "office-neu@x.test", "role": "office", "employeeId": free})
	e.expect(t, 403, "POST", "/api/v1/users", pdl, map[string]any{"email": "office-neu@x.test", "roles": []string{"pdl", "buero"}, "employeeId": free})
	e.expect(t, 403, "PUT", "/api/v1/users/"+fieldID+"/role", pdl, map[string]any{"role": "office"})
	e.expect(t, 403, "PUT", "/api/v1/users/"+fieldID+"/roles", pdl, map[string]any{"roles": []string{"buero"}})
	for _, path := range []string{"/block", "/unblock", "/password-reset"} {
		e.expect(t, 403, "POST", "/api/v1/users/"+officeID+path, pdl, nil)
	}
	e.expect(t, 403, "PUT", "/api/v1/users/"+officeID+"/role", pdl, map[string]any{"role": "field"})
	e.expect(t, 403, "PUT", "/api/v1/users/"+officeID+"/roles", pdl, map[string]any{"roles": []string{"pdl"}})
	e.expect(t, 400, "POST", "/api/v1/users/"+pdlID+"/block", pdl, nil)

	if got := e.login(t, "office@"+fx.Slug+".test", testPassword); got != 200 {
		t.Fatalf("the office login was changed: status %d", got)
	}
	e.expect(t, 201, "POST", "/api/v1/users", pdl, map[string]any{"email": "feld-neu@" + fx.Slug + ".test", "role": "field", "employeeId": free})
	e.expect(t, 200, "PUT", "/api/v1/users/"+fieldID+"/role", pdl, map[string]any{"role": "teamlead"})
	created := e.expect(t, 201, "POST", "/api/v1/users", pdl, map[string]any{"email": "pdl-neu@" + fx.Slug + ".test", "roles": []string{"pdl"}, "employeeId": other})
	e.expect(t, 200, "POST", "/api/v1/users/"+created["user"].(map[string]any)["id"].(string)+"/password-reset", pdl, nil)
	e.expect(t, 200, "PUT", "/api/v1/users/"+fieldID+"/roles", pdl, map[string]any{"roles": []string{"pdl"}})
}

func TestBlockingAndUnblockingALogin(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	email := "field@" + fx.Slug + ".test"
	id := e.userID(t, email)

	e.expect(t, 400, "POST", "/api/v1/users/"+e.userID(t, "office@"+fx.Slug+".test")+"/block", office, nil)
	e.expect(t, 200, "POST", "/api/v1/users/"+id+"/block", office, nil)
	e.expect(t, 401, "GET", "/api/v1/me", fx.Tokens["field"], nil)
	if got := e.login(t, email, testPassword); got != 401 {
		t.Fatalf("blocked login: status %d", got)
	}
	if u := findUser(t, e.expect(t, 200, "GET", "/api/v1/users", office, nil), id); u["active"] != false {
		t.Fatalf("listed as %v", u)
	}
	e.expect(t, 409, "POST", "/api/v1/users/"+id+"/password-reset", office, nil)

	e.expect(t, 200, "POST", "/api/v1/users/"+id+"/unblock", office, nil)
	if got := e.login(t, email, testPassword); got != 200 {
		t.Fatalf("unblocked login: status %d", got)
	}
	audit := e.scalar(t, `SELECT string_agg(action, ',' ORDER BY created_at) FROM audit_log WHERE entity_id=$1`, id)
	if audit != "block,unblock" {
		t.Errorf("audit trail %q", audit)
	}
}

func TestChangingTheRoleRevokesTheOldToken(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	email := "field@" + fx.Slug + ".test"
	id := e.userID(t, email)

	e.expect(t, 400, "PUT", "/api/v1/users/"+id+"/role", office, map[string]any{"role": "client"})
	e.expect(t, 400, "PUT", "/api/v1/users/"+e.userID(t, "client@"+fx.Slug+".test")+"/role", office, map[string]any{"role": "field"})
	e.expect(t, 400, "PUT", "/api/v1/users/"+e.userID(t, "office@"+fx.Slug+".test")+"/role", office, map[string]any{"role": "field"})

	out := e.expect(t, 200, "PUT", "/api/v1/users/"+id+"/role", office, map[string]any{"role": "teamlead"})
	if out["roles"].([]any)[0].(map[string]any)["key"] != "teamleitung" {
		t.Fatalf("answer %v", out)
	}
	e.expect(t, 401, "GET", "/api/v1/dashboard", fx.Tokens["field"], nil)
	if roles := e.scalar(t, `SELECT string_agg(role_key, ',') FROM user_roles WHERE user_id=$1`, id); roles != "teamleitung" {
		t.Fatalf("roles %q, want teamleitung", roles)
	}
	session := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
	if roles := session["user"].(map[string]any)["roles"].([]any); roles[0].(map[string]any)["key"] != "teamleitung" {
		t.Fatalf("signed in as %v", session["user"])
	}
	audit := e.scalar(t, `SELECT before::text || ' ' || after::text FROM audit_log WHERE entity_id=$1 AND action='change_roles'`, id)
	if audit != `{"roles": ["betreuungskraft"]} {"roles": ["teamleitung"]}` {
		t.Errorf("audit entry %q", audit)
	}
}

func TestPasswordResetIssuesANewLink(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	email := "teamlead@" + fx.Slug + ".test"
	id := e.userID(t, email)

	e.expect(t, 400, "POST", "/api/v1/users/"+e.userID(t, "office@"+fx.Slug+".test")+"/password-reset", office, nil)
	first := e.expect(t, 200, "POST", "/api/v1/users/"+id+"/password-reset", office, nil)
	if first["purpose"] != "reset" || first["expiresAt"] == nil {
		t.Fatalf("answer %v", first)
	}
	e.expect(t, 401, "GET", "/api/v1/me", fx.Tokens["teamlead"], nil)
	if got := e.login(t, email, testPassword); got != 401 {
		t.Fatalf("the old password still works: status %d", got)
	}
	second := e.expect(t, 200, "POST", "/api/v1/users/"+id+"/password-reset", office, nil)
	e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": first["token"].(string), "password": newPassword})
	e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": second["token"].(string), "password": newPassword})
	if got := e.login(t, email, newPassword); got != 200 {
		t.Fatalf("login with the new password: status %d", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM password_tokens WHERE user_id=$1 AND (token_hash=$2 OR token_hash=$3)`,
		id, first["token"], second["token"]); n != "0" {
		t.Error("a link is stored in clear text")
	}
}

func TestLoginsOfOtherTenantsAreOutOfReach(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	office := fx.Tokens["office"]
	foreign := e.userID(t, "field@"+other.Slug+".test")

	e.expect(t, 404, "POST", "/api/v1/users/"+foreign+"/block", office, nil)
	e.expect(t, 404, "POST", "/api/v1/users/"+foreign+"/password-reset", office, nil)
	e.expect(t, 404, "PUT", "/api/v1/users/"+foreign+"/role", office, map[string]any{"role": "teamlead"})
	if findUser(t, e.expect(t, 200, "GET", "/api/v1/users", office, nil), foreign) != nil {
		t.Fatal("the list shows another tenant's login")
	}
	e.expect(t, 200, "GET", "/api/v1/me", other.Tokens["field"], nil)
}
