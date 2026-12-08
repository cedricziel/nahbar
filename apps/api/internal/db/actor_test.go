package db

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// appPool connects to the database of pool as the application role.
func appPool(t *testing.T, pool *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	u.Path = "/" + pool.Config().ConnConfig.Database
	app, err := Open(context.Background(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return app
}

const insertPayer = `INSERT INTO payers (tenant_id, name, type) VALUES (current_setting('app.tenant_id')::uuid, 'Kasse', 'pflegekasse')`

// Story: implizite-protokollierung: Job ohne Akteur
func TestApplicationRoleCannotChangeTrackedRowsWithoutAChannel(t *testing.T) {
	p, tenant := migrated(t)
	app := appPool(t, p.pool)
	ctx := context.Background()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, insertPayer)
	if err == nil || !strings.Contains(err.Error(), "app.channel") {
		t.Fatalf("got %v, want a refusal that names app.channel", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p.scalar(`SELECT count(*)::text FROM payers WHERE tenant_id=$1`, tenant); got != "0" {
		t.Fatalf("%s payers committed without an actor", got)
	}
}

func TestWithActorLetsTheApplicationRoleChangeAndNamesTheJob(t *testing.T) {
	p, tenant := migrated(t)
	app := appPool(t, p.pool)
	ctx := context.Background()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := WithActor(ctx, tx, Actor{TenantID: tenant, Channel: "system", Job: "Testlauf"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, insertPayer); err != nil {
		t.Fatal(err)
	}
	var channel, actor string
	if err := tx.QueryRow(ctx, `SELECT channel, actor_name FROM entity_changes WHERE entity='payer'`).Scan(&channel, &actor); err != nil {
		t.Fatal(err)
	}
	if channel != "system" || actor != "Testlauf" {
		t.Fatalf("recorded as %s/%q, want system/Testlauf", channel, actor)
	}
}

func TestOwnerSessionWithoutChannelCountsAsSystem(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(`INSERT INTO payers (tenant_id, name, type) VALUES ($1, 'Kasse', 'pflegekasse')`, tenant)
	if got := p.scalar(`SELECT channel FROM entity_changes WHERE entity='payer'`); got != "system" {
		t.Fatalf("channel %q, want system", got)
	}
}

func TestWithActorRequiresAChannel(t *testing.T) {
	p, _ := migrated(t)
	tx, err := p.pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := WithActor(context.Background(), tx, Actor{Job: "x"}); err == nil {
		t.Fatal("an actor without a channel was accepted")
	}
}

func TestMigrationsNameThemselvesInTheHistory(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := applyMigration(ctx, pool, "998_probe.sql", `INSERT INTO tenants (name, slug) VALUES ('P', 'p')`); err != nil {
		t.Fatal(err)
	}
	if got := scalar(t, pool, `SELECT channel || '|' || coalesce(actor_name, '') FROM entity_changes WHERE entity='tenant'`); got != "system|Migration" {
		t.Fatalf("recorded as %q, want system|Migration", got)
	}
}
