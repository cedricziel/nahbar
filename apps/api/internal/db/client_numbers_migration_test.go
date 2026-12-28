package db

import (
	"context"
	"testing"
)

func TestClientNumberMigrationNumbersExistingClientsInOrder(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "106"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	p.exec(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, created_at, anonymized_at) VALUES
		($1, 'Zweite', 'A', '1950-01-01', '2026-02-01', NULL),
		($1, 'Erste', 'B', '1950-01-01', '2026-01-01', NULL),
		($1, 'Anonym', 'C', '1950-01-01', '2025-01-01', now())`, tenant)
	changes := p.scalar(`SELECT count(*)::text FROM entity_changes`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	const numbers = `SELECT string_agg(first_name || '=' || client_number, ' ' ORDER BY first_name) FROM clients WHERE tenant_id=$1`
	if got := p.scalar(numbers, tenant); got != "Anonym= Erste=10001 Zweite=10002" {
		t.Errorf("numbers = %s", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes`); got != changes {
		t.Errorf("the migration wrote history: %s entries, want %s", got, changes)
	}
	if got := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Dritte', 'D', '1950-01-01') RETURNING client_number`, tenant); got != "10003" {
		t.Errorf("next number = %s, want 10003", got)
	}
}
