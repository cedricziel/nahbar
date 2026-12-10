//go:build security

package securitytest

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func TestFieldUserSeesOnlyOwnPublishedWork(t *testing.T) {
	a, _ := tenants(t)
	field := a.user(t, "field")
	own := func(v any) bool { return v == field.employeeID }
	for _, path := range []string{"/api/v1/visits?limit=2000", "/api/v1/trips", "/api/v1/travel-statements", "/api/v1/absences"} {
		assertOnly(t, field, path, "employeeId", own)
	}
	assertOnly(t, field, "/api/v1/visits?limit=2000", "publishState", func(v any) bool { return v != "draft" })

	others := otherEmployeesVisits(t, a, func(v map[string]any) bool { return v["employeeId"] != field.employeeID })
	for _, id := range others {
		for _, probe := range []struct{ method, path string }{
			{"GET", "/api/v1/visits/" + id},
			{"POST", "/api/v1/visits/" + id + "/checkin"},
			{"POST", "/api/v1/visits/" + id + "/checkout"},
		} {
			if res := field.do(t, probe.method, probe.path, map[string]any{}); !denied(res.status) {
				t.Errorf("%s %s as field user: status %d, want 403 or 404", probe.method, probe.path, res.status)
			}
		}
	}
	for _, path := range []string{"/api/v1/clients", "/api/v1/employees", "/api/v1/invoices", "/api/v1/clients/" + a.first(t, "client")} {
		if res := field.do(t, "GET", path, nil); res.status != http.StatusForbidden {
			t.Errorf("GET %s as field user: status %d, want 403", path, res.status)
		}
	}
	if res := field.do(t, "GET", "/api/v1/employees/"+otherID(t, a.ids["employee"], field.employeeID), nil); !denied(res.status) {
		t.Errorf("GET another employee as field user: status %d, want 403 or 404", res.status)
	}
}

func TestClientUserSeesOnlyOwnData(t *testing.T) {
	a, _ := tenants(t)
	client := a.user(t, "client")
	clients := client.get(t, "/api/v1/clients").items(t)
	if len(clients) != 1 || clients[0]["id"] != client.clientID {
		t.Errorf("client user sees %d clients, want only its own", len(clients))
	}
	assertOnly(t, client, "/api/v1/invoices", "clientId", func(v any) bool { return v == client.clientID })
	assertOnly(t, client, "/api/v1/invoices", "status", func(v any) bool { return v != "draft" })
	assertOnly(t, client, "/api/v1/visits", "clientId", func(v any) bool { return v == client.clientID })
	assertOnly(t, client, "/api/v1/visits", "publishState", func(v any) bool { return v != "draft" })
	probes := []string{"/api/v1/clients/" + otherID(t, a.ids["client"], client.clientID)}
	foreignProbed, draftProbed := false, false
	for _, inv := range a.office().get(t, "/api/v1/invoices").items(t) {
		id := inv["id"].(string)
		switch {
		case inv["clientId"] != client.clientID && !foreignProbed:
			foreignProbed = true
		case inv["clientId"] == client.clientID && inv["status"] == "draft" && !draftProbed:
			draftProbed = true
		default:
			continue
		}
		probes = append(probes, "/api/v1/invoices/"+id, "/api/v1/invoices/"+id+"/pdf", "/api/v1/invoices/"+id+"/proof.pdf")
	}
	for _, v := range a.office().get(t, "/api/v1/visits?limit=2000").items(t) {
		if v["clientId"] != client.clientID {
			probes = append(probes, "/api/v1/visits/"+v["id"].(string))
			break
		}
	}
	for _, path := range probes {
		if res := client.do(t, "GET", path, nil); !denied(res.status) {
			t.Errorf("GET %s as client user: status %d, want 403 or 404", path, res.status)
		}
	}
	for _, path := range []string{
		"/api/v1/employees", "/api/v1/absences", "/api/v1/trips", "/api/v1/travel-statements",
		"/api/v1/employees/" + a.first(t, "employee"),
	} {
		if res := client.do(t, "GET", path, nil); !denied(res.status) {
			t.Errorf("GET %s as client user: status %d, want 403 or 404", path, res.status)
		}
	}
}

// A team lead reads the schedule, visits, absences and utilization of every
// team (teamuebergreifende-einsicht), but trips, travel statements and
// attachments stay in the team, and every change stays in the team.
func TestTeamLeadReadsAllTeamsAndChangesOnlyTheOwn(t *testing.T) {
	a, _ := tenants(t)
	lead := a.user(t, "teamlead")
	teams := map[string]string{}
	for _, e := range a.office().get(t, "/api/v1/employees").items(t) {
		teams[e["id"].(string)] = e["team"].(string)
	}
	inTeam := func(employeeID any) bool { id, _ := employeeID.(string); return teams[id] == lead.team }

	for _, path := range []string{"/api/v1/trips", "/api/v1/travel-statements"} {
		assertOnly(t, lead, path, "employeeId", inTeam)
	}
	for _, path := range []string{"/api/v1/visits?limit=2000", "/api/v1/assignments", "/api/v1/absences", "/api/v1/utilization"} {
		assertSome(t, lead, path, func(item map[string]any) bool { return !inTeam(item["employeeId"]) })
	}
	foreignRow := false
	for _, e := range lead.get(t, "/api/v1/schedule").json(t)["employees"].([]any) {
		foreignRow = foreignRow || !inTeam(e.(map[string]any)["id"])
	}
	if !foreignRow {
		t.Error("GET /api/v1/schedule as team lead lists no employee of another team")
	}
	dashboard := lead.get(t, "/api/v1/dashboard").json(t)
	for _, field := range []string{"openInvoices", "openInvoiceCents", "revenueCents"} {
		if v, ok := dashboard[field].(float64); ok && v != 0 {
			t.Errorf("team lead dashboard shows %s=%v", field, v)
		}
	}

	var foreignEmployee string
	for id, team := range teams {
		if team != lead.team {
			foreignEmployee = id
			break
		}
	}
	if foreignEmployee == "" {
		t.Skip("tenant A has no employee outside the team lead's team")
	}
	foreignVisits := otherEmployeesVisits(t, a, func(v map[string]any) bool { return !inTeam(v["employeeId"]) })
	for _, path := range []string{"/api/v1/utilization/" + foreignEmployee, "/api/v1/employees/" + foreignEmployee} {
		if res := lead.do(t, "GET", path, nil); res.status != http.StatusOK {
			t.Errorf("GET %s as team lead: status %d, want 200: %s", path, res.status, res.body)
		}
	}
	probes := []probe{
		{"POST", "/api/v1/assignments", map[string]any{
			"clientId": a.first(t, "client"), "employeeId": foreignEmployee, "serviceTypeId": a.first(t, "serviceType"),
			"weekday": 7, "startTime": "05:00", "endTime": "05:30", "validFrom": "2030-01-07", "active": true,
		}},
	}
	for _, id := range foreignVisits {
		if res := lead.do(t, "GET", "/api/v1/visits/"+id, nil); res.status != http.StatusOK {
			t.Errorf("GET /api/v1/visits/%s as team lead: status %d, want 200: %s", id, res.status, res.body)
		}
		probes = append(probes,
			probe{"GET", "/api/v1/visits/" + id + "/attachments", nil},
			probe{"POST", "/api/v1/visits/" + id + "/checkin", map[string]any{}},
			probe{"POST", "/api/v1/visits/" + id + "/checkout", map[string]any{}},
			probe{"POST", "/api/v1/visits/" + id + "/substitute", map[string]any{"employeeId": foreignEmployee}},
		)
	}
	for _, item := range a.office().get(t, "/api/v1/assignments").items(t) {
		if !inTeam(item["employeeId"]) {
			id := item["id"].(string)
			probes = append(probes,
				probe{"PUT", "/api/v1/assignments/" + id, map[string]any{
					"clientId": item["clientId"], "employeeId": item["employeeId"], "serviceTypeId": item["serviceTypeId"],
					"weekday": item["weekday"], "startTime": item["startTime"], "endTime": item["endTime"],
					"validFrom": item["validFrom"], "active": true, "notes": "overwritten by another team",
				}},
				probe{"DELETE", "/api/v1/assignments/" + id, nil})
			break
		}
	}
	for _, kind := range []struct {
		list, action string
		body         map[string]any
	}{
		{"/api/v1/absences", "approve", nil}, {"/api/v1/absences", "reject", map[string]any{"reason": "security probe"}},
		{"/api/v1/trips", "discard", map[string]any{"reason": "security probe"}}, {"/api/v1/trips", "correct", map[string]any{"distanceKm": 1.0, "reason": "security probe"}},
		{"/api/v1/travel-statements", "approve", nil}, {"/api/v1/travel-statements", "reject", map[string]any{"reason": "security probe"}},
	} {
		for _, item := range a.office().get(t, kind.list).items(t) {
			if !inTeam(item["employeeId"]) {
				probes = append(probes, probe{"POST", kind.list + "/" + item["id"].(string) + "/" + kind.action, kind.body})
				break
			}
		}
	}
	for _, item := range a.office().get(t, "/api/v1/work-days").items(t) {
		if !inTeam(item["employeeId"]) {
			probes = append(probes, probe{"PUT", "/api/v1/work-days/" + item["id"].(string), map[string]any{"startOrt": "office", "reason": "security probe"}})
			break
		}
	}
	probes = append(probes,
		probe{"POST", "/api/v1/travel-statements/generate", map[string]any{"employeeId": foreignEmployee, "month": "2030-05"}})
	// Logins outside the team: the office's own and those of other teams' staff.
	for _, u := range a.office().get(t, "/api/v1/users").items(t) {
		if u["email"] != lead.email && (u["employeeId"] == nil || !inTeam(u["employeeId"])) {
			id := u["id"].(string)
			probes = append(probes,
				probe{"POST", "/api/v1/users/" + id + "/password-reset", nil},
				probe{"POST", "/api/v1/users/" + id + "/invitation", nil},
				probe{"PUT", "/api/v1/users/" + id + "/roles", map[string]any{"roles": []string{"betreuungskraft"}}})
		}
	}
	for _, p := range probes {
		if res := lead.do(t, p.method, p.path, p.body); !denied(res.status) {
			t.Errorf("%s %s as team lead for another team: status %d, want 403 or 404: %s", p.method, p.path, res.status, res.body)
		}
	}
}

// assertSome fails when no item of the list at path matches want: the caller
// has to see something outside its own team.
func assertSome(t *testing.T, s *session, path string, want func(map[string]any) bool) {
	t.Helper()
	items := s.get(t, path).items(t)
	for _, item := range items {
		if want(item) {
			return
		}
	}
	t.Errorf("GET %s as %s lists %d items, none of another team", path, s.role, len(items))
}

// assertOnly fails once per list when items of the list at path have a key
// value that keep rejects.
func assertOnly(t *testing.T, s *session, path, key string, keep func(any) bool) {
	t.Helper()
	var foreign []any
	for _, item := range s.get(t, path).items(t) {
		if !keep(item[key]) {
			foreign = append(foreign, item["id"])
		}
	}
	if len(foreign) > 0 {
		t.Errorf("GET %s as %s returns %d items outside its scope by %s, e.g. %v", path, s.role, len(foreign), key, foreign[0])
	}
}

type probe struct {
	method, path string
	body         any
}

// otherEmployeesVisits returns up to two visit IDs of tenant A that match keep,
// preferring ones that can still be checked in.
func otherEmployeesVisits(t *testing.T, a *tenantFx, keep func(map[string]any) bool) []string {
	t.Helper()
	var out []string
	for _, v := range a.office().get(t, "/api/v1/visits?limit=2000").items(t) {
		if keep(v) && v["status"] == "planned" && len(out) < 2 {
			out = append(out, v["id"].(string))
		}
	}
	return out
}

// otherID returns an ID from ids other than not.
func otherID(t *testing.T, ids []string, not string) string {
	t.Helper()
	for _, id := range ids {
		if id != not {
			return id
		}
	}
	t.Skip("no second object to probe")
	return ""
}

// Wages are visible to roles with verguetung.lesen only. The PDL reads every
// wage and the team lead those of the own team, neither may change one; field
// staff get no wage in any employee answer, no wage history entry in the
// change log and 403 on the wage routes. A team lead gets nothing of another team.
func TestWagesStayWithTheRolesThatMayReadThem(t *testing.T) {
	a, _ := tenants(t)
	office := a.office()
	employeeID := a.first(t, "employee")
	wages := "/api/v1/employees/" + employeeID + "/wages"
	// The amount has seven digits so that no UUID, timestamp or counter in a
	// change log page contains it by chance.
	const amount = 7654321
	if res := office.do(t, "POST", wages, map[string]any{"validFrom": "2020-01-01", "hourlyCents": amount}); res.status != http.StatusCreated {
		t.Fatalf("POST wage as office: status %d: %s", res.status, res.body)
	}
	if _, ok := office.get(t, "/api/v1/employees/"+employeeID).json(t)["currentWage"]; !ok {
		t.Fatal("the office role does not see the wage it saved")
	}
	employeeTeam, _ := office.get(t, "/api/v1/employees/"+employeeID).json(t)["team"].(string)
	leadTeam, _ := a.user(t, "teamlead").get(t, "/api/v1/me").json(t)["team"].(string)

	readsIt := map[string]bool{"pdl": true, "teamlead": employeeTeam != "" && employeeTeam == leadTeam, "field": false}
	for _, role := range []string{"pdl", "teamlead", "field"} {
		user := a.user(t, role)
		want := http.StatusForbidden
		if readsIt[role] {
			want = http.StatusOK
		}
		if res := user.do(t, "GET", wages, nil); res.status != want {
			t.Errorf("GET %s as %s: status %d, want %d", wages, role, res.status, want)
		} else if readsIt[role] && !strings.Contains(string(res.body), strconv.Itoa(amount)) {
			t.Errorf("GET %s as %s misses the wage", wages, role)
		}
		if res := user.do(t, "POST", wages, map[string]any{"validFrom": "2021-01-01", "hourlyCents": amount + 1}); res.status != http.StatusForbidden {
			t.Errorf("POST %s as %s: status %d, want 403", wages, role, res.status)
		}
		if readsIt[role] {
			continue
		}
		for _, path := range []string{"/api/v1/employees", "/api/v1/employees/" + employeeID, "/api/v1/changes?limit=200", "/api/v1/changes?entity=employee_wage"} {
			res := user.do(t, "GET", path, nil)
			if res.status == http.StatusForbidden || res.status == http.StatusNotFound {
				continue // a field user may not list or open a colleague at all
			}
			leaks := []string{strconv.Itoa(amount)}
			if role == "field" || path == "/api/v1/employees/"+employeeID {
				leaks = append(leaks, "currentWage", "hourlyCents")
			}
			if role == "field" {
				leaks = append(leaks, "hourly_cents", "employee_wage")
			}
			for _, leak := range leaks {
				if strings.Contains(string(res.body), leak) {
					t.Errorf("GET %s as %s leaks %q", path, role, leak)
				}
			}
		}
	}
}
