package db

import (
	"context"
	"testing"
)

func TestCareLevelMigrationTakesOverTheStoredLevels(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "107"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	p.exec(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, care_level_since, anonymized_at) VALUES
		($1, 'Bekannt', 'A', '1950-01-01', 3, '2024-05-01', NULL),
		($1, 'Offen', 'B', '1950-01-01', 2, NULL, NULL),
		($1, 'Anonym', 'C', '1950-01-01', 0, NULL, now())`, tenant)
	changes := p.scalar(`SELECT count(*)::text FROM entity_changes`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	const history = `SELECT string_agg(c.first_name || '=' || l.care_level || '/' || COALESCE(l.valid_from::text, '-'), ' ' ORDER BY c.first_name)
		FROM client_care_levels l JOIN clients c ON c.id=l.client_id WHERE l.tenant_id=$1`
	if got := p.scalar(history, tenant); got != "Bekannt=3/2024-05-01 Offen=2/-" {
		t.Errorf("history = %s", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes`); got != changes {
		t.Errorf("the migration wrote history: %s entries, want %s", got, changes)
	}
	p.exec(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level) VALUES ($1, 'Neu', 'D', '1950-01-01', 4)`, tenant)
	if got := p.scalar(history, tenant); got != "Bekannt=3/2024-05-01 Neu=4/- Offen=2/-" {
		t.Errorf("history with a new client = %s", got)
	}
}
