package db

import (
	"context"
	"testing"
)

// Story: anfahrtspauschale: Anfahrtspauschale anlegen
func TestServiceAddonMigrationKeepsServicesByTime(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "070"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'EB', 'Einzelbetreuung', 'einzelbetreuung', 3000) RETURNING id::text`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got := p.scalar(`SELECT billing_unit || '/' || COALESCE(addon_service_type_id::text, '-') FROM service_types WHERE id=$1`, service); got != "minutes/-" {
		t.Errorf("existing service = %s, want billing by time without add-on", got)
	}
	flat := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents, billing_unit)
		VALUES ($1, 'AP', 'Anfahrtspauschale', 'einzelbetreuung', 500, 'per_visit') RETURNING id::text`, tenant)

	for name, c := range map[string]struct {
		set string
		ok  bool
	}{
		"a flat add-on on a service by time": {`addon_service_type_id='` + flat + `'`, true},
		"the service as its own add-on":      {`addon_service_type_id=id`, false},
		"an unknown billing unit":            {`billing_unit='weekly'`, false},
		"an add-on on a flat service":        {`billing_unit='per_visit'`, false},
	} {
		if _, err := pool.Exec(ctx, `UPDATE service_types SET addon_service_type_id=NULL, billing_unit='minutes' WHERE id=$1`, service); err != nil {
			t.Fatal(err)
		}
		if name == "an add-on on a flat service" {
			if _, err := pool.Exec(ctx, `UPDATE service_types SET addon_service_type_id=$2 WHERE id=$1`, service, flat); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := pool.Exec(ctx, `UPDATE service_types SET `+c.set+` WHERE id=$1`, service); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want accepted = %v", name, err, c.ok)
		}
	}
}
