package api

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

const insertChatMessage = `INSERT INTO chat_messages (tenant_id, room_id, body) VALUES ($1,$2,$3) RETURNING seq`

// Read state is the number of the last message read, so a message that commits
// late must not get a number below one that others have already read.
func TestChatMessagesAreNumberedInCommitOrder(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	ctx := context.Background()
	room := e.scalar(t, `SELECT id::text FROM chat_rooms WHERE tenant_id=$1 AND general`, fx.ID)
	roomHistory := `SELECT count(*)::text FROM entity_changes WHERE entity='chat_room' AND entity_id=$1`
	before := e.scalar(t, roomHistory, room)

	// The application role writes the messages, as the endpoint will.
	begin := func() pgx.Tx {
		t.Helper()
		tx, err := e.app.Begin(ctx)
		if err == nil {
			err = db.WithActor(ctx, tx, db.Actor{TenantID: fx.ID, Channel: "app"})
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tx.Rollback(ctx) })
		return tx
	}
	slow, fast := begin(), begin()
	var first, second int64
	if err := slow.QueryRow(ctx, insertChatMessage, fx.ID, room, "erste").Scan(&first); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		err := fast.QueryRow(ctx, insertChatMessage, fx.ID, room, "zweite").Scan(&second)
		if err == nil {
			err = fast.Commit(ctx)
		}
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("a later message got number %d (%v) while an earlier one was uncommitted", second, err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := slow.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if first != 1 || second != 2 {
		t.Errorf("numbers %d and %d, want 1 and 2", first, second)
	}
	if after := e.scalar(t, roomHistory, room); after != before {
		t.Errorf("messages wrote history of the room: %s entries, then %s", before, after)
	}
}

// Deleting or pseudonymising a login looks up its rows in every chat table.
func TestChatReferencesToLoginsAreIndexed(t *testing.T) {
	e := newEnv(t)
	got := e.scalar(t, `SELECT count(*)::text || ' ' || coalesce(string_agg(c.conname, ',' ORDER BY c.conname) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM pg_index i WHERE i.indrelid = c.conrelid
				AND (i.indkey::int2[])[0:1] @> c.conkey AND (i.indkey::int2[])[0:1] <@ c.conkey)), '')
		FROM pg_constraint c
		WHERE c.contype = 'f' AND c.confrelid = 'users'::regclass AND c.conrelid::regclass::text LIKE 'chat\_%'`)
	if got != "6 " {
		t.Errorf("keys to users and those without an index: %q, want 6 and none", got)
	}
}
