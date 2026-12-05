package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/auth"
	"matthias/api/internal/retention"
)

const jobDocumentBackfill = "Festschreibung"

// BackfillInvoiceDocuments freezes the documents of invoices issued before
// documents were frozen at issue time, rendered from the current data and
// marked as backfilled. Credit notes, split-off private invoices and
// cancelled invoices get no Leistungsnachweis: they bill no visits, or their
// visits were released. Each invoice is frozen in its own transaction, so a
// failure skips only that invoice and the next run picks it up again. It
// returns the number of documents stored.
func BackfillInvoiceDocuments(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	tenants, err := retention.TenantIDs(ctx, pool)
	if err != nil {
		return 0, err
	}
	total := 0
	var errs []error
	for _, tenantID := range tenants {
		n, err := backfillTenant(ctx, pool, tenantID)
		total += n
		if err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", tenantID, err))
		}
	}
	return total, errors.Join(errs...)
}

type unfrozenInvoice struct {
	id        string
	withProof bool
}

func backfillTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string) (int, error) {
	var todo []unfrozenInvoice
	err := retention.InTenant(ctx, pool, tenantID, jobDocumentBackfill, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT i.id::text, i.status IN ('issued','paid') AND i.cancels_invoice_id IS NULL AND i.split_from_invoice_id IS NULL
			FROM invoices i
			WHERE i.tenant_id=$1 AND i.status <> 'draft' AND i.issued_at IS NOT NULL
			  AND NOT EXISTS (SELECT 1 FROM invoice_documents d WHERE d.tenant_id=i.tenant_id AND d.invoice_id=i.id)
			ORDER BY i.issued_at`, tenantID)
		if err != nil {
			return err
		}
		todo, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (u unfrozenInvoice, err error) {
			return u, row.Scan(&u.id, &u.withProof)
		})
		return err
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, u := range todo {
		kinds := []string{docInvoice}
		if u.withProof {
			kinds = append(kinds, docProof)
		}
		err := retention.InTenant(ctx, pool, tenantID, jobDocumentBackfill, func(tx pgx.Tx) error {
			env := actionEnv{Ctx: ctx, Q: tx, Claims: &Caller{Claims: auth.Claims{TenantID: tenantID}}}
			sums, err := env.freezeDocuments(u.id, true, kinds...)
			n += len(sums)
			return err
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("invoice %s: %w", u.id, err))
		}
	}
	return n, errors.Join(errs...)
}
