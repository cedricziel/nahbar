package db

import (
	"context"
	"testing"
)

// Story: abtretung-bei-unterschrift: Frühere Nachweise behalten ihre Zeile
func TestSignedProofsKeepTheirAssignmentLine(t *testing.T) {
	ctx := context.Background()
	pool := freshDatabase(t)
	if err := migrateBefore(ctx, pool, "095"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := func(preset bool) string {
		return p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, assignment_default_verhinderung)
			VALUES ($1, 'Hans', 'Meier', '1948-01-01', $2) RETURNING id::text`, tenant, preset)
	}
	preset, plain := client(true), client(false)
	proof := func(month string, signed, locked bool, entlastung, verhinderung any) string {
		return p.scalar(`INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, locked_at, assignment_entlastung, assignment_verhinderung)
			VALUES ($1, $2, $3, CASE WHEN $4 THEN now() END, CASE WHEN $5 THEN now() END, $6, $7) RETURNING id::text`,
			tenant, plain, month, signed, locked, entlastung, verhinderung)
	}
	both := proof("2026-01-01", true, true, true, true)
	one := proof("2026-02-01", true, false, false, true)
	declined := proof("2026-03-01", true, false, false, false)
	paper := proof("2026-04-01", false, true, nil, nil)
	open := proof("2026-05-01", false, false, nil, nil)
	history := p.scalar(`SELECT count(*)::text FROM entity_changes`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct{ id, want string }{
		"both chosen":           {both, "{Abtretung: Entlastungsbetrag (§ 45b SGB XI), Verhinderungspflege (§ 39 SGB XI)}"},
		"one chosen":            {one, "{Abtretung: Verhinderungspflege (§ 39 SGB XI)}"},
		"none chosen":           {declined, "{}"},
		"released, never asked": {paper, "{}"},
		"open month":            {open, "none"},
	} {
		if got := p.scalar(`SELECT COALESCE('{' || array_to_string(assignment_lines, '|') || '}', 'none') FROM care_proofs WHERE id=$1`, c.id); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	for id, want := range map[string]string{preset: "true", plain: "false"} {
		if got := p.scalar(`SELECT verhinderung_in_use::text FROM clients WHERE id=$1`, id); got != want {
			t.Errorf("verhinderung_in_use = %s, want %s", got, want)
		}
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes`); got != history {
		t.Errorf("the conversion wrote history: %s entries, had %s", got, history)
	}
}
