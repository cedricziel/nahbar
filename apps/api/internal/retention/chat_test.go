package retention

import (
	"context"
	"testing"
	"time"
)

// chatMessage writes a message of the tenant's general room, aged at, below
// parent unless that is empty.
func (e *env) chatMessage(t *testing.T, tn tenant, at time.Time, parent string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO chat_messages (tenant_id, room_id, body, parent_id, created_at)
		SELECT $1, id, 'Frau Meier', NULLIF($2,'')::uuid, $3 FROM chat_rooms WHERE tenant_id=$1 AND general
		RETURNING id::text`, tn.id, parent, at)
}

func (e *env) chatLeft(t *testing.T, ids ...string) string {
	t.Helper()
	return e.count(t, `SELECT count(*) FROM chat_messages WHERE id = ANY($1::uuid[])`, ids)
}

// Story: chat: Keine Frist eingestellt
func TestChatMessagesAreKeptWithoutAPeriod(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	old := e.chatMessage(t, tn, now.AddDate(-20, 0, 0), "")

	if _, err := PurgeChat(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if got := e.chatLeft(t, old); got != "1" {
		t.Errorf("a tenant without a period lost messages")
	}
}

// Story: chat: Frist eingestellt
func TestChatConversationsExpireByTheirNewestMessage(t *testing.T) {
	e := newEnv(t)
	tn, other := e.newTenant(t), e.newTenant(t)
	e.scalar(t, `UPDATE tenants SET chat_retention_months=12 WHERE id=$1 RETURNING id::text`, tn.id)

	old := now.AddDate(0, -13, 0)
	alone := e.chatMessage(t, tn, old, "")
	answered := e.chatMessage(t, tn, old, "")
	oldAnswer := e.chatMessage(t, tn, old, answered)
	live := e.chatMessage(t, tn, old, "")
	liveOld := e.chatMessage(t, tn, old, live)
	liveNew := e.chatMessage(t, tn, now.AddDate(0, 0, -1), live)
	young := e.chatMessage(t, tn, now.AddDate(0, -11, 0), "")
	note := e.scalar(t, `INSERT INTO chat_messages (tenant_id, room_id, event, created_at)
		SELECT $1, id, 'taken_over', $2 FROM chat_rooms WHERE tenant_id=$1 AND general RETURNING id::text`, tn.id, old)
	foreign := e.chatMessage(t, other, old, "")
	res, err := PurgeChat(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if res < 3 {
		t.Errorf("deleted %d, want at least the three expired", res)
	}
	if got := e.chatLeft(t, alone, answered, oldAnswer); got != "0" {
		t.Errorf("%s expired messages left", got)
	}
	if got := e.chatLeft(t, live, liveOld, liveNew, young, note, foreign); got != "6" {
		t.Errorf("%s of 6 messages to keep are left", got)
	}
}
