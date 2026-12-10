package db

import (
	"context"
	"strings"
	"testing"
)

// The migration of the change anfahrtspauschale-abweichend: an own amount per
// visit for a client and a flat add-on, valid for a period, with the rules the
// database itself keeps and the history of a tracked table.

type addonPriceFixture struct {
	*pgxTest
	tenant, client, service string
}

func newAddonPriceFixture(t *testing.T) addonPriceFixture {
	t.Helper()
	p, tenant := migrated(t)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Hans', 'Meier', '1948-01-01') RETURNING id::text`, tenant)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents, billing_unit)
		VALUES ($1, 'AP', 'Anfahrtspauschale', 'einzelbetreuung', 500, 'per_visit') RETURNING id::text`, tenant)
	return addonPriceFixture{p, tenant, client, service}
}

func (f addonPriceFixture) insert(cents int, from string, to any, note string) error {
	_, err := f.pool.Exec(context.Background(), `
		INSERT INTO client_addon_prices (tenant_id, client_id, service_type_id, amount_cents, valid_from, valid_to, note)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, f.tenant, f.client, f.service, cents, from, to, note)
	return err
}

func TestClientAddonPriceRefusesANegativeAmountAndAnEndBeforeTheStart(t *testing.T) {
	f := newAddonPriceFixture(t)

	for name, c := range map[string]struct {
		cents int
		from  string
		to    any
		ok    bool
	}{
		"zero is an agreement":    {0, "2027-03-01", nil, true},
		"an amount below zero":    {-1, "2027-03-01", nil, false},
		"an end before the start": {250, "2027-03-10", "2027-03-09", false},
		"an end on the start day": {250, "2027-04-10", "2027-04-10", true},
	} {
		if err := f.insert(c.cents, c.from, c.to, ""); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want accepted = %v", name, err, c.ok)
		}
	}
}

func TestClientAddonPriceBelongsToAClientAndAServiceOfTheSameTenant(t *testing.T) {
	f := newAddonPriceFixture(t)
	other := f.scalar(`INSERT INTO tenants (name, slug) VALUES ('U', 'u') RETURNING id::text`)
	foreign := f.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents, billing_unit)
		VALUES ($1, 'AP', 'Anfahrtspauschale', 'einzelbetreuung', 500, 'per_visit') RETURNING id::text`, other)
	ctx := context.Background()

	if _, err := f.pool.Exec(ctx, `INSERT INTO client_addon_prices (tenant_id, client_id, service_type_id, amount_cents, valid_from)
		VALUES ($1,$2,$3,250,'2027-03-01')`, other, f.client, foreign); err == nil {
		t.Error("an agreement of tenant U points at a client of tenant T")
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO client_addon_prices (tenant_id, client_id, service_type_id, amount_cents, valid_from)
		VALUES ($1,$2,$3,250,'2027-03-01')`, f.tenant, f.client, foreign); err == nil {
		t.Error("an agreement of tenant T names a service of tenant U")
	}
	if err := f.insert(250, "2027-03-01", nil, ""); err != nil {
		t.Fatal(err)
	}
	f.exec(`DELETE FROM clients WHERE id=$1`, f.client)
	if got := f.scalar(`SELECT count(*)::text FROM client_addon_prices`); got != "0" {
		t.Errorf("deleting the client left %s agreements", got)
	}
}

func TestClientAddonPriceAtPicksTheAgreementOfTheDay(t *testing.T) {
	f := newAddonPriceFixture(t)
	if err := f.insert(250, "2027-03-15", "2027-03-31", "gleicher Haushalt"); err != nil {
		t.Fatal(err)
	}
	if err := f.insert(0, "2027-05-01", nil, ""); err != nil {
		t.Fatal(err)
	}
	other := f.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, f.tenant)

	for name, c := range map[string]struct {
		client, day, want string
	}{
		"before the agreement":     {f.client, "2027-03-14", "-"},
		"on its first day":         {f.client, "2027-03-15", "250"},
		"on its last day":          {f.client, "2027-03-31", "250"},
		"after it ended":           {f.client, "2027-04-01", "-"},
		"an open agreement":        {f.client, "2027-12-31", "0"},
		"another client, same day": {other, "2027-03-20", "-"},
	} {
		got := f.scalar(`SELECT COALESCE(client_addon_price_at($1, $2, $3::date)::text, '-')`, c.client, f.service, c.day)
		if got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

func TestClientAddonPriceIsTrackedAsItsOwnEntity(t *testing.T) {
	f := newAddonPriceFixture(t)
	if err := f.insert(250, "2027-03-01", nil, "gleicher Haushalt wie Frau Meier"); err != nil {
		t.Fatal(err)
	}
	f.exec(`UPDATE client_addon_prices SET amount_cents=300, updated_at=now() + interval '1 minute' WHERE client_id=$1`, f.client)

	got := f.scalar(`SELECT string_agg(op || ':' || COALESCE(after ->> 'amount_cents', '-'), ' | ' ORDER BY version)
		FROM entity_changes WHERE tenant_id=$1 AND entity='client_addon_price'`, f.tenant)
	if want := "create:250 | update:300"; !strings.Contains(got, want) {
		t.Errorf("history = %q, want %q", got, want)
	}
}
