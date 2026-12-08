package webhooks

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func (e *env) cursor(t *testing.T) string {
	t.Helper()
	return e.scalar(t, `SELECT next_tx::text FROM webhook_dispatch_cursor`)
}

// burnTransactionIDs makes the dispatcher's next window non-empty, so a round
// that commits moves the cursor.
func (e *env) burnTransactionIDs(t *testing.T) {
	t.Helper()
	e.exec(t, `SELECT pg_current_xact_id()`)
}

func TestDispatchRoundSkipsWhileAnotherRunHoldsTheCursor(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM webhook_dispatch_cursor FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	e.burnTransactionIDs(t)
	before := e.cursor(t)

	start := time.Now()
	n, err := NewDispatcher(e.app, time.Minute).RunOnce(ctx)
	if err != nil || n != 0 {
		t.Fatalf("RunOnce = %d, %v; want 0, nil", n, err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("RunOnce waited %v for the lock", took)
	}
	if got := e.cursor(t); got != before {
		t.Fatalf("cursor moved from %s to %s", before, got)
	}
}

// cursorIsLocked reports whether another transaction holds the cursor row.
func (e *env) cursorIsLocked(t *testing.T) bool {
	t.Helper()
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `SELECT 1 FROM webhook_dispatch_cursor FOR UPDATE NOWAIT`)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
		return true
	}
	if err != nil {
		t.Fatal(err)
	}
	return false
}

// The test database is shared with other packages, whose dispatcher rounds move
// the cursor and whose open transactions hold the snapshot back. The test
// therefore stalls the round on a lock it controls, reads the cursor while the
// round holds it (no other round can move it then) and never expects the cursor
// to advance afterwards.
func TestDispatchRoundThatExceedsItsDeadlineRollsBack(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	// Every round reads webhook_subscriptions, with or without rows, so a lock on
	// the table stalls the round after it took the cursor.
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `LOCK TABLE webhook_subscriptions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	// Another package's round may hold the cursor; then ours skips and returns
	// nil, and we try again.
	const deadline = 500 * time.Millisecond
	var before string
	var runErr error
	for attempt := 0; attempt < 50 && runErr == nil; attempt++ {
		result := make(chan error, 1)
		go func() {
			_, err := NewDispatcher(e.app, deadline).RunOnce(ctx)
			result <- err
		}()
		before = ""
	wait:
		for timeout := time.After(10 * time.Second); ; {
			select {
			case runErr = <-result:
				break wait
			case <-timeout:
				t.Fatalf("RunOnce ran past a %v deadline", deadline)
			case <-time.After(5 * time.Millisecond):
				if before == "" && e.cursorIsLocked(t) {
					before = e.cursor(t)
				}
			}
		}
	}
	if runErr == nil {
		t.Fatal("RunOnce succeeded while its query was stalled")
	}
	if before == "" {
		t.Fatal("the round failed without ever holding the cursor")
	}
	if got := e.cursor(t); got != before {
		t.Fatalf("cursor moved from %s to %s", before, got)
	}

	tx.Rollback(ctx)
	if _, err := NewDispatcher(e.app, time.Minute).RunOnce(ctx); err != nil {
		t.Fatalf("the round after the failed one: %v", err)
	}
}
