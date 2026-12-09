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

// A round that exceeds its deadline rolls back and leaves the cursor where it
// was. The test runs on a database of its own: on the shared one the dispatcher
// of a running API, or another package's round, holds and moves the single
// cursor row, so the test cannot tell its round's effect from theirs. The round
// stalls on a lock the test holds on webhook_subscriptions, which every round
// reads, with or without rows.
func TestDispatchRoundThatExceedsItsDeadlineRollsBack(t *testing.T) {
	e := newOwnEnv(t)
	ctx := context.Background()
	e.burnTransactionIDs(t)
	before := e.cursor(t)

	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `LOCK TABLE webhook_subscriptions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	const deadline = 500 * time.Millisecond
	start := time.Now()
	_, err = NewDispatcher(e.app, deadline).RunOnce(ctx)
	if err == nil {
		t.Fatal("RunOnce succeeded while its query was stalled")
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("RunOnce ran %v past a %v deadline", took, deadline)
	}
	if got := e.cursor(t); got != before {
		t.Fatalf("cursor moved from %s to %s", before, got)
	}

	// Once nothing stalls the round, it moves the cursor over the burned
	// transaction ids. The snapshot's xmin spans the whole cluster, so a
	// transaction in another database can hold it back for a moment; the loop
	// waits that out. It shows that the unmoved cursor above is the rollback's
	// doing and not an empty window.
	tx.Rollback(ctx)
	for deadline := time.Now().Add(10 * time.Second); ; {
		if _, err := NewDispatcher(e.app, time.Minute).RunOnce(ctx); err != nil {
			t.Fatalf("the round after the failed one: %v", err)
		}
		if e.cursor(t) != before {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("cursor stayed at %s after rounds over a non-empty window", before)
		}
		e.burnTransactionIDs(t)
		time.Sleep(20 * time.Millisecond)
	}
}
