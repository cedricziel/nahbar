package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Story: mandanten-und-zugriff: Fremdverweis an der API vorbei

// TestForeignKeysStayWithinTenant writes rows that point at another tenant's
// records straight into the database, past every handler check. Each write
// must fail with a foreign key violation.
func TestForeignKeysStayWithinTenant(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	day := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	aVisit := e.addVisit(t, a, a.ClientID, "completed", day, 60)
	bVisit := e.addVisit(t, b, b.ClientID, "completed", day, 60)
	aInvoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end)
		VALUES ($1,$2,'2026-03-01','2026-03-31') RETURNING id::text`, a.ID, a.ClientID)
	aStatement := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end)
		VALUES ($1,$2,'2026-03-01','2026-03-31') RETURNING id::text`, a.ID, a.EmployeeID)
	aAssignment := e.addAssignment(t, a, a.EmployeeID, "09:00", "10:00")
	aUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, a.ID)

	bInvoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end)
		VALUES ($1,$2,'2026-03-01','2026-03-31') RETURNING id::text`, b.ID, b.ClientID)
	// A tenant B visit; the cases swap in one of tenant A's references.
	const visitSQL = `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, assignment_id, original_employee_id,
			planned_start, planned_end)
		VALUES ($1,$2,$3,$4,$5,$6,'2026-03-03 09:00Z','2026-03-03 10:00Z')`
	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{"visit service type", visitSQL, []any{b.ID, b.ClientID, b.EmployeeID, a.ServiceID, nil, nil}},
		{"visit client", visitSQL, []any{b.ID, a.ClientID, b.EmployeeID, b.ServiceID, nil, nil}},
		{"visit employee", visitSQL, []any{b.ID, b.ClientID, a.EmployeeID, b.ServiceID, nil, nil}},
		{"visit assignment", visitSQL, []any{b.ID, b.ClientID, b.EmployeeID, b.ServiceID, aAssignment, nil}},
		{"visit original employee", visitSQL, []any{b.ID, b.ClientID, b.EmployeeID, b.ServiceID, nil, a.EmployeeID}},
		{"visit invoice", `UPDATE visits SET invoice_id=$2 WHERE id=$1`, []any{bVisit, aInvoice}},
		{"assignment service type", `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
			VALUES ($1,$2,$3,$4,1,'09:00','10:00','2026-01-01')`, []any{b.ID, b.ClientID, b.EmployeeID, a.ServiceID}},
		{"client payer", `UPDATE clients SET payer_id=$2 WHERE id=$1`, []any{b.ClientID, a.PayerID}},
		{"invoice client", `INSERT INTO invoices (tenant_id, client_id, period_start, period_end)
			VALUES ($1,$2,'2026-03-01','2026-03-31')`, []any{b.ID, a.ClientID}},
		{"invoice payer", `INSERT INTO invoices (tenant_id, client_id, payer_id, period_start, period_end)
			VALUES ($1,$2,$3,'2026-03-01','2026-03-31')`, []any{b.ID, b.ClientID, a.PayerID}},
		{"invoice line invoice", `INSERT INTO invoice_lines (tenant_id, invoice_id, description) VALUES ($1,$2,'x')`, []any{b.ID, aInvoice}},
		{"invoice line service type", `INSERT INTO invoice_lines (tenant_id, invoice_id, service_type_id, description)
			VALUES ($1,$2,$3,'x')`, []any{b.ID, bInvoice, a.ServiceID}},
		{"absence employee", `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date)
			VALUES ($1,$2,'vacation','2026-03-02','2026-03-03')`, []any{b.ID, a.EmployeeID}},
		{"absence decided by", `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, decided_by)
			VALUES ($1,$2,'vacation','2026-03-02','2026-03-03',$3)`, []any{b.ID, b.EmployeeID, aUser}},
		{"trip visit", `INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date) VALUES ($1,$2,$3,'2026-03-02')`,
			[]any{b.ID, b.EmployeeID, aVisit}},
		{"trip statement", `INSERT INTO trips (tenant_id, employee_id, statement_id, trip_date) VALUES ($1,$2,$3,'2026-03-02')`,
			[]any{b.ID, b.EmployeeID, aStatement}},
		{"travel statement employee", `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end)
			VALUES ($1,$2,'2026-03-01','2026-03-31')`, []any{b.ID, a.EmployeeID}},
		{"attachment visit", `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
			VALUES ($1,$2,'photo','image/jpeg','a.jpg',1,'\x00')`, []any{b.ID, aVisit}},
		{"dunning entry invoice", `INSERT INTO dunning_entries (tenant_id, invoice_id, level) VALUES ($1,$2,1)`, []any{b.ID, aInvoice}},
		{"price version service type", `INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
			VALUES ($1,$2,100,'2030-01-01')`, []any{b.ID, a.ServiceID}},
		{"user employee", `UPDATE users SET employee_id=$2 WHERE tenant_id=$1 AND role='office'`, []any{b.ID, a.EmployeeID}},
		{"user client", `UPDATE users SET client_id=$2 WHERE tenant_id=$1 AND role='office'`, []any{b.ID, a.ClientID}},
		{"api key user", `INSERT INTO api_keys (tenant_id, user_id, name, key_hash) VALUES ($1,$2,'k',gen_random_uuid()::text)`,
			[]any{b.ID, aUser}},
		{"audit log user", `INSERT INTO audit_log (tenant_id, user_id, action, entity) VALUES ($1,$2,'x','x')`, []any{b.ID, aUser}},
	}
	ctx := context.Background()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tx, err := e.owner.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if _, err := tx.Exec(ctx, c.sql, c.args...); !isForeignKeyViolation(err) {
				t.Fatalf("cross-tenant reference accepted, want foreign key violation; got %v", err)
			}
		})
	}

	// The application role gets the same answer inside its own tenant context.
	e.inTenant(t, b.ID, func(tx pgx.Tx) {
		if _, err := tx.Exec(ctx, visitSQL, b.ID, b.ClientID, b.EmployeeID, a.ServiceID, nil, nil); !isForeignKeyViolation(err) {
			t.Fatalf("app role stored a visit with a foreign service type: %v", err)
		}
	})
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// TestTenantTablesReferenceWithinTenant guards future migrations: every foreign
// key between two tables that carry tenant_id must include tenant_id.
func TestTenantTablesReferenceWithinTenant(t *testing.T) {
	e := newEnv(t)
	rows, err := e.owner.Query(context.Background(), `
		SELECT c.conrelid::regclass::text || ' ' || c.conname
		FROM pg_constraint c
		JOIN pg_attribute ct ON ct.attrelid = c.conrelid AND ct.attname = 'tenant_id'
		JOIN pg_attribute pt ON pt.attrelid = c.confrelid AND pt.attname = 'tenant_id'
		WHERE c.contype = 'f' AND c.confrelid <> 'tenants'::regclass
		  AND NOT (ct.attnum = ANY (c.conkey) AND pt.attnum = ANY (c.confkey))`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(names) > 0 {
		t.Fatalf("foreign keys between tenant tables without tenant_id: %v", names)
	}
}
