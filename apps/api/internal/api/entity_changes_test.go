package api

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// change is one entity_changes row as the tests read it.
type change struct {
	Op      string
	Version int
	Before  map[string]any
	After   map[string]any
	Changed []string
}

func (e *itEnv) changes(t *testing.T, tenantID, entity, entityID string) []change {
	t.Helper()
	rows, err := e.owner.Query(context.Background(), `
		SELECT op, version, before, after, changed_fields
		FROM entity_changes WHERE tenant_id=$1 AND entity=$2 AND entity_id=$3 ORDER BY version`,
		tenantID, entity, entityID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []change
	for rows.Next() {
		var c change
		if err := rows.Scan(&c.Op, &c.Version, &c.Before, &c.After, &c.Changed); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEntityChangesRecordCreateUpdateDelete(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := fx.ClientID

	e.exec(t, `UPDATE clients SET phone='0211 123' WHERE id=$1`, id)
	e.exec(t, `UPDATE clients SET phone='0211 456', city='Neuss' WHERE id=$1`, id)
	e.exec(t, `DELETE FROM clients WHERE id=$1`, id)

	got := e.changes(t, fx.ID, "client", id)
	if len(got) != 4 {
		t.Fatalf("got %d changes, want create, update, update, delete: %+v", len(got), got)
	}
	for i, want := range []string{"create", "update", "update", "delete"} {
		if got[i].Op != want || got[i].Version != i+1 {
			t.Fatalf("change %d is %s v%d, want %s v%d", i, got[i].Op, got[i].Version, want, i+1)
		}
	}
	if got[0].Before != nil || got[0].After["first_name"] != "Karl" {
		t.Fatalf("create should carry only the new state: %+v", got[0])
	}
	if !slices.Equal(got[1].Changed, []string{"phone"}) || got[1].Before["phone"] != "" || got[1].After["phone"] != "0211 123" {
		t.Fatalf("first update: %+v", got[1])
	}
	if !slices.Equal(got[2].Changed, []string{"city", "phone"}) {
		t.Fatalf("second update changed %v, want city and phone", got[2].Changed)
	}
	if got[3].After != nil || got[3].Before["phone"] != "0211 456" {
		t.Fatalf("delete should carry only the last state: %+v", got[3])
	}
}

func TestEntityChangesVanishWithRolledBackTransaction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE clients SET phone='0211 999' WHERE id=$1`, fx.ClientID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.changes(t, fx.ID, "client", fx.ClientID); len(got) != 1 {
		t.Fatalf("a rolled-back update left %d changes, want only the creation", len(got))
	}
}

func TestEntityChangesSkipUnchangedAndExcludedOnlyUpdates(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now(), 60)
	before := len(e.changes(t, fx.ID, "visit", visit))

	e.exec(t, `UPDATE clients SET phone=phone WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE visits SET start_lat=51.1, start_lng=6.7, start_accuracy=12 WHERE id=$1`, visit)

	if got := len(e.changes(t, fx.ID, "client", fx.ClientID)); got != 1 {
		t.Fatalf("saving identical values left %d changes, want only the creation", got)
	}
	if got := len(e.changes(t, fx.ID, "visit", visit)); got != before {
		t.Fatalf("a geotag-only update left %d changes, want %d", got, before)
	}
}

func TestEntityChangesGroupByTransaction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, q := range []struct{ sql, id string }{
		{`UPDATE clients SET phone='1' WHERE id=$1`, fx.ClientID},
		{`UPDATE employees SET phone='2' WHERE id=$1`, fx.EmployeeID},
	} {
		if _, err := tx.Exec(ctx, q.sql, q.id); err != nil {
			t.Fatal(err)
		}
	}
	var distinct, rows int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT tx_id), count(*) FROM entity_changes
		WHERE tenant_id=$1 AND version=2`, fx.ID).Scan(&distinct, &rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 || distinct != 1 {
		t.Fatalf("two updates in one transaction: %d rows with %d distinct tx_id, want 2 and 1", rows, distinct)
	}
}

func TestEntityChangesSequenceIsSharedWithAuditLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `INSERT INTO audit_log (tenant_id, action, entity) VALUES ($1,'probe','client')`, fx.ID)
	e.exec(t, `UPDATE clients SET phone='3' WHERE id=$1`, fx.ClientID)
	got := e.scalar(t, `SELECT ((SELECT seq FROM audit_log WHERE tenant_id=$1 AND action='probe')
		< (SELECT max(seq) FROM entity_changes WHERE tenant_id=$1))::text`, fx.ID)
	if got != "true" {
		t.Fatalf("audit_log.seq and entity_changes.seq do not share one increasing sequence")
	}
}

func TestEntityChangesKeepSecretsAndFileContentsOut(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	user := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	e.exec(t, `UPDATE users SET password_hash='new-secret-hash' WHERE id=$1`, user)
	key := e.scalar(t, `INSERT INTO api_keys (tenant_id, user_id, name, key_hash) VALUES ($1,$2,'k','key-secret-hash') RETURNING id::text`, fx.ID, user)
	e.exec(t, `UPDATE api_keys SET last_used_at=now() WHERE id=$1`, key)
	hook := e.scalar(t, `INSERT INTO webhook_subscriptions (tenant_id, url, event_types, secret)
		VALUES ($1,'https://example.invalid/hook','{update}','whsec-signing-secret') RETURNING id::text`, fx.ID)
	e.exec(t, `UPDATE webhook_subscriptions SET active=false, secret='whsec-rotated-secret' WHERE id=$1`, hook)
	e.exec(t, `UPDATE webhook_subscriptions SET consecutive_failures=3, updated_at=now() WHERE id=$1`, hook)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now(), 60)
	doc := e.scalar(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'sonstiges','text/plain','a.txt',6,'secret'::bytea) RETURNING id::text`, fx.ID, fx.ClientID)

	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1
		AND concat(before::text, after::text) ~ '(secret-hash|password_hash|key_hash|whsec|"secret")'`, fx.ID); got != "0" {
		t.Fatalf("%s history rows contain a hash", got)
	}
	if got := len(e.changes(t, fx.ID, "webhook_subscription", hook)); got != 2 {
		t.Fatalf("webhook subscription has %d history entries, want its creation and the deactivation (failure counter and secret rotation alone record nothing)", got)
	}
	if got := len(e.changes(t, fx.ID, "api_key", key)); got != 1 {
		t.Fatalf("touching last_used_at wrote %d api key changes, want only the creation", got)
	}
	for _, c := range e.changes(t, fx.ID, "visit", visit) {
		for _, f := range []string{"signature_data", "start_lat", "end_accuracy"} {
			if _, ok := c.After[f]; ok {
				t.Fatalf("visit history carries %s", f)
			}
		}
	}
	for _, c := range e.changes(t, fx.ID, "client_document", doc) {
		if _, ok := c.After["data"]; ok {
			t.Fatalf("document history carries the file contents: %+v", c.After)
		}
	}
}

// Every table that holds tenant data records its changes, or is listed in
// history_exempt_tables with the reason it does not, or is listed in
// history_field_only_tables and records the names of the changed fields without
// their values. The event trigger
// auto_track_entities does the tracking when a table is created or altered; this
// test is the safety net that finds a table the trigger did not cover.
func TestEveryTenantTableIsTrackedOrExempt(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rows, err := e.owner.Query(ctx, `
		SELECT c.relname,
		       EXISTS (SELECT 1 FROM pg_trigger g
		               WHERE g.tgrelid = c.oid AND g.tgfoid = 'record_entity_change'::regproc AND g.tgenabled = 'O'),
		       EXISTS (SELECT 1 FROM history_exempt_tables x WHERE x.table_name = c.relname),
		       EXISTS (SELECT 1 FROM history_field_only_tables f WHERE f.table_name = c.relname),
		       EXISTS (SELECT 1 FROM pg_trigger g
		               WHERE g.tgrelid = c.oid AND g.tgfoid = 'record_entity_field_names'::regproc AND g.tgenabled = 'O')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname='public' AND c.relkind IN ('r','p') AND NOT c.relispartition
		  AND (c.relname = 'tenants' OR EXISTS (SELECT 1 FROM pg_attribute a
		       WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped))
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var table string
		var tracked, exempt, fieldsOnly, fieldTrigger bool
		if err := rows.Scan(&table, &tracked, &exempt, &fieldsOnly, &fieldTrigger); err != nil {
			t.Fatal(err)
		}
		seen[table] = true
		switch {
		case fieldsOnly && (tracked || exempt):
			t.Errorf("%s is listed in history_field_only_tables and also records values or is exempt", table)
		case fieldsOnly && !fieldTrigger:
			t.Errorf("%s is listed in history_field_only_tables but has no record_entity_field_names trigger", table)
		case fieldsOnly:
		case fieldTrigger:
			t.Errorf("%s records field names only but is not listed in history_field_only_tables, so automatic tracking would replace its trigger", table)
		case tracked && exempt:
			t.Errorf("%s is tracked but listed in history_exempt_tables", table)
		case !tracked && !exempt:
			t.Errorf("%s holds tenant data but neither records changes nor is exempt: the event trigger auto_track_entities should have tracked it", table)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	listed, err := e.owner.Query(ctx, `SELECT table_name FROM history_exempt_tables UNION SELECT table_name FROM history_field_only_tables ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer listed.Close()
	for listed.Next() {
		var table string
		if err := listed.Scan(&table); err != nil {
			t.Fatal(err)
		}
		if !seen[table] {
			t.Errorf("history_exempt_tables lists %s, which is no tenant data table", table)
		}
	}
	if err := listed.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestApplicationRoleCannotRewriteHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `INSERT INTO audit_log (tenant_id, action, entity) VALUES ($1,'probe','client')`, fx.ID)
	for _, table := range []string{"entity_changes", "entity_versions", "audit_log"} {
		for _, stmt := range []string{
			`UPDATE ` + table + ` SET tenant_id=tenant_id`,
			`DELETE FROM ` + table,
			`TRUNCATE ` + table,
		} {
			e.inTenant(t, fx.ID, func(tx pgx.Tx) {
				requireDenied(t, stmt, exec(tx, stmt))
			})
		}
	}
	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		stmt := `INSERT INTO entity_changes (tenant_id, entity, entity_id, version, op, channel)
			VALUES ($1,'client',gen_random_uuid(),1,'create','app')`
		requireDenied(t, "forging an entity change", exec(tx, stmt, fx.ID))
	})
	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		requireDenied(t, "reading the version counters", exec(tx, `SELECT 1 FROM entity_versions`))
	})
}

func exec(tx pgx.Tx, sql string, args ...any) error {
	_, err := tx.Exec(context.Background(), sql, args...)
	return err
}

// requireDenied fails unless err is Postgres' insufficient_privilege, so a typo
// in the statement cannot satisfy the test.
func requireDenied(t *testing.T, what string, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("%s: got %v, want permission denied", what, err)
	}
}

func TestEntityChangesFollowTenantIsolation(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.inTenant(t, a.ID, func(tx pgx.Tx) {
		var other int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM entity_changes WHERE tenant_id=$1`, b.ID).Scan(&other); err != nil {
			t.Fatal(err)
		}
		if other != 0 {
			t.Fatalf("tenant A reads %d changes of tenant B", other)
		}
		var own int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM entity_changes`).Scan(&own); err != nil {
			t.Fatal(err)
		}
		if own == 0 {
			t.Fatal("tenant A cannot read its own changes")
		}
	})
}

func TestDeletingATenantRemovesItsHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `DELETE FROM tenants WHERE id=$1`, fx.ID)
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1`, fx.ID); got != "0" {
		t.Fatalf("%s changes survived their tenant", got)
	}
}

// A SECURITY DEFINER function without pg_temp on its search_path looks names up
// in the temporary schema first, which any session may fill. A new definer
// function that forgets the setting fails here.
func TestEverySecurityDefinerFunctionPinsItsSearchPath(t *testing.T) {
	e := newEnv(t)
	rows, err := e.owner.Query(context.Background(), `
		SELECT p.proname, COALESCE(p.proconfig, '{}')
		FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public' AND p.prosecdef
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var name string
		var config []string
		if err := rows.Scan(&name, &config); err != nil {
			t.Fatal(err)
		}
		count++
		if !slices.Contains(config, "search_path=public, pg_temp") {
			t.Errorf("%s is SECURITY DEFINER with settings %v, want search_path = public, pg_temp", name, config)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no SECURITY DEFINER function found, so the test checks nothing")
	}
}
