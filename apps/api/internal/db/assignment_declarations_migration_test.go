package db

import (
	"context"
	"testing"
)

// The migration of the change abtretung-bei-unterschrift gives each client
// billed by Abtretung one paper declaration for § 45b with the dates she had.
// Story: abtretung-bei-unterschrift: Bestehende Abtretungen bleiben erhalten
func TestExistingAssignmentsBecomePaperDeclarations(t *testing.T) {
	ctx := context.Background()
	pool := freshDatabase(t)
	if err := migrateBefore(ctx, pool, "094"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := func(mode string, signed bool, from, until any) string {
		return p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, billing_mode,
				assignment_signed, assignment_valid_from, assignment_valid_until, assignment_default_verhinderung)
			VALUES ($1, 'Hans', 'Meier', '1948-01-01', $2, $3, $4::text::date, $5::text::date, true) RETURNING id::text`,
			tenant, mode, signed, from, until)
	}
	scan := func(client, name, at string) string {
		return p.scalar(`INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data, created_at)
			VALUES ($1, $2, 'abtretung', 'application/pdf', $3, 1, 'x', $4) RETURNING id::text`, tenant, client, name, at)
	}
	dated := client("assignment", true, "2026-01-01", "2026-06-30")
	undated := client("assignment", true, nil, nil)
	private := client("private", true, nil, nil)
	unsigned := client("assignment", false, nil, nil)
	scan(dated, "alt.pdf", "2026-01-02")
	newest := scan(dated, "neu.pdf", "2026-02-02")

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct{ client, want string }{
		"dates and the newest document":         {dated, "entlastung/paper/2026-01-01/2026-06-30/" + newest},
		"a missing start is not made up":        {undated, "entlastung/paper/-/-/-"},
		"the flag proves nothing for a private": {private, ""},
		"no signature":                          {unsigned, ""},
	} {
		if got := p.scalar(`SELECT COALESCE(string_agg(concat_ws('/', budget, source, COALESCE(valid_from::text, '-'),
				COALESCE(valid_until::text, '-'), COALESCE(document_id::text, '-')), ' '), '')
			FROM assignment_declarations WHERE client_id=$1`, c.client); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity='assignment_declaration'`); got != "0" {
		t.Errorf("the conversion wrote %s history entries, nobody made a change", got)
	}
	p.exec(`DELETE FROM client_documents WHERE id=$1`, newest)
	if got := p.scalar(`SELECT COALESCE(document_id::text, 'none') FROM assignment_declarations WHERE client_id=$1`, dated); got != "none" {
		t.Errorf("deleting the document left the declaration pointing at %s", got)
	}
}
