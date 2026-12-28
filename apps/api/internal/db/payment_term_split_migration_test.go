package db

import (
	"context"
	"testing"
)

func TestPaymentTermSplitsIntoPrivateAndPayer(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "096"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	untouched := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('A', 'a') RETURNING id::text`)
	changed := p.scalar(`INSERT INTO tenants (name, slug, payment_term_days) VALUES ('B', 'b', 30) RETURNING id::text`)
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for tenant, want := range map[string]string{untouched: "10/28", changed: "30/30"} {
		if got := p.scalar(`SELECT payment_term_days || '/' || payment_term_payer_days FROM tenants WHERE id=$1`, tenant); got != want {
			t.Errorf("payment terms = %s, want %s", got, want)
		}
	}
}
