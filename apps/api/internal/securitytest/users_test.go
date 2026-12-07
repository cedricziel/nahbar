//go:build security

package securitytest

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"
)

// roleKeys lists the role keys of a login as the user list shows it.
func roleKeys(user map[string]any) []string {
	var keys []string
	roles, _ := user["roles"].([]any)
	for _, r := range roles {
		keys = append(keys, r.(map[string]any)["key"].(string))
	}
	return keys
}

// loginIDs maps each role to the ID of one login of the tenant, by the legacy
// role of its first role.
func loginIDs(t *testing.T, f *tenantFx) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, u := range f.office().get(t, "/api/v1/users").items(t) {
		keys := roleKeys(u)
		if len(keys) == 0 {
			continue
		}
		if role := legacyRoles[keys[0]]; role != "" && out[role] == "" {
			out[role] = u["id"].(string)
		}
	}
	return out
}

// throwawayLogin creates an employee in team and a login for it with roles,
// sets its password and signs it in. Changing a demo user would revoke the
// sessions the rest of the suite shares. The cleanup blocks the login and
// deactivates the employee; logins cannot be deleted.
func throwawayLogin(t *testing.T, f *tenantFx, team string, roles ...string) (*session, string) {
	t.Helper()
	office := f.office()
	suffix := strings.ToLower(rand.Text()[:10])
	employee := map[string]any{
		"firstName": "Security", "lastName": "Probe " + suffix, "email": "security-" + suffix + "@example.invalid",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": team, "location": "Düsseldorf", "homeAddress": "Testweg 2, 40217 Düsseldorf",
		"homeLat": 51.20, "homeLng": 6.75, "startDate": time.Now().AddDate(0, -3, 0).Format("2006-01-02"), "active": true,
	}
	res := office.do(t, "POST", "/api/v1/employees", employee)
	if res.status != http.StatusCreated {
		t.Fatalf("create employee: status %d: %s", res.status, res.body)
	}
	employeeID := res.json(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		office.do(t, "PUT", "/api/v1/employees/"+employeeID, employee)
	})
	res = office.do(t, "POST", "/api/v1/users", map[string]any{"email": employee["email"], "roles": roles, "employeeId": employeeID})
	if res.status != http.StatusCreated {
		t.Fatalf("create login: status %d: %s", res.status, res.body)
	}
	created := res.json(t)
	userID := created["user"].(map[string]any)["id"].(string)
	t.Cleanup(func() { office.do(t, "POST", "/api/v1/users/"+userID+"/block", nil) })
	password := "Security-" + rand.Text()
	if res := send(t, office.base, "", "POST", "/api/v1/auth/set-password", map[string]string{
		"token": created["link"].(map[string]any)["token"].(string), "password": password,
	}); res.status != http.StatusNoContent {
		t.Fatalf("set password: status %d: %s", res.status, res.body)
	}
	res = send(t, office.base, "", "POST", "/api/v1/auth/login", map[string]string{"email": employee["email"].(string), "password": password})
	if res.status != http.StatusOK {
		t.Fatalf("login: status %d: %s", res.status, res.body)
	}
	return &session{base: office.base, token: res.json(t)["token"].(string), email: employee["email"].(string), role: "probe"}, userID
}

// dropRoleAfter gives the login back a single system role before the probe
// role it holds is deleted; cleanups run in reverse order.
func dropRoleAfter(t *testing.T, f *tenantFx, userID, role string) {
	t.Cleanup(func() {
		f.office().do(t, "PUT", "/api/v1/users/"+userID+"/roles", map[string]any{"roles": []string{role}})
	})
}

// TestPDLCannotGrantOrTakeOverHigherRoles: a pdl user who could create, promote
// or reset an office login would gain its rights. pdl may grant pdl, whose
// rights do not exceed its own.
func TestPDLCannotGrantOrTakeOverHigherRoles(t *testing.T) {
	a, _ := tenants(t)
	pdl := a.user(t, "pdl")
	ids := loginIDs(t, a)
	before := a.office().get(t, "/api/v1/users").body
	for _, body := range []map[string]any{{"role": "office"}, {"roles": []string{"pdl", "buero"}}} {
		body["email"], body["employeeId"] = "security-probe@example.invalid", a.first(t, "employee")
		if res := pdl.do(t, "POST", "/api/v1/users", body); res.status != http.StatusForbidden {
			t.Errorf("pdl creates an office login with %v: status %d, want 403: %s", body, res.status, res.body)
		}
	}
	if res := pdl.do(t, "PUT", "/api/v1/users/"+ids["field"]+"/role", map[string]any{"role": "office"}); res.status != http.StatusForbidden {
		t.Errorf("pdl promotes a field login to office: status %d, want 403: %s", res.status, res.body)
	}
	if res := pdl.do(t, "PUT", "/api/v1/users/"+ids["field"]+"/roles", map[string]any{"roles": []string{"buero"}}); res.status != http.StatusForbidden {
		t.Errorf("pdl gives a field login buero: status %d, want 403: %s", res.status, res.body)
	}
	for _, path := range []string{"/block", "/unblock", "/password-reset", "/invitation"} {
		if res := pdl.do(t, "POST", "/api/v1/users/"+ids["office"]+path, nil); res.status != http.StatusForbidden {
			t.Errorf("pdl calls %s on an office login: status %d, want 403: %s", path, res.status, res.body)
		}
	}
	if after := a.office().get(t, "/api/v1/users").body; string(after) != string(before) {
		t.Error("the logins changed during the escalation probes")
	}
}

// TestTeamLeadCannotTakeOverAnotherTeam: a team lead who may manage logins
// must not reset the password of a team lead of another team and sign in
// with that team's reach.
func TestTeamLeadCannotTakeOverAnotherTeam(t *testing.T) {
	a, _ := tenants(t)
	role := probeRole(t, a.office(), []string{"zugaenge.verwalten"})
	suffix := strings.ToLower(rand.Text()[:6])
	leadA, leadAID := throwawayLogin(t, a, "Security A "+suffix, "teamleitung", role)
	dropRoleAfter(t, a, leadAID, "teamleitung")
	_, leadBID := throwawayLogin(t, a, "Security B "+suffix, "teamleitung")
	_, peerID := throwawayLogin(t, a, "Security A "+suffix, "betreuungskraft")

	for _, path := range []string{"/password-reset", "/block", "/invitation"} {
		if res := leadA.do(t, "POST", "/api/v1/users/"+leadBID+path, nil); res.status != http.StatusForbidden {
			t.Errorf("team lead A calls %s on team lead B: status %d, want 403: %s", path, res.status, res.body)
		}
	}
	if res := leadA.do(t, "PUT", "/api/v1/users/"+leadBID+"/roles", map[string]any{"roles": []string{"betreuungskraft"}}); res.status != http.StatusForbidden {
		t.Errorf("team lead A changes team lead B's roles: status %d, want 403: %s", res.status, res.body)
	}
	if res := leadA.do(t, "POST", "/api/v1/users/"+peerID+"/password-reset", nil); res.status != http.StatusOK {
		t.Errorf("team lead A resets a login of its own team: status %d, want 200: %s", res.status, res.body)
	}
}

// TestCustomRoleCannotEscalate: a login that manages roles and logins through
// an own role must not pass on rights it lacks, neither through a new role,
// nor by widening its own role, nor by taking buero.
func TestCustomRoleCannotEscalate(t *testing.T) {
	a, _ := tenants(t)
	role := probeRole(t, a.office(), []string{"rollen.verwalten", "zugaenge.verwalten"})
	probe, probeID := throwawayLogin(t, a, "Security", "betreuungskraft", role)
	dropRoleAfter(t, a, probeID, "betreuungskraft")
	ids := loginIDs(t, a)

	for name, res := range map[string]response{
		"create a role with mandant.verwalten": probe.do(t, "POST", "/api/v1/roles", map[string]any{
			"key": "probe-escalation", "name": "Probe", "kind": "personal", "permissions": []string{"mandant.verwalten"}}),
		"widen its own role": probe.do(t, "PUT", "/api/v1/roles/"+role, map[string]any{
			"name": "Probe", "permissions": []string{"rollen.verwalten", "zugaenge.verwalten", "mandant.verwalten"}}),
		"give another login buero": probe.do(t, "PUT", "/api/v1/users/"+ids["field"]+"/roles", map[string]any{"roles": []string{"buero"}}),
		"reset the office login":   probe.do(t, "POST", "/api/v1/users/"+ids["office"]+"/password-reset", nil),
	} {
		if res.status != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403: %s", name, res.status, res.body)
		}
	}
	if res := probe.do(t, "PUT", "/api/v1/users/"+probeID+"/roles", map[string]any{"roles": []string{"buero"}}); res.status != http.StatusBadRequest {
		t.Errorf("give itself buero: status %d, want 400: %s", res.status, res.body)
	}
	for _, r := range a.office().get(t, "/api/v1/roles").items(t) {
		if r["key"] == role && len(r["permissions"].([]any)) != 2 {
			t.Errorf("the probe role changed: %v", r["permissions"])
		}
	}
}

// TestTheLastOfficeLoginStays: even a login holding every permission must not
// take buero from the tenant's last active office login or block it.
func TestTheLastOfficeLoginStays(t *testing.T) {
	a, _ := tenants(t)
	var offices []string
	for _, u := range a.office().get(t, "/api/v1/users").items(t) {
		for _, key := range roleKeys(u) {
			if key == "buero" && u["active"] == true {
				offices = append(offices, u["id"].(string))
			}
		}
	}
	if len(offices) != 1 {
		t.Skipf("tenant A has %d active office logins", len(offices))
	}
	var all []string
	for _, group := range a.office().get(t, "/api/v1/permissions").items(t) {
		for _, p := range group["permissions"].([]any) {
			p := p.(map[string]any)
			grant := p["key"].(string)
			if len(p["scopes"].([]any)) > 0 {
				grant += ":alle"
			}
			all = append(all, grant)
		}
	}
	role := probeRole(t, a.office(), all)
	admin, adminID := throwawayLogin(t, a, "Security", role)
	dropRoleAfter(t, a, adminID, "betreuungskraft")

	office := offices[0]
	if res := admin.do(t, "PUT", "/api/v1/users/"+office+"/roles", map[string]any{"roles": []string{role}}); res.status != http.StatusConflict {
		t.Errorf("take buero from the last office login: status %d, want 409: %s", res.status, res.body)
		admin.do(t, "PUT", "/api/v1/users/"+office+"/roles", map[string]any{"roles": []string{"buero"}})
	}
	if res := admin.do(t, "POST", "/api/v1/users/"+office+"/block", nil); res.status != http.StatusConflict {
		t.Errorf("block the last office login: status %d, want 409: %s", res.status, res.body)
		admin.do(t, "POST", "/api/v1/users/"+office+"/unblock", nil)
	}
}

func TestNobodyManagesTheirOwnLogin(t *testing.T) {
	a, _ := tenants(t)
	for _, role := range []string{"office", "pdl"} {
		s := a.user(t, role)
		self := s.get(t, "/api/v1/me").json(t)["id"].(string)
		for _, path := range []string{"/block", "/password-reset"} {
			if res := s.do(t, "POST", "/api/v1/users/"+self+path, nil); is2xx(res.status) {
				t.Errorf("%s calls %s on its own login: status %d", role, path, res.status)
			}
		}
		if res := s.do(t, "PUT", "/api/v1/users/"+self+"/role", map[string]any{"role": "office"}); is2xx(res.status) {
			t.Errorf("%s changes its own role: status %d", role, res.status)
		}
		if res := s.do(t, "PUT", "/api/v1/users/"+self+"/roles", map[string]any{"roles": []string{"buero", "pdl"}}); is2xx(res.status) {
			t.Errorf("%s changes its own roles: status %d", role, res.status)
		}
	}
}
