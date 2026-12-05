package db

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// migrated returns a migrated database with one tenant and the tenant's id.
func migrated(t *testing.T) (*pgxTest, string) {
	t.Helper()
	pool := freshDatabase(t)
	if err := Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	return p, p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
}

type pgxTest struct {
	t    *testing.T
	pool interface {
		Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
		QueryRow(context.Context, string, ...any) pgx.Row
	}
}

func (p *pgxTest) exec(sql string, args ...any) {
	p.t.Helper()
	if _, err := p.pool.Exec(context.Background(), sql, args...); err != nil {
		p.t.Fatalf("%v\n%s", err, sql)
	}
}

func (p *pgxTest) scalar(sql string, args ...any) string {
	p.t.Helper()
	return scalar(p.t, p.pool, sql, args...)
}

func TestNewTenantTableIsTrackedWithoutACall(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(`CREATE TABLE widgets (id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE, name TEXT NOT NULL)`)
	p.exec(`INSERT INTO widgets (tenant_id, name) VALUES ($1, 'first')`, tenant)

	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets' AND op='create'`, tenant); got != "1" {
		t.Fatalf("a table created without track_entity recorded %s creations, want 1", got)
	}
}

func TestSecretColumnAddedLaterStaysOutOfTheHistory(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(`CREATE TABLE widgets (id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE, name TEXT NOT NULL)`)
	p.exec(`ALTER TABLE widgets ADD COLUMN api_secret TEXT, ADD COLUMN home_lat DOUBLE PRECISION,
		ADD COLUMN scan BYTEA, ADD COLUMN plate TEXT, ADD COLUMN token_expires_at TIMESTAMPTZ`)
	p.exec(`INSERT INTO widgets (tenant_id, name, api_secret, home_lat, scan, plate, token_expires_at)
		VALUES ($1, 'w', 'hunter2-value', 51.2, 'file-bytes', 'NE-XY 12', now())`, tenant)
	p.exec(`UPDATE widgets SET api_secret = 'rotated-value'`)

	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant); got != "1" {
		t.Fatalf("history has %s entries, want the creation only: a secret-only update must record nothing", got)
	}
	after := p.scalar(`SELECT after::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant)
	for _, leaked := range []string{"api_secret", "hunter2", "home_lat", "scan"} {
		if strings.Contains(after, leaked) {
			t.Errorf("history carries %s: %s", leaked, after)
		}
	}
	for _, kept := range []string{"plate", "token_expires_at"} {
		if !strings.Contains(after, `"`+kept+`"`) {
			t.Errorf("%s holds no secret and no location, yet is missing: %s", kept, after)
		}
	}
}

func TestExistingEntityNameAndExclusionsSurviveAlterTable(t *testing.T) {
	p, _ := migrated(t)
	args := `SELECT encode(g.tgargs, 'escape') FROM pg_trigger g
		WHERE g.tgrelid = 'users'::regclass AND g.tgname = 'entity_change'`
	before := p.scalar(args)
	p.exec(`ALTER TABLE users ADD COLUMN signing_token TEXT`)
	after := p.scalar(args)

	if !strings.HasPrefix(after, `user\000`) {
		t.Fatalf("entity name changed: %q", after)
	}
	for _, kept := range []string{"password_hash", "token_version", "signing_token"} {
		if !strings.Contains(after, kept) {
			t.Errorf("exclusions lost %s: %q (before %q)", kept, after, before)
		}
	}
}

func TestExemptTableIsLeftAlone(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(`INSERT INTO history_exempt_tables (table_name, reason) VALUES ('scratch', 'test fixture')`)
	p.exec(`CREATE TABLE scratch (id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE)`)
	p.exec(`INSERT INTO scratch (tenant_id) VALUES ($1)`, tenant)

	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity='scratch'`); got != "0" {
		t.Fatalf("an exempt table recorded %s changes", got)
	}
}

func TestExemptionNeedsAReason(t *testing.T) {
	p, _ := migrated(t)
	for _, reason := range []string{"", "   "} {
		_, err := p.pool.Exec(context.Background(), `INSERT INTO history_exempt_tables (table_name, reason) VALUES ('x', $1)`, reason)
		if err == nil {
			t.Errorf("reason %q was accepted", reason)
		}
	}
	if _, err := p.pool.Exec(context.Background(), `INSERT INTO history_exempt_tables (table_name, reason) VALUES ('x', NULL)`); err == nil {
		t.Error("a missing reason was accepted")
	}
}

func TestTenantTableWithoutIdIsRefusedLoudly(t *testing.T) {
	p, _ := migrated(t)
	_, err := p.pool.Exec(context.Background(), `CREATE TABLE links (
		tenant_id UUID NOT NULL REFERENCES tenants(id), a UUID NOT NULL, PRIMARY KEY (tenant_id, a))`)
	if err == nil || !strings.Contains(err.Error(), "history_exempt_tables") {
		t.Fatalf("got %v, want an error that names history_exempt_tables", err)
	}
}

func TestMigrationWithoutSuperuserRightsFailsLoudly(t *testing.T) {
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool := freshDatabase(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DO $$ BEGIN
		IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'migtest_plain') THEN
			CREATE ROLE migtest_plain NOSUPERUSER;
		END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	body, err := migrationsFS.ReadFile("migrations/040_auto_track_entities.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE migtest_plain`); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, string(body))
	if err == nil || !strings.Contains(err.Error(), "superuser") {
		t.Fatalf("got %v, want a message that says the migration needs a superuser", err)
	}
}

func widgetsTable(p *pgxTest) {
	p.exec(`CREATE TABLE widgets (id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE, name TEXT NOT NULL)`)
}

func TestWiderSecretAndLocationNamesStayOutOfTheHistory(t *testing.T) {
	p, tenant := migrated(t)
	widgetsTable(p)
	p.exec(`ALTER TABLE widgets ADD COLUMN api_key TEXT, ADD COLUMN private_key TEXT, ADD COLUMN signing_key TEXT,
		ADD COLUMN pin TEXT, ADD COLUMN otp_code TEXT, ADD COLUMN credentials TEXT,
		ADD COLUMN latitude DOUBLE PRECISION, ADD COLUMN lon DOUBLE PRECISION, ADD COLUMN longitude DOUBLE PRECISION,
		ADD COLUMN key TEXT, ADD COLUMN sort_key TEXT, ADD COLUMN monkey TEXT, ADD COLUMN spin TEXT`)
	p.exec(`INSERT INTO widgets (tenant_id, name, api_key, private_key, signing_key, pin, otp_code, credentials,
			latitude, lon, longitude, key, sort_key, monkey, spin)
		VALUES ($1, 'w', 'a', 'b', 'c', 'd', 'e', 'f', 1, 2, 3, 'k', 's', 'm', 'x')`, tenant)

	after := p.scalar(`SELECT after::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant)
	for _, hidden := range []string{"api_key", "private_key", "signing_key", `"pin"`, "otp_code", "credentials", "latitude", `"lon"`, "longitude"} {
		if strings.Contains(after, hidden) {
			t.Errorf("history carries %s: %s", hidden, after)
		}
	}
	// A bare "key" is a sort key or a lookup key as often as a secret, and a name that only contains a keyword is no match.
	for _, kept := range []string{`"key"`, "sort_key", "monkey", `"spin"`} {
		if !strings.Contains(after, kept) {
			t.Errorf("%s holds no secret by its name, yet is missing: %s", kept, after)
		}
	}
}

func TestExcludedColumnStaysExcludedWhenRenamed(t *testing.T) {
	p, tenant := migrated(t)
	widgetsTable(p)
	p.exec(`ALTER TABLE widgets ADD COLUMN api_secret TEXT`)
	p.exec(`ALTER TABLE widgets RENAME COLUMN api_secret TO note`)
	p.exec(`INSERT INTO widgets (tenant_id, name, note) VALUES ($1, 'w', 'hunter2-value')`, tenant)
	p.exec(`UPDATE widgets SET note = 'rotated-value'`)

	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant); got != "1" {
		t.Fatalf("history has %s entries: renaming an excluded column must not bring its values into the history", got)
	}
	if after := p.scalar(`SELECT after::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant); strings.Contains(after, "note") || strings.Contains(after, "hunter2") {
		t.Fatalf("the renamed column entered the history: %s", after)
	}
}

func TestExcludedColumnCanBeReIncludedOnPurpose(t *testing.T) {
	p, tenant := migrated(t)
	widgetsTable(p)
	p.exec(`ALTER TABLE widgets ADD COLUMN api_secret TEXT`)
	p.exec(`ALTER TABLE widgets RENAME COLUMN api_secret TO note`)
	// The documented way back: forget the column and set the trigger without it.
	p.exec(`DELETE FROM history_excluded_columns WHERE table_name = 'widgets'`)
	p.exec(`SELECT track_entity('widgets', 'widgets', '')`)
	p.exec(`ALTER TABLE widgets ADD COLUMN extra TEXT`) // a later ALTER TABLE must not exclude it again
	p.exec(`INSERT INTO widgets (tenant_id, name, note) VALUES ($1, 'w', 'visible-value')`, tenant)

	if after := p.scalar(`SELECT after::text FROM entity_changes WHERE tenant_id=$1 AND entity='widgets'`, tenant); !strings.Contains(after, "visible-value") {
		t.Fatalf("a column that was re-included on purpose is still hidden: %s", after)
	}
}

func TestCreateTableAsAndSelectIntoAreTracked(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(`CREATE TABLE snapshot_a AS SELECT gen_random_uuid() AS id, '` + tenant + `'::uuid AS tenant_id, 'x'::text AS name`)
	p.exec(`SELECT gen_random_uuid() AS id, '` + tenant + `'::uuid AS tenant_id, 'x'::text AS name INTO snapshot_b`)
	for _, table := range []string{"snapshot_a", "snapshot_b"} {
		p.exec(`INSERT INTO `+table+` (id, tenant_id, name) VALUES (gen_random_uuid(), $1, 'new')`, tenant)
		if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity=$2`, tenant, table); got != "1" {
			t.Errorf("%s recorded %s creations, want 1: a table made by CREATE TABLE AS or SELECT INTO needs its trigger too", table, got)
		}
	}
}
