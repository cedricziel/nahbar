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

// Story: chat: Frist eingestellt
func TestChatPeriodEndsOnTheLastDayOfAShorterMonth(t *testing.T) {
	e := newEnv(t)
	day := func(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		name            string
		months          int
		run, gone, kept time.Time
	}{
		{"31 March", 1, day(2027, 3, 31, 4), day(2027, 2, 27, 12), day(2027, 3, 2, 12)},
		{"29 February", 12, day(2028, 2, 29, 4), day(2027, 2, 27, 12), day(2027, 2, 28, 12)},
	} {
		tn := e.newTenant(t)
		e.scalar(t, `UPDATE tenants SET chat_retention_months=$2 WHERE id=$1 RETURNING id::text`, tn.id, c.months)
		gone := e.chatMessage(t, tn, c.gone, "")
		kept := e.chatMessage(t, tn, c.kept, "")
		if _, err := PurgeChat(context.Background(), e.app, c.run); err != nil {
			t.Fatal(err)
		}
		if got := e.chatLeft(t, gone); got != "0" {
			t.Errorf("%s: the message before the period is left", c.name)
		}
		if got := e.chatLeft(t, kept); got != "1" {
			t.Errorf("%s: a message within the period was deleted", c.name)
		}
	}
}

// Story: chat: Frist eingestellt
func TestChatPurgeKeepsWhatItDeletedWhenItIsCutOff(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE tenants SET chat_retention_months=12 WHERE id=$1 RETURNING id::text`, tn.id)
	defer func(n int) { chatBatch = n }(chatBatch)
	chatBatch = 2

	old := now.AddDate(0, -13, 0)
	var threads []string
	for range 5 {
		parent := e.chatMessage(t, tn, old, "")
		threads = append(threads, parent, e.chatMessage(t, tn, old, parent))
	}
	// A second room that somebody else keeps locked stops the run there.
	room := e.scalar(t, `INSERT INTO chat_rooms (id, tenant_id, name, kind)
		VALUES (('ffffffff-ffff-4fff-bfff-'||left(md5(random()::text),12))::uuid, $1, 'Tour', 'personen') RETURNING id::text`, tn.id)
	blocked := e.scalar(t, `INSERT INTO chat_messages (tenant_id, room_id, body, created_at)
		VALUES ($1,$2,'x',$3) RETURNING id::text`, tn.id, room, old)
	ctx := context.Background()
	lock, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback(ctx) }()
	if _, err := lock.Exec(ctx, `SELECT 1 FROM chat_rooms WHERE id=$1 FOR UPDATE`, room); err != nil {
		t.Fatal(err)
	}

	cut, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if _, err := PurgeChat(cut, e.app, now); err == nil {
		t.Fatal("the run was not held up by the locked room")
	}
	if got := e.chatLeft(t, threads...); got != "0" {
		t.Errorf("%s of 10 messages of the free room are left", got)
	}
	if got := e.chatLeft(t, blocked); got != "1" {
		t.Errorf("the message of the locked room is gone")
	}
	if err := lock.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	res, err := PurgeChat(ctx, e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if res < 1 || e.chatLeft(t, blocked) != "0" {
		t.Errorf("the next run did not finish: %d deleted", res)
	}
}
