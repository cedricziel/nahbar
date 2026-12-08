package webhooks

import (
	"context"
	"testing"
	"time"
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

func TestDispatchRoundThatExceedsItsDeadlineRollsBack(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.burnTransactionIDs(t)
	before := e.cursor(t)

	// The change log is locked, so the round stalls after it took the cursor.
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `LOCK TABLE entity_changes IN ACCESS EXCLUSIVE MODE`); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	start := time.Now()
	_, err = NewDispatcher(e.app, 300*time.Millisecond).RunOnce(ctx)
	took := time.Since(start)
	tx.Rollback(ctx)
	if err == nil {
		t.Fatal("RunOnce succeeded while the change log was locked")
	}
	if took > 5*time.Second {
		t.Fatalf("RunOnce ran %v past a 300ms deadline", took)
	}
	if got := e.cursor(t); got != before {
		t.Fatalf("cursor moved from %s to %s", before, got)
	}

	// Nothing is left holding the cursor: the next round runs and advances it.
	if _, err := NewDispatcher(e.app, time.Minute).RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.cursor(t); got == before {
		t.Fatalf("cursor did not move after the failed round")
	}
}
