package accesslog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/db"
)

// freshApp migrates an empty database and returns an owner pool and a pool of
// the application role on it.
func freshApp(t *testing.T) (owner, app *pgxpool.Pool) {
	t.Helper()
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := db.Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "acctest_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	u, _ := url.Parse(ownerURL)
	u.Path = "/" + name
	owner, err = db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, owner); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	app, err = db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		app.Close()
		owner.Close()
		_, _ = admin.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`)
		admin.Close()
	})
	return owner, app
}

func scalar(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return v
}

func TestPoolSinkCopiesEntriesWithTheirIds(t *testing.T) {
	owner, app := freshApp(t)
	tenant := scalar(t, owner, `INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := "6f1c2f1e-5b7a-4a52-9d64-0e5d9a1c7b10"
	err := PoolSink(app)(context.Background(), []Entry{
		{TenantID: tenant, Channel: "app", Method: "GET", Route: "/api/v1/clients/{id}", Entity: "kern",
			EntityIDs: []string{client}, Status: 200, DurationMS: 4, RequestID: "r-1", ClientIP: "192.0.2.7"},
		{Channel: "public", Method: "POST", Route: "/api/v1/auth/login", Status: 401},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := scalar(t, owner, `SELECT count(*)::text FROM access_log`); got != "2" {
		t.Fatalf("%s rows written, want 2", got)
	}
	got := scalar(t, owner, `SELECT route || '|' || entity_ids[1]::text || '|' || status || '|' || client_ip
		FROM access_log WHERE tenant_id = $1`, tenant)
	if got != "/api/v1/clients/{id}|"+client+"|200|192.0.2.7" {
		t.Fatalf("row %q", got)
	}
	if got := scalar(t, owner, `SELECT (tenant_id IS NULL AND user_id IS NULL AND cardinality(entity_ids) = 0)::text
		FROM access_log WHERE channel = 'public'`); got != "true" {
		t.Fatal("an entry without tenant and ids must store NULL and an empty list")
	}
}

func TestPoolSinkCreatesAMissingPartition(t *testing.T) {
	owner, app := freshApp(t)
	month := "access_log_" + time.Now().UTC().Format("200601")
	if _, err := owner.Exec(context.Background(), `DROP TABLE `+month); err != nil {
		t.Fatal(err)
	}
	err := PoolSink(app)(context.Background(), []Entry{{Channel: "app", Method: "GET", Route: "/x", Status: 200}})
	if err != nil {
		t.Fatalf("the sink did not recover from the missing partition: %v", err)
	}
	if got := scalar(t, owner, `SELECT count(*)::text FROM `+month); got != "1" {
		t.Fatalf("%s rows in the new partition, want 1", got)
	}
}

func TestPoolSinkSkipsEntriesOfADeletedTenant(t *testing.T) {
	owner, app := freshApp(t)
	tenant := scalar(t, owner, `INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	gone := "6f1c2f1e-5b7a-4a52-9d64-0e5d9a1c7b99"
	err := PoolSink(app)(context.Background(), []Entry{
		{TenantID: tenant, Channel: "app", Method: "GET", Route: "/kept", Status: 200},
		{TenantID: gone, Channel: "app", Method: "GET", Route: "/dropped", Status: 200},
		{Channel: "public", Method: "GET", Route: "/public", Status: 401},
	})
	if err != nil {
		t.Fatalf("an entry of a deleted tenant failed the batch: %v", err)
	}
	if got := scalar(t, owner, `SELECT string_agg(route, ',' ORDER BY route) FROM access_log`); got != "/kept,/public" {
		t.Fatalf("routes written %q, want the two of existing tenants", got)
	}
}

func TestPoolSinkKeepsTheGoodEntriesOfABatchWithABrokenOne(t *testing.T) {
	owner, app := freshApp(t)
	err := PoolSink(app)(context.Background(), []Entry{
		{Channel: "app", Method: "GET", Route: "/first", Status: 200},
		{Channel: "not-a-channel", Method: "GET", Route: "/broken", Status: 200},
		{Channel: "app", Method: "GET", Route: "/last", Status: 200},
	})
	if err == nil {
		t.Fatal("the broken entry went unreported")
	}
	// A check on a column is no missing partition: the sink must not create
	// partitions for it, and must still write the entries that are fine.
	if got := scalar(t, owner, `SELECT string_agg(route, ',' ORDER BY route) FROM access_log`); got != "/first,/last" {
		t.Fatalf("routes written %q, want the two good ones", got)
	}
}

// A Record after Close writes for itself. If the pool is gone by then, the
// entry is lost with an error, never with a panic or a hang.
func TestRecordAfterCloseOnAClosedPoolFailsWithoutPanicking(t *testing.T) {
	_, app := freshApp(t)
	w := New(PoolSink(app), Options{FlushEvery: time.Hour})
	if err := w.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	app.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Record(Entry{Channel: "public", Method: "GET", Route: "/late", Status: 200})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Record after Close on a closed pool hangs")
	}
	if err := PoolSink(app)(context.Background(), []Entry{{Channel: "public", Method: "GET", Route: "/late", Status: 200}}); err == nil {
		t.Fatal("writing to a closed pool must return an error")
	}
}
