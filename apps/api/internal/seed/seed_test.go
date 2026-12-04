package seed

import (
	"context"
	"os"
	"testing"

	"matthias/api/internal/db"
)

// TestBackfillAddsMissingClientUser runs in a rolled-back transaction, so the
// shared test database keeps its demo users.
func TestBackfillAddsMissingClientUser(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const email = "kunde@matthias.de"
	var wantClient string
	if err := tx.QueryRow(ctx, `DELETE FROM users WHERE email=$1 RETURNING client_id::text`, email).Scan(&wantClient); err != nil {
		t.Fatalf("demo client user missing before the test: %v", err)
	}
	for range 2 {
		if err := backfillClientUsers(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}

	var role, gotClient string
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*), min(role), min(client_id::text) FROM users WHERE email=$1`, email).
		Scan(&count, &role, &gotClient); err != nil {
		t.Fatal(err)
	}
	if count != 1 || role != "client" || gotClient != wantClient {
		t.Fatalf("after backfill: %d users, role %q, client %s; want one client user for %s", count, role, gotClient, wantClient)
	}
}
