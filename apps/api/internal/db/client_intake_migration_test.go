package db

import (
	"context"
	"strings"
	"testing"
)

// The migration of the change kunden-erstgespraech: the Erstgespräch columns
// at clients and the choice lists of the tenant with their defaults.
func TestClientIntakeMigrationKeepsClientsAndGivesTenantsTheirLists(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "068"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	changesBefore := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity NOT IN ('tenant', 'service_type', 'service_price_version')`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	t.Run("bestehende Kunden bleiben unverändert und haben nichts erfasst", func(t *testing.T) {
		got := p.scalar(`SELECT concat_ws('|', billing_email, directions, home_care_service, home_care_service_name,
			gp_name, gp_phone, tasks::text, tasks_note, agreements, health_notes::text, health_note,
			referral, referral_note, insurance_kind)
			FROM clients WHERE id=$1`, client)
		want := strings.Join([]string{"", "", "unknown", "", "", "", "[]", "", "", "[]", "", "", "", ""}, "|")
		if got != want {
			t.Errorf("Spalten eines bestehenden Kunden: %q, erwartet %q", got, want)
		}
		if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity_id=$2 AND entity='client'`, tenant, client); got != "1" {
			t.Errorf("Änderungseinträge des Kunden: %s, erwartet nur die Anlage", got)
		}
	})

	t.Run("bestehender Mandant erhält die Vorgaben ohne Änderungseinträge", func(t *testing.T) {
		for kind, want := range map[string]string{
			"task":     "Saugen, Wischen, Bad, Fenster, Küche",
			"health":   "insulinpflichtig / Unterzuckerung möglich, immobil, dement",
			"referral": "Pflegekasse, Pflegeberatung, Hausarzt, Angehörige oder Bekannte, Internet, Zeitung, Sonstiges",
		} {
			got := p.scalar(`SELECT string_agg(label, ', ' ORDER BY position) FROM client_choice_lists WHERE tenant_id=$1 AND kind=$2 AND active`, tenant, kind)
			if got != want {
				t.Errorf("Liste %s: %q, erwartet %q", kind, got, want)
			}
		}
		if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity NOT IN ('tenant', 'service_type', 'service_price_version')`, tenant); got != changesBefore {
			t.Errorf("die Vorgaben schrieben %s statt %s Änderungseinträge", got, changesBefore)
		}
	})

	t.Run("neuer Mandant erhält dieselben Vorgaben", func(t *testing.T) {
		fresh := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Neu', 'neu') RETURNING id::text`)
		if got := p.scalar(`SELECT count(*)::text FROM client_choice_lists WHERE tenant_id=$1`, fresh); got != "15" {
			t.Errorf("Einträge des neuen Mandanten: %s, erwartet 15", got)
		}
		if got := p.scalar(`SELECT count(*)::text FROM client_choice_lists WHERE tenant_id=$1`, tenant); got != "15" {
			t.Errorf("der neue Mandant hat die Listen des alten verändert: %s Einträge", got)
		}
	})

	t.Run("Grenzen und Abhängigkeiten stehen in der Datenbank", func(t *testing.T) {
		for name, stmt := range map[string]string{
			"Dienst ohne ja":          `UPDATE clients SET home_care_service='no', home_care_service_name='Sonnenschein' WHERE id=$1`,
			"unbekannte Dienstangabe": `UPDATE clients SET home_care_service='maybe' WHERE id=$1`,
			"unbekannte Versicherung": `UPDATE clients SET insurance_kind='beihilfe' WHERE id=$1`,
			"Wegbeschreibung 1001":    `UPDATE clients SET directions=repeat('ä', 1001) WHERE id=$1`,
			"31 Aufgaben":             `UPDATE clients SET tasks=(SELECT jsonb_agg('a' || n) FROM generate_series(1,31) n) WHERE id=$1`,
			"Aufgaben kein Array":     `UPDATE clients SET tasks='{"a":1}' WHERE id=$1`,
		} {
			if _, err := pool.Exec(ctx, stmt, client); err == nil {
				t.Errorf("%s wurde gespeichert", name)
			}
		}
		if _, err := pool.Exec(ctx, `UPDATE clients SET home_care_service='yes', home_care_service_name='Sonnenschein',
			directions=repeat('ä', 1000), tasks='["Saugen"]', insurance_kind='private' WHERE id=$1`, client); err != nil {
			t.Errorf("gültige Angaben abgelehnt: %v", err)
		}
	})

	t.Run("Einträge sind je Liste ohne Groß- und Kleinschreibung eindeutig", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `INSERT INTO client_choice_lists (tenant_id, kind, label) VALUES ($1,'task','saugen')`, tenant); err == nil {
			t.Error("zweites „saugen“ wurde gespeichert")
		}
		if _, err := pool.Exec(ctx, `INSERT INTO client_choice_lists (tenant_id, kind, label) VALUES ($1,'health','Saugen')`, tenant); err != nil {
			t.Errorf("gleicher Text in anderer Liste abgelehnt: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO client_choice_lists (tenant_id, kind, label) VALUES ($1,'other','X')`, tenant); err == nil {
			t.Error("unbekannte Liste wurde gespeichert")
		}
	})

	t.Run("Liste ist je Mandant abgeschirmt und für die Anwendung beschreibbar", func(t *testing.T) {
		if got := p.scalar(`SELECT (relrowsecurity AND relforcerowsecurity)::text FROM pg_class WHERE relname='client_choice_lists'`); got != "true" {
			t.Errorf("Zeilenschutz der Liste: %s", got)
		}
		if got := p.scalar(`SELECT count(*)::text FROM pg_policies WHERE tablename='client_choice_lists' AND policyname='tenant_isolation'`); got != "1" {
			t.Errorf("Richtlinien der Liste: %s, erwartet tenant_isolation", got)
		}
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			if got := p.scalar(`SELECT has_table_privilege('matthias_app', 'client_choice_lists', $1)::text`, priv); got != "true" {
				t.Errorf("matthias_app darf %s nicht", priv)
			}
		}
	})
}
