package api

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Story: mandanten-und-zugriff: Fremden Kunden abrufen

// TestTenantIsolationAPI proves tenant B can neither see nor change tenant A's
// records through the HTTP API.
func TestTenantIsolationAPI(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	day := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	visitID := e.addVisit(t, a, a.ClientID, "completed", day, 60)
	invoiceID := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, payer_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,$3,'2026-03-01','2026-03-31','draft',3000,3000) RETURNING id::text`, a.ID, a.ClientID, a.PayerID)
	office := b.Tokens["office"]

	for _, path := range []string{
		"/api/v1/clients/" + a.ClientID, "/api/v1/employees/" + a.EmployeeID,
		"/api/v1/invoices/" + invoiceID, "/api/v1/invoices/" + invoiceID + "/pdf",
		"/api/v1/visits/" + visitID,
	} {
		e.expect(t, 404, "GET", path, office, nil)
	}
	e.expect(t, 404, "PUT", "/api/v1/clients/"+a.ClientID, office, clientBody())
	e.expect(t, 404, "PUT", "/api/v1/employees/"+a.EmployeeID, office, employeeBody())
	for _, path := range []string{
		"/api/v1/invoices/" + invoiceID + "/issue", "/api/v1/invoices/" + invoiceID + "/pay",
		"/api/v1/invoices/" + invoiceID + "/cancel", "/api/v1/visits/" + visitID + "/checkin",
		"/api/v1/visits/" + visitID + "/checkout",
	} {
		e.expect(t, 404, "POST", path, office, nil)
	}
	e.expect(t, 404, "POST", "/api/v1/invoices/generate", office, map[string]string{
		"clientId": a.ClientID, "periodStart": "2026-03-01", "periodEnd": "2026-03-31"})

	foreign := map[any]bool{a.ClientID: true, a.EmployeeID: true, invoiceID: true, visitID: true}
	for _, list := range []string{"clients", "employees", "invoices", "visits"} {
		for _, it := range e.expect(t, 200, "GET", "/api/v1/"+list, office, nil)["items"].([]any) {
			if foreign[it.(map[string]any)["id"]] {
				t.Fatalf("%s list leaks tenant A data: %v", list, it)
			}
		}
	}

	if got := e.scalar(t, `SELECT first_name FROM clients WHERE id=$1`, a.ClientID); got != "Karl" {
		t.Fatalf("tenant A client was modified: %s", got)
	}
	if got := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, invoiceID); got != "draft" {
		t.Fatalf("tenant A invoice was modified: %s", got)
	}
	if got := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, visitID); got != "completed" {
		t.Fatalf("tenant A visit was modified: %s", got)
	}
}

// TestRLSEnforcedByDatabase bypasses every WHERE clause in the handlers and
// queries the tables as the application role with a foreign tenant context.
func TestRLSEnforcedByDatabase(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.addVisit(t, a, a.ClientID, "completed", time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end) VALUES ($1,$2,'2026-03-01','2026-03-31')`, a.ID, a.ClientID)

	if got := e.scalar(t, `SELECT (rolsuper OR rolbypassrls)::text FROM pg_roles WHERE rolname='matthias_app'`); got != "false" {
		t.Fatalf("matthias_app bypasses RLS: %s", got)
	}

	ctx := context.Background()
	count := func(tx pgx.Tx, sql string, args ...any) int {
		var n int
		if err := tx.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range []string{"payers", "service_types", "employees", "clients", "visits", "invoices"} {
		e.inTenant(t, b.ID, func(tx pgx.Tx) {
			if n := count(tx, `SELECT count(*) FROM `+table+` WHERE tenant_id=$1`, a.ID); n != 0 {
				t.Errorf("%s: tenant B sees %d rows of tenant A", table, n)
			}
			if n := count(tx, `SELECT count(*) FROM `+table); n > 1 {
				t.Errorf("%s: tenant B sees %d rows, want at most its own", table, n)
			}
		})
	}
	e.inTenant(t, b.ID, func(tx pgx.Tx) {
		tag, err := tx.Exec(ctx, `UPDATE clients SET first_name='Hacked' WHERE id=$1`, a.ClientID)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("update across tenants: rows=%d err=%v", tag.RowsAffected(), err)
		}
		tag, err = tx.Exec(ctx, `DELETE FROM clients WHERE id=$1`, a.ClientID)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("delete across tenants: rows=%d err=%v", tag.RowsAffected(), err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date) VALUES ($1,'X','Y','1940-01-01')`, a.ID); err == nil {
			t.Error("insert into foreign tenant succeeded")
		}
	})
	e.inTenant(t, "", func(tx pgx.Tx) {
		if n := count(tx, `SELECT count(*) FROM clients`); n != 0 {
			t.Errorf("no tenant context still shows %d clients", n)
		}
	})
	if got := e.scalar(t, `SELECT first_name FROM clients WHERE id=$1`, a.ClientID); got != "Karl" {
		t.Fatalf("tenant A client changed: %s", got)
	}
}

// Story: mandanten-und-zugriff: Verweis auf fremde Datensätze

// TestAssignmentsRejectForeignReferences: foreign keys are checked without
// row-level security, so the handler must make sure every referenced row
// belongs to the caller's tenant.
func TestAssignmentsRejectForeignReferences(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	office := a.Tokens["office"]
	body := func(clientID, employeeID, serviceID string) map[string]any {
		return map[string]any{
			"clientId": clientID, "employeeId": employeeID, "serviceTypeId": serviceID,
			"weekday": 1, "startTime": "09:00", "endTime": "10:00", "validFrom": "2030-01-07", "active": true,
		}
	}
	for name, req := range map[string]map[string]any{
		"foreign client":       body(b.ClientID, a.EmployeeID, a.ServiceID),
		"foreign employee":     body(a.ClientID, b.EmployeeID, a.ServiceID),
		"foreign service type": body(a.ClientID, a.EmployeeID, b.ServiceID),
	} {
		t.Run(name, func(t *testing.T) {
			e.expect(t, 404, "POST", "/api/v1/assignments", office, req)
		})
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, a.ID); n != "0" {
		t.Fatalf("tenant A has %s assignments referencing tenant B", n)
	}

	foreign := e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1,$2,$3,$4,2,'09:00','10:00','2030-01-07') RETURNING id::text`, b.ID, b.ClientID, b.EmployeeID, b.ServiceID)
	e.expect(t, 404, "PUT", "/api/v1/assignments/"+foreign, office, body(a.ClientID, a.EmployeeID, a.ServiceID))
	e.expect(t, 404, "DELETE", "/api/v1/assignments/"+foreign, office, nil)
	own := e.expect(t, 201, "POST", "/api/v1/assignments", office, body(a.ClientID, a.EmployeeID, a.ServiceID))["id"].(string)
	e.expect(t, 404, "PUT", "/api/v1/assignments/"+own, office, body(a.ClientID, a.EmployeeID, b.ServiceID))
}

// Story: mandanten-und-zugriff: Verweis auf fremde Datensätze
func TestInvoiceRejectsForeignPayer(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.addVisit(t, a, a.ClientID, "completed", time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC), 60)
	req := generateMarch(a.ClientID)
	req["payerId"] = b.PayerID
	e.expect(t, 404, "GET", "/api/v1/invoices/billable?clientId="+a.ClientID+
		"&periodStart=2026-03-01&periodEnd=2026-03-31&payerId="+b.PayerID, a.Tokens["office"], nil)
	e.expect(t, 404, "POST", "/api/v1/invoices/generate", a.Tokens["office"], req)
	if n := e.scalar(t, `SELECT count(*)::text FROM invoices WHERE payer_id=$1`, b.PayerID); n != "0" {
		t.Fatalf("%s invoices of tenant A name tenant B's payer", n)
	}
}

// Story: mandanten-und-zugriff: Mandant beim Anlegen ignorieren

// TestCreateRejectsForeignTenantID proves a client cannot pick the tenant of a
// new record: the API refuses the body and writes nothing, to either tenant.
func TestCreateRejectsForeignTenantID(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	count := func(tenantID string) string {
		return e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1`, tenantID)
	}
	ownBefore, foreignBefore := count(a.ID), count(b.ID)

	for _, field := range []string{"tenant_id", "tenantId"} {
		body := clientBody()
		body[field] = b.ID
		e.expect(t, 400, "POST", "/api/v1/clients", a.Tokens["office"], body)
	}

	if got := count(b.ID); got != foreignBefore {
		t.Errorf("foreign tenant has %s clients, want %s", got, foreignBefore)
	}
	if got := count(a.ID); got != ownBefore {
		t.Errorf("own tenant has %s clients, want %s: the rejected request created one", got, ownBefore)
	}
}
