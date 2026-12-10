package db

import (
	"context"
	"testing"
)

// The migration of the change feiertag-ungeplanter-einsatz: a visit may carry a
// replan reason, an existing one stays binding.
func TestVisitReplanReasonMigrationKeepsExistingVisitsPlannedAndRejectsUnknownReasons(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "077"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours)
		VALUES ($1, 'Petra', 'Weber', 'part_time', 20) RETURNING id::text`, tenant)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'EB', 'Einzelbetreuung', 'einzelbetreuung', 3000) RETURNING id::text`, tenant)
	visit := p.scalar(`INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end)
		VALUES ($1, $2, $3, $4, '2027-03-22 09:00', '2027-03-22 10:00') RETURNING id::text`, tenant, client, employee, service)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	if got := p.scalar(`SELECT COALESCE(replan_reason, '-') FROM visits WHERE id=$1`, visit); got != "-" {
		t.Errorf("existing visit has replan_reason %q, want NULL (binding)", got)
	}
	if _, err := pool.Exec(ctx, `UPDATE visits SET replan_reason='holiday' WHERE id=$1`, visit); err != nil {
		t.Errorf("replan_reason 'holiday' refused: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE visits SET replan_reason='weather' WHERE id=$1`, visit); err == nil {
		t.Error("unknown replan_reason accepted, want the check to refuse it")
	}
	if got := p.scalar(`SELECT count(*)::text FROM pg_indexes WHERE indexname='visits_replan_idx'`); got != "1" {
		t.Errorf("partial index visits_replan_idx missing")
	}
}
