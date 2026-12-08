package api

import (
	"testing"
	"time"
)

// Story: mandanten-und-zugriff: Feldkraft oder Kunde öffnet den Wochenplan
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
		{"client", "GET", "/api/v1/absences", nil},
		{"client", "POST", "/api/v1/absences", map[string]string{"type": "sick", "startDate": "2030-06-11", "endDate": "2030-06-11"}},
		// Series and the week plan show every employee's and client's schedule.
		{"field", "GET", "/api/v1/assignments", nil},
		{"field", "GET", "/api/v1/schedule", nil},
		{"client", "GET", "/api/v1/assignments", nil},
		{"client", "GET", "/api/v1/schedule", nil},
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
		"employeeId": other, "type": "vacation", "startDate": "2030-06-11", "endDate": "2030-06-11"})
	if out["employeeId"] != fx.EmployeeID {
		t.Fatalf("absence filed for %v, want own employee", out["employeeId"])
	}

	// Master data is office business: field users only get their own employee record.
	token := fx.Tokens["field"]
	e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID, token, nil)
	e.expect(t, 403, "GET", "/api/v1/employees/"+other, token, nil)
	e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, token, nil)
}

// Story: mandanten-und-zugriff: Kunde sieht fremde Rechnung
// Story: rechnungsstellung: Kunde ruft eigene Rechnung ab
func TestRBACClientRole(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	otherClient := e.addClient(t, fx)
	invoice := func(clientID string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status) VALUES ($1,$2,'2026-03-01','2026-03-31','issued') RETURNING id::text`, fx.ID, clientID)
	}
	mine, theirs := invoice(fx.ClientID), invoice(otherClient)
	token := fx.Tokens["client"]

	items := e.expect(t, 200, "GET", "/api/v1/invoices", token, nil)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != mine {
		t.Fatalf("client sees invoices %v, want only own", items)
	}
	e.expect(t, 200, "GET", "/api/v1/invoices/"+mine, token, nil)
	if got := e.raw("GET", "/api/v1/invoices/"+mine+"/pdf", token).Code; got != 200 {
		t.Fatalf("own invoice PDF: status %d, want 200", got)
	}
	e.expect(t, 404, "GET", "/api/v1/invoices/"+theirs, token, nil)
	e.expect(t, 404, "GET", "/api/v1/invoices/"+theirs+"/pdf", token, nil)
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

// A client sees the published visits of its own care and only the first name
// of the carer; drafts, other clients and the carer's notes stay hidden.
//
// Story: rollenbasierte-navigation: Kunde ruft Einsätze ab
// Story: rollenbasierte-navigation: Kunde ruft einen fremden Einsatz ab
func TestRBACClientVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	otherClient := e.addClient(t, fx)
	start := time.Date(2030, 6, 10, 9, 0, 0, 0, time.UTC)
	published := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
	e.addVisit(t, fx, fx.ClientID, "planned", start.AddDate(0, 0, 1), 60)
	foreign := e.addVisit(t, fx, otherClient, "completed", start, 60)
	e.exec(t, `UPDATE visits SET published_at=now(), notes='intern' WHERE id IN ($1,$2)`, published, foreign)
	token := fx.Tokens["client"]

	items := e.expect(t, 200, "GET", "/api/v1/visits?clientId="+otherClient, token, nil)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("client sees visits %v, want only its one published visit", items)
	}
	visit := items[0].(map[string]any)
	if _, leaked := visit["notes"]; leaked || visit["id"] != published || visit["employeeName"] != "Erika" {
		t.Fatalf("client visit %v, want own visit with the carer's first name and no notes", visit)
	}
	one := e.expect(t, 200, "GET", "/api/v1/visits/"+published, token, nil)
	if _, leaked := one["notes"]; leaked || one["employeeName"] != "Erika" {
		t.Fatalf("client visit detail %v, want the carer's first name and no notes", one)
	}
	e.expect(t, 403, "GET", "/api/v1/visits/"+foreign, token, nil)
}

// Story: mandanten-und-zugriff: Feldkraft öffnet Rechnungen
// Story: mandanten-und-zugriff: Teamleitung öffnet Rechnungen
// Story: rechnungsstellung: Teamleitung ruft Rechnungs-PDF ab

// Invoices carry client names, amounts and care data; only billing roles and
// the owning client may read them.
func TestRBACInvoiceReadsAreLimitedToBillingRoles(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status) VALUES ($1,$2,'2026-03-01','2026-03-31','issued') RETURNING id::text`, fx.ID, fx.ClientID)
	paths := []string{
		"/api/v1/invoices", "/api/v1/invoices/" + invoice, "/api/v1/invoices/" + invoice + "/pdf",
		"/api/v1/dunning", "/api/v1/invoices/" + invoice + "/dunning", "/api/v1/invoices/" + invoice + "/dunning/1/pdf",
	}
	for _, role := range []string{"field", "teamlead"} {
		for _, path := range paths {
			e.expect(t, 403, "GET", path, fx.Tokens[role], nil)
		}
	}
	for _, role := range []string{"office", "pdl"} {
		for _, path := range paths[:2] {
			e.expect(t, 200, "GET", path, fx.Tokens[role], nil)
		}
	}
}

// Story: mandanten-und-zugriff: Kundenbenutzer ohne Kundenzuordnung
func TestClientWithoutClientLinkSeesNoInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status) VALUES ($1,$2,'2026-03-01','2026-03-31','issued') RETURNING id::text`, fx.ID, fx.ClientID)
	email := "orphan@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1,$2,$3,'Ohne Kunde','client')`, fx.ID, email, e.hash)
	token := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
	items := e.expect(t, 200, "GET", "/api/v1/invoices", token, nil)["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("client without client link sees %d invoices, want none", len(items))
	}
}

// Story: mandanten-und-zugriff: Teamleitung sieht Abrechnungskennzahlen
func TestDashboardHidesBillingFiguresFromTeamLeads(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, total_cents)
		VALUES ($1,$2,'2026-03-01','2026-03-31','issued',12300)`, fx.ID, fx.ClientID)
	office := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)
	if office["openInvoices"] != float64(1) || office["openInvoiceCents"] != float64(12300) {
		t.Fatalf("office dashboard: %v", office)
	}
	lead := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["teamlead"], nil)
	if lead["openInvoices"] != float64(0) || lead["openInvoiceCents"] != float64(0) || lead["revenueCents"] != float64(0) {
		t.Fatalf("team lead dashboard exposes billing figures: %v", lead)
	}
}

// API keys act with their owner's role, so only the roles that create and
// revoke them may see the tenant's keys.
func TestRBACAPIKeyList(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"teamlead", "field", "client"} {
		e.expect(t, 403, "GET", "/api/v1/api-keys", fx.Tokens[role], nil)
	}
	for _, role := range []string{"office", "pdl"} {
		e.expect(t, 200, "GET", "/api/v1/api-keys", fx.Tokens[role], nil)
	}
}
