package db

import (
	"context"
	"testing"
)

func TestPaymentTermMigrationKeepsBookingsAndTurnsTheOldDefaultIntoTenDays(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "074"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	invoice := p.scalar(`INSERT INTO invoices (tenant_id, client_id, number, status, period_start, period_end, subtotal_cents, total_cents)
		VALUES ($1, $2, 'RE-1', 'issued', '2026-03-01', '2026-03-31', 26200, 26200) RETURNING id::text`, tenant, client)
	payment := p.scalar(`INSERT INTO invoice_payments (tenant_id, invoice_id, kind, paid_on, amount_cents)
		VALUES ($1, $2, 'payment', '2026-04-02', 20000) RETURNING id::text`, tenant, invoice)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got := p.scalar(`SELECT kind || '/' || amount_cents FROM invoice_payments WHERE id=$1`, payment); got != "payment/20000" {
		t.Errorf("booking after the migration: %s, want payment/20000", got)
	}
	if got := p.scalar(`SELECT payment_term_days::text FROM tenants WHERE id=$1`, tenant); got != "10" {
		t.Errorf("payment term of an existing tenant: %s, want 10", got)
	}
	if got := p.scalar(`SELECT dunning_block_reason || '|' || COALESCE(dunning_block_until::text, '-') FROM invoices WHERE id=$1`, invoice); got != "|-" {
		t.Errorf("dunning block of an existing invoice: %q, want none", got)
	}

	p.exec(`INSERT INTO invoice_payments (tenant_id, invoice_id, kind, paid_on, amount_cents)
		VALUES ($1, $2, 'carryover', '2026-04-02', 6200)`, tenant, invoice)
	if _, err := pool.Exec(ctx, `UPDATE tenants SET payment_term_days=120 WHERE id=$1`, tenant); err == nil {
		t.Error("a payment term of 120 days was accepted")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO invoice_payments (tenant_id, invoice_id, kind, paid_on, amount_cents)
		VALUES ($1, $2, 'gift', '2026-04-02', 1)`, tenant, invoice); err == nil {
		t.Error("an unknown booking kind was accepted")
	}
}
