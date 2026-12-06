package api

import "testing"

// Spec: benutzerverwaltung – Teamleitung verwaltet Zugang ihres Teams, and
// Teamleitung außerhalb ihres Teams.
func TestTeamLeadManagesLoginsOfTheirTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, lead := fx.Tokens["office"], fx.Tokens["teamlead"]
	petra := e.userID(t, "field@"+fx.Slug+".test")
	foreign := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{
		"email": "team-b@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team B"),
	})["user"].(map[string]any)["id"].(string)

	listed := e.expect(t, 200, "GET", "/api/v1/users", lead, nil)
	if u := findUser(t, listed, petra); u == nil || u["manageable"] != true {
		t.Fatalf("Petra listed as %v", u)
	}
	for _, id := range []string{foreign, e.userID(t, "office@"+fx.Slug+".test")} {
		if findUser(t, listed, id) != nil {
			t.Errorf("the team lead's list shows %s, a login they may not manage", id)
		}
	}

	e.expect(t, 200, "POST", "/api/v1/users/"+petra+"/block", lead, nil)
	e.expect(t, 401, "GET", "/api/v1/me", fx.Tokens["field"], nil)
	e.expect(t, 200, "POST", "/api/v1/users/"+petra+"/unblock", lead, nil)
	e.expect(t, 200, "POST", "/api/v1/users/"+petra+"/password-reset", lead, nil)

	for _, id := range []string{foreign, e.userID(t, "office@"+fx.Slug+".test"), e.userID(t, "pdl@"+fx.Slug+".test")} {
		for _, path := range []string{"/block", "/unblock", "/password-reset", "/invitation"} {
			e.expect(t, 403, "POST", "/api/v1/users/"+id+path, lead, nil)
		}
	}
	if active := e.scalar(t, `SELECT active::text FROM users WHERE id=$1`, foreign); active != "true" {
		t.Fatal("the login of another team was blocked")
	}
	e.expect(t, 403, "POST", "/api/v1/users", lead, map[string]any{
		"email": "team-b-2@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team B"),
	})
	e.expect(t, 201, "POST", "/api/v1/users", lead, map[string]any{
		"email": "team-a-2@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team A"),
	})
}

// A login linked to no employee has no own records, so the reach check alone
// would let any team lead manage it; the team scope needs an employee of the team.
func TestTeamLeadDoesNotManageUnlinkedLogins(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	for _, team := range []string{"Team A", "Team B"} {
		e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team)
			VALUES ($1, $2, $3, 'ohne Verknüpfung', 'field', $4)`, fx.ID, "lose-"+team[5:]+"@"+fx.Slug+".test", e.hash, team)
		id := e.userID(t, "lose-"+team[5:]+"@"+fx.Slug+".test")
		e.expect(t, 403, "POST", "/api/v1/users/"+id+"/block", lead, nil)
		if findUser(t, e.expect(t, 200, "GET", "/api/v1/users", lead, nil), id) != nil {
			t.Errorf("the team lead's list shows the unlinked login of %s", team)
		}
	}
}

// The team scope of zugaenge.verwalten reaches logins, not the tenant's API
// keys or other people's connected apps.
func TestTeamLeadDoesNotManageTenantWideAccess(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	e.expect(t, 403, "GET", "/api/v1/api-keys", lead, nil)
	e.expect(t, 403, "POST", "/api/v1/api-keys", lead, map[string]any{"name": "Team"})
	e.expect(t, 403, "GET", "/api/v1/oauth/grants?scope=tenant", lead, nil)
	e.expect(t, 200, "GET", "/api/v1/oauth/grants", lead, nil)
}

// Spec: zugangsversand – Nicole sendet die Einladung erneut, and Gesperrter
// Zugang. Without a delivery channel the new link goes to the caller.
func TestResendingAnInvitation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	created := e.expect(t, 201, "POST", "/api/v1/users", fx.Tokens["office"], map[string]any{
		"email": "neu@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team A"),
	})
	id := created["user"].(map[string]any)["id"].(string)
	first := created["link"].(map[string]any)["token"].(string)

	again := e.expect(t, 200, "POST", "/api/v1/users/"+id+"/invitation", lead, nil)
	if again["purpose"] != "invite" || again["token"] == first {
		t.Fatalf("answer %v", again)
	}
	e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": first, "password": newPassword})
	e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": again["token"].(string), "password": newPassword})

	// A login with a password gets a reset link instead.
	e.expect(t, 409, "POST", "/api/v1/users/"+id+"/invitation", lead, nil)

	blocked := e.expect(t, 201, "POST", "/api/v1/users", fx.Tokens["office"], map[string]any{
		"email": "gesperrt@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team A"),
	})["user"].(map[string]any)["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/users/"+blocked+"/block", lead, nil)
	if out := e.expect(t, 409, "POST", "/api/v1/users/"+blocked+"/invitation", lead, nil); out["token"] != nil {
		t.Fatalf("a blocked login got a link: %v", out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM password_tokens WHERE user_id=$1 AND used_at IS NULL AND expires_at > now()`, blocked); n != "0" {
		t.Fatalf("%s open links for the blocked login", n)
	}
}
