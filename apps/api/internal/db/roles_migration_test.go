package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// freshDatabase creates an empty database for one test and drops it afterwards.
func freshDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "migtest_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	u, _ := url.Parse(ownerURL)
	u.Path = "/" + name
	pool, err := Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`)
		admin.Close()
	})
	return pool
}

// Story: module-und-berechtigungen: Migration bestehender Zugänge
// Story: module-und-berechtigungen: Bestehender Zugang ohne Verknüpfung
func TestRolesMigrationCarriesLegacyRoles(t *testing.T) {
	db := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, db, "030"); err != nil {
		t.Fatal(err)
	}
	q := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := db.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
		return v
	}
	tenant := q(`INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id::text`)
	want := map[string]string{
		"office": "buero", "pdl": "pdl", "teamlead": "teamleitung", "field": "betreuungskraft", "client": "kunde",
	}
	for legacy := range want {
		q(`INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1, $2 || '@alt.test', 'x', $2, $2) RETURNING id::text`,
			tenant, legacy)
	}
	q(`INSERT INTO api_keys (tenant_id, user_id, name, key_hash)
		SELECT tenant_id, id, 'k', 'hash-office' FROM users WHERE role = 'office' RETURNING id::text`)

	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	for legacy, key := range want {
		email := legacy + "@alt.test"
		if got := q(`SELECT string_agg(ur.role_key, ',') FROM user_roles ur JOIN users u ON u.id = ur.user_id WHERE u.email = $1`, email); got != key {
			t.Errorf("%s: roles %q, want %q", legacy, got, key)
		}
		if got := q(`SELECT token_version::text FROM users WHERE email = $1`, email); got != "1" {
			t.Errorf("%s: token version %s, want 1", legacy, got)
		}
		if got := q(`SELECT role FROM lookup_login($1)`, email); got != legacy {
			t.Errorf("%s: legacy lookup_login returns role %q", legacy, got)
		}
		var keys []string
		if err := db.QueryRow(ctx, `SELECT role_keys FROM lookup_login_roles($1)`, email).Scan(&keys); err != nil || !slices.Equal(keys, []string{key}) {
			t.Errorf("%s: lookup_login_roles returns %v, %v", legacy, keys, err)
		}
	}
	if got := q(`SELECT role FROM lookup_api_key('hash-office')`); got != "office" {
		t.Errorf("legacy lookup_api_key returns role %q", got)
	}

	// A login with only a custom role cannot be represented by a legacy role:
	// the previous image must not find it, this version must.
	q(`INSERT INTO roles (tenant_id, key, name, kind, permissions)
		VALUES ($1, 'abrechnung', 'Abrechnung', 'personal', '{rechnungen.lesen:alle,rechnungen.ausstellen}') RETURNING id::text`, tenant)
	if _, err := db.Exec(ctx, `UPDATE user_roles SET role_key = 'abrechnung' WHERE user_id = (SELECT id FROM users WHERE email = 'office@alt.test')`); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`SELECT count(*) FROM lookup_login('office@alt.test')`,
		`SELECT count(*) FROM lookup_api_key('hash-office')`,
	} {
		if got := q(sql); got != "0" {
			t.Errorf("%s: %s rows, want 0", sql, got)
		}
	}
	if got := q(`SELECT array_to_string(role_keys, ',') FROM lookup_api_key_roles('hash-office')`); got != "abrechnung" {
		t.Errorf("lookup_api_key_roles returns %q", got)
	}
	if got := q(`SELECT array_to_string(role_keys, ',') FROM lookup_login_roles('office@alt.test')`); got != "abrechnung" {
		t.Errorf("lookup_login_roles returns %q", got)
	}
}

func TestUserRolesRejectUnknownRoles(t *testing.T) {
	db := freshDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var tenant, user string
	if err := db.QueryRow(ctx, `INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'f@t.test', 'F', 'field') RETURNING id::text`, tenant).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'gibtsnicht')`, tenant, user); err == nil {
		t.Fatal("an unknown role key was accepted")
	}
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'teamleitung')`, tenant, user); err != nil {
		t.Fatalf("a system role key was refused: %v", err)
	}
}

// The previous image changes a login's role by writing users.role only; the
// login's roles follow, so it can still sign in through the legacy lookups.
func TestLegacyRoleChangeReplacesTheRoles(t *testing.T) {
	db := freshDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var tenant, user string
	if err := db.QueryRow(ctx, `INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'f@t.test', 'F', 'field') RETURNING id::text`, tenant).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'teamleitung')`, tenant, user); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE users SET role = 'office' WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	var roles string
	if err := db.QueryRow(ctx, `SELECT string_agg(role_key, ',' ORDER BY role_key) FROM user_roles WHERE user_id = $1`, user).Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if roles != "buero" {
		t.Errorf("roles after the role change: %q, want buero", roles)
	}
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'pdl')`, tenant, user); err != nil {
		t.Fatal(err)
	}
	// Writing the same role again changes nothing.
	if _, err := db.Exec(ctx, `UPDATE users SET role = 'office', name = 'G' WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM user_roles WHERE user_id = $1`, user).Scan(&n); err != nil || n != 2 {
		t.Errorf("roles after another change: %d %v", n, err)
	}
}

func TestManagementRolesMigration(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "058"); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"nord", "sued"} {
		var user string
		err := pool.QueryRow(ctx, `
			WITH tenant AS (INSERT INTO tenants (name, slug) VALUES ($1, $1) RETURNING id)
			INSERT INTO users (tenant_id, email, name, role)
			SELECT id, $1 || '@example.test', $1, 'office' FROM tenant
			RETURNING id::text`, slug).Scan(&user)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	for _, slug := range []string{"nord", "sued"} {
		t.Run(slug, func(t *testing.T) {
			var keys []string
			if err := pool.QueryRow(ctx, `SELECT role_keys FROM lookup_login_roles($1)`,
				slug+"@example.test").Scan(&keys); err != nil || !slices.Equal(keys, []string{"buero"}) {
				t.Fatalf("existing assignments = %v (%v), want [buero]", keys, err)
			}
			for _, key := range []string{"verwaltung", "geschaeftsfuehrung"} {
				_, err := pool.Exec(ctx, `
					INSERT INTO user_roles (tenant_id, user_id, role_key)
					SELECT tenant_id, id, $2 FROM users WHERE email = $1`, slug+"@example.test", key)
				if err != nil {
					t.Errorf("could not assign %s: %v", key, err)
				}
				_, err = pool.Exec(ctx, `
					INSERT INTO roles (tenant_id, key, name, kind)
					SELECT id, $2, $2, 'personal' FROM tenants WHERE slug = $1`, slug, key)
				var constraint *pgconn.PgError
				if !errors.As(err, &constraint) || constraint.Code != "23514" {
					t.Errorf("custom role %s: got %v, want check constraint violation", key, err)
				}
			}
		})
	}
}

func TestManagementRolesMigrationRejectsCustomKeyCollision(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "058"); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(ctx, `
		WITH tenant AS (INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id),
		custom AS (
			INSERT INTO roles (tenant_id, key, name, kind, permissions)
			SELECT id, 'verwaltung', 'Abrechnung', 'personal', '{rechnungen.lesen:alle}' FROM tenant
			RETURNING tenant_id, key
		),
		account AS (
			INSERT INTO users (tenant_id, email, name, role)
			SELECT id, 'alt@example.test', 'Alt', 'field' FROM tenant
			RETURNING tenant_id, id
		)
		INSERT INTO user_roles (tenant_id, user_id, role_key)
		SELECT a.tenant_id, a.id, c.key FROM account a JOIN custom c USING (tenant_id)`)
	if err != nil {
		t.Fatal(err)
	}

	var constraint *pgconn.PgError
	if err := Migrate(ctx, pool); !errors.As(err, &constraint) || constraint.Code != "23514" {
		t.Fatalf("migration returned %v, want check constraint violation", err)
	}

	var keys, grants []string
	err = pool.QueryRow(ctx, `
		SELECT access.role_keys, access.custom_grants
		FROM lookup_login_roles('alt@example.test') AS login
		CROSS JOIN LATERAL session_access(login.user_id, login.tenant_id) AS access`).Scan(&keys, &grants)
	if err != nil || !slices.Equal(keys, []string{"betreuungskraft", "verwaltung"}) ||
		!slices.Equal(grants, []string{"rechnungen.lesen:alle"}) {
		t.Errorf("existing roles and custom grants = %v, %v (%v)", keys, grants, err)
	}
}
