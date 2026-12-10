package db

import (
	"context"
	"fmt"
	"testing"
)

// Story: anfahrtspauschale: Bestehende eigene Pauschale bleibt
func TestDefaultTravelFlatMigrationGivesEveryTenantOneAndKeepsOwnOnes(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "078"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := func(slug string) string {
		return p.scalar(`INSERT INTO tenants (name, slug) VALUES ($1, $1) RETURNING id::text`, slug)
	}
	service := func(tenantID, code, name, unit string, cents int) {
		p.exec(`INSERT INTO service_types (tenant_id, code, name, category, price_cents, unit, billing_unit)
			VALUES ($1,$2,$3,'begleitung',$4,'x',$5)`, tenantID, code, name, cents, unit)
	}
	plain, ownName, ownCode, timedName := tenant("plain"), tenant("own-name"), tenant("own-code"), tenant("timed-name")
	service(plain, "EB", "Einzelbetreuung", "minutes", 3500)
	service(ownName, "ANF", "Anfahrtspauschale", "per_visit", 600)
	service(ownCode, "AF", "Fahrt", "per_visit", 700)
	service(timedName, "X1", "Anfahrtspauschale", "minutes", 3000)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	count := func(tenantID, where string) string {
		return p.scalar(`SELECT count(*)::text FROM service_types WHERE tenant_id=$1 AND `+where, tenantID)
	}
	flatOf := func(tenantID string) string {
		return p.scalar(`SELECT price_cents::text FROM service_types
			WHERE tenant_id=$1 AND name='Anfahrtspauschale' AND billing_unit='per_visit'`, tenantID)
	}

	f := DefaultTravelFlat
	want := fmt.Sprintf("%s|%s|%s|per_visit|%d|%s|true", f.Code, f.Name, f.Category, f.PriceCents, f.Unit)
	for name, tenantID := range map[string]string{"a tenant without one": plain, "a tenant with a timed service of that name": timedName} {
		if got := p.scalar(`SELECT concat_ws('|', code, name, category, billing_unit, price_cents, unit, active::text, addon_service_type_id)
			FROM service_types WHERE tenant_id=$1 AND code='AF'`, tenantID); got != want {
			t.Errorf("%s gets %q", name, got)
		}
		if got := p.scalar(`SELECT price_cents::text || '|' || (valid_from = current_date)::text FROM service_price_versions
			WHERE service_type_id=(SELECT id FROM service_types WHERE tenant_id=$1 AND code='AF')`, tenantID); got != fmt.Sprintf("%d|true", f.PriceCents) {
			t.Errorf("%s: price version %q, want %d valid from today", name, got, f.PriceCents)
		}
	}
	if got := count(plain, `addon_service_type_id IS NOT NULL`); got != "0" {
		t.Errorf("the default is attached to %s services, want none", got)
	}
	if got, price := count(ownName, `name='Anfahrtspauschale' AND billing_unit='per_visit'`), flatOf(ownName); got != "1" || price != "600" {
		t.Errorf("a tenant with an own Anfahrtspauschale has %s of them at %s cents, want one at 600", got, price)
	}
	if got := count(ownName, `code='AF'`); got != "0" {
		t.Errorf("a tenant with an own Anfahrtspauschale got an AF as well")
	}
	if got := count(ownCode, `true`); got != "1" || p.scalar(`SELECT price_cents::text FROM service_types WHERE tenant_id=$1`, ownCode) != "700" {
		t.Errorf("a tenant with its own AF has %s services, want its one at 700", got)
	}

	// The migration may run again without adding anything.
	before := p.scalar(`SELECT count(*)::text FROM service_types`)
	script, err := migrationsFS.ReadFile("migrations/078_default_travel_flat.sql")
	if err != nil {
		t.Fatal(err)
	}
	p.exec(string(script))
	if after := p.scalar(`SELECT count(*)::text FROM service_types`); after != before {
		t.Errorf("running the migration twice changed the catalogue: %s then %s services", before, after)
	}
}
