package db

import (
	"context"
	"testing"
)

func TestVisitHintsMigrationTracksExistingRows(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "057"); err != nil {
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
	visit := p.scalar(`INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end)
		VALUES ($1, $2, $3, $4, now(), now() + interval '1 hour') RETURNING id::text`, tenant, client, employee, service)
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	p.exec(`UPDATE clients SET care_hints='Hund im Haus' WHERE id=$1`, client)
	p.exec(`UPDATE visits SET team_hint='Einkaufsfahrt' WHERE id=$1`, visit)
	for _, target := range []struct{ entity, id, key, value string }{
		{"client", client, "care_hints", "Hund im Haus"},
		{"visit", visit, "team_hint", "Einkaufsfahrt"},
	} {
		got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity=$2 AND entity_id=$3
			AND before ->> $4::text = '' AND after ->> $4::text = $5`, tenant, target.entity, target.id, target.key, target.value)
		if got != "1" {
			t.Errorf("%s: %s Änderungseinträge, erwartet 1", target.key, got)
		}
	}
}
