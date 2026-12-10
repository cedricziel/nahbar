package db

import (
	"context"
	"testing"
)

func TestVisitBesonderheitMigrationTracksAuthorAndTime(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "089"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'T', 'Betreuung', 'einzelbetreuung', 2000) RETURNING id::text`, tenant)
	visit := p.scalar(`INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, notes, team_hint)
		VALUES ($1, $2, $3, $4, now(), now() + interval '1 hour', 'Blutdruck', 'Einkauf') RETURNING id::text`, tenant, client, employee, service)
	user := p.scalar(`INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'p@example.test', 'Petra Weber', 'field') RETURNING id::text`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	if got := p.scalar(`SELECT (notes_by IS NULL AND notes_at IS NULL AND team_hint_by IS NULL AND team_hint_at IS NULL)::text
		FROM visits WHERE id=$1`, visit); got != "true" {
		t.Errorf("rows from before the migration carry an author or time")
	}
	p.exec(`UPDATE visits SET notes='Arztfahrt', notes_by=$2, notes_at=now(), team_hint_by=$2, team_hint_at=now() WHERE id=$1`, visit, user)
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='visit' AND entity_id=$2
		AND before ->> 'notes_by' IS NULL AND after ->> 'notes_by' = $3 AND after ? 'notes_at' AND after ->> 'team_hint_by' = $3`,
		tenant, visit, user); got != "1" {
		t.Errorf("%s history entries with the author of the Besonderheit, want 1", got)
	}

	p.exec(`DELETE FROM users WHERE id=$1`, user)
	if got := p.scalar(`SELECT (notes_by IS NULL AND notes = 'Arztfahrt')::text FROM visits WHERE id=$1`, visit); got != "true" {
		t.Errorf("deleting the author must leave the text without author")
	}
}
