package seed

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// e2eScope selects, as c and e, the clients and employees the e2e suite created
// in the demo tenants ($1 holds their slugs). Its records are named "E2E …".
const e2eScope = `
	WITH demo AS (SELECT id FROM tenants WHERE slug = ANY($1)),
	c AS (SELECT id FROM clients WHERE tenant_id IN (SELECT id FROM demo) AND first_name || ' ' || last_name LIKE 'E2E %'),
	e AS (SELECT id FROM employees WHERE tenant_id IN (SELECT id FROM demo) AND first_name || ' ' || last_name LIKE 'E2E %')`

// e2eCleanup deletes in foreign-key order: trips of demo employees point at
// E2E visits, logins outlive their employee, credit notes reference the
// invoice they cancel, and invoices block deleting their client. Visits,
// assignments, absences and travel statements go with their client or employee.
var e2eCleanup = []string{
	`DELETE FROM trips WHERE employee_id IN (SELECT id FROM e)
		OR visit_id IN (SELECT id FROM visits WHERE client_id IN (SELECT id FROM c))`,
	`DELETE FROM users WHERE employee_id IN (SELECT id FROM e) OR client_id IN (SELECT id FROM c)`,
	`DELETE FROM invoices WHERE client_id IN (SELECT id FROM c) AND cancels_invoice_id IS NOT NULL`,
	`DELETE FROM invoices WHERE client_id IN (SELECT id FROM c)`,
	`DELETE FROM clients WHERE id IN (SELECT id FROM c)`,
	`DELETE FROM employees WHERE id IN (SELECT id FROM e)`,
	`DELETE FROM oauth_clients o WHERE client_name LIKE 'E2E %' AND NOT EXISTS (
		SELECT 1 FROM oauth_grants g WHERE g.client_id = o.id AND g.tenant_id NOT IN (SELECT id FROM demo))`,
}

// CleanupE2E removes what the e2e suite left in the demo tenants in one
// transaction and returns the number of rows it deleted directly. Running it
// again deletes nothing.
func CleanupE2E(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	deleted, err := cleanupE2E(ctx, tx)
	if err != nil {
		return 0, err
	}
	return deleted, tx.Commit(ctx)
}

func cleanupE2E(ctx context.Context, q querier) (int64, error) {
	slugs := make([]string, len(specs))
	for i, spec := range specs {
		slugs[i] = spec.Slug
	}
	// Frozen invoice documents refuse deletion before their retention period
	// ends. Test invoices in the demo tenants are no bookkeeping, so only this
	// owner-run cleanup lifts the guard, for its own transaction.
	if _, err := q.Exec(ctx, `ALTER TABLE invoice_documents DISABLE TRIGGER protect`); err != nil {
		return 0, err
	}
	var deleted int64
	for _, sql := range e2eCleanup {
		tag, err := q.Exec(ctx, e2eScope+sql, slugs)
		if err != nil {
			return deleted, err
		}
		deleted += tag.RowsAffected()
	}
	_, err := q.Exec(ctx, `ALTER TABLE invoice_documents ENABLE TRIGGER protect`)
	return deleted, err
}
