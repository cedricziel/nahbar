package api

import "testing"

func TestRBACForbiddenWrites(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	generate := generateMarch(fx.ClientID)
	assignment := map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
		"weekday": 1, "startTime": "09:00", "endTime": "10:00", "validFrom": "2030-01-01", "active": true,
	}
	for _, tc := range []struct {
		role, method, path string
		body               any
	}{
		{"field", "POST", "/api/v1/clients", clientBody()},
		{"field", "POST", "/api/v1/invoices/generate", generate},
		{"field", "POST", "/api/v1/assignments", assignment},
		{"field", "POST", "/api/v1/employees", employeeBody()},
		{"field", "GET", "/api/v1/clients", nil},
		{"teamlead", "POST", "/api/v1/clients", clientBody()},
		{"teamlead", "POST", "/api/v1/invoices/generate", generate},
		{"client", "POST", "/api/v1/clients", clientBody()},
		{"client", "POST", "/api/v1/invoices/generate", generate},
		{"client", "POST", "/api/v1/assignments", assignment},
		{"client", "GET", "/api/v1/employees", nil},
		{"client", "GET", "/api/v1/visits", nil},
		{"client", "GET", "/api/v1/absences", nil},
		{"client", "POST", "/api/v1/absences", map[string]string{"type": "sick", "startDate": "2030-06-10", "endDate": "2030-06-10"}},
	} {
		t.Run(tc.role+" "+tc.method+" "+tc.path, func(t *testing.T) {
			e.expect(t, 403, tc.method, tc.path, fx.Tokens[tc.role], tc.body)
		})
	}
	e.expect(t, 201, "POST", "/api/v1/clients", fx.Tokens["office"], clientBody())
	e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["teamlead"], assignment)
}

func TestRBACAbsenceApproval(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	otherTeam := e.addEmployee(t, fx.ID, "Team B")
	request := func(employeeID, start string) string {
		return e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
			VALUES ($1,$2,'vacation',$3,$3,1) RETURNING id::text`, fx.ID, employeeID, start)
	}
	own, foreign := request(fx.EmployeeID, "2030-06-10"), request(otherTeam, "2030-06-11")

	e.expect(t, 403, "POST", "/api/v1/absences/"+own+"/approve", fx.Tokens["field"], nil)
	e.expect(t, 403, "POST", "/api/v1/absences/"+foreign+"/approve", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "POST", "/api/v1/absences/"+own+"/approve", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "POST", "/api/v1/absences/"+foreign+"/approve", fx.Tokens["office"], nil)
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, foreign); got != "approved" {
		t.Fatalf("status %s", got)
	}
}

func TestRBACFieldScope(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.addEmployee(t, fx.ID, "Team A")

	// A field user can only file absences for themselves, whatever the payload says.
	out := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["field"], map[string]string{
		"employeeId": other, "type": "vacation", "startDate": "2030-06-10", "endDate": "2030-06-10"})
	if out["employeeId"] != fx.EmployeeID {
		t.Fatalf("absence filed for %v, want own employee", out["employeeId"])
	}

	// Master data is office business: field users only get their own employee record.
	token := fx.Tokens["field"]
	e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID, token, nil)
	e.expect(t, 403, "GET", "/api/v1/employees/"+other, token, nil)
	e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, token, nil)
}

func TestRBACClientRole(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	otherClient := e.addClient(t, fx)
	invoice := func(clientID string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end) VALUES ($1,$2,'2026-03-01','2026-03-31') RETURNING id::text`, fx.ID, clientID)
	}
	mine, theirs := invoice(fx.ClientID), invoice(otherClient)
	token := fx.Tokens["client"]

	items := e.expect(t, 200, "GET", "/api/v1/invoices", token, nil)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != mine {
		t.Fatalf("client sees invoices %v, want only own", items)
	}
	e.expect(t, 200, "GET", "/api/v1/invoices/"+mine, token, nil)
	e.expect(t, 403, "GET", "/api/v1/invoices/"+theirs, token, nil)
	e.expect(t, 403, "GET", "/api/v1/invoices/"+theirs+"/pdf", token, nil)
	e.expect(t, 403, "POST", "/api/v1/invoices/"+mine+"/issue", token, nil)

	clients := e.expect(t, 200, "GET", "/api/v1/clients", token, nil)["items"].([]any)
	if len(clients) != 1 || clients[0].(map[string]any)["id"] != fx.ClientID {
		t.Fatalf("client sees clients %v, want only self", clients)
	}
	e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, token, nil)
	e.expect(t, 403, "GET", "/api/v1/clients/"+otherClient, token, nil)
	e.expect(t, 403, "PUT", "/api/v1/clients/"+fx.ClientID, token, clientBody())
	e.expect(t, 403, "GET", "/api/v1/employees/"+fx.EmployeeID, token, nil)
}
