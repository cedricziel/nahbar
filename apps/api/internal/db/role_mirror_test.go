package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func migratedLogin(t *testing.T) (*pgxpool.Pool, string, string) {
	t.Helper()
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
	return db, tenant, user
}

func scalar(t *testing.T, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := q.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return v
}

const rolesOf = `SELECT coalesce(string_agg(role_key, ',' ORDER BY role_key), '') FROM user_roles WHERE user_id = $1`

// This version writes users.role as a mirror of roles it has set; that write
// must keep them. TestLegacyRoleChangeReplacesTheRoles covers the write of the
// previous image, which still replaces them.
func TestRoleMirrorKeepsTheRoles(t *testing.T) {
	db, tenant, user := migratedLogin(t)
	ctx := context.Background()
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'teamleitung')`, tenant, user); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL app.role_mirror = 'on'`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET role = 'teamlead' WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	if got := scalar(t, tx, rolesOf, user); got != "betreuungskraft,teamleitung" {
		t.Errorf("roles after the mirror write: %q", got)
	}
	created := scalar(t, tx, `INSERT INTO users (tenant_id, email, name, role) VALUES ($1, 'n@t.test', 'N', 'field') RETURNING id::text`, tenant)
	if got := scalar(t, tx, rolesOf, created); got != "" {
		t.Errorf("a login created with the mirror setting got roles %q", got)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got := scalar(t, db, `SELECT role FROM lookup_login('f@t.test')`); got != "teamlead" {
		t.Errorf("legacy lookup_login returns role %q", got)
	}
}

func TestChangingRolesRevokesTokens(t *testing.T) {
	db, tenant, user := migratedLogin(t)
	ctx := context.Background()
	version := func() string { return scalar(t, db, `SELECT token_version::text FROM users WHERE id = $1`, user) }
	before := version()
	if _, err := db.Exec(ctx, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1, $2, 'teamleitung')`, tenant, user); err != nil {
		t.Fatal(err)
	}
	added := version()
	if added == before {
		t.Fatal("adding a role kept the token version")
	}
	if _, err := db.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role_key = 'teamleitung'`, user); err != nil {
		t.Fatal(err)
	}
	if version() == added {
		t.Fatal("removing a role kept the token version")
	}
}
