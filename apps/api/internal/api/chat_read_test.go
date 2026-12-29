package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const chatCountersPath = "/api/v1/chat/counters"

func (e *itEnv) markRead(t *testing.T, token, room, message string) {
	t.Helper()
	e.expect(t, 204, "POST", chatRoomsPath+"/"+room+"/read", token, map[string]any{"messageId": message})
}

// unread is what the counters tell about the room, as "dot number", and the
// number at the chat.
func (e *itEnv) unread(t *testing.T, token, room string) (string, float64) {
	t.Helper()
	out := e.expect(t, 200, "GET", chatCountersPath, token, nil)
	for _, r := range out["rooms"].([]any) {
		if r := r.(map[string]any); r["id"] == room {
			return fmt.Sprint(r["unread"], " ", r["mentions"]), out["mentions"].(float64)
		}
	}
	return "absent", out["mentions"].(float64)
}

func (e *itEnv) wantUnread(t *testing.T, token, room, want string, total float64) {
	t.Helper()
	if got, n := e.unread(t, token, room); got != want || n != total {
		t.Errorf("room %q and chat %v, want %q and %v", got, n, want, total)
	}
}

func (e *itEnv) mentionIn(t *testing.T, fx tenantFx, token, path, name string) string {
	t.Helper()
	id := uuid.NewString()
	e.expect(t, 201, "POST", path, token, map[string]any{"id": id, "text": "@" + name,
		"mentions": []any{e.mention(t, fx, name, "@"+name, "@"+name)}})
	return id
}

// Story: chat: Ungelesene Nachricht ohne Erwähnung
func TestUnreadChatMessageShowsADot(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	field := fx.Tokens["field"]
	e.wantUnread(t, field, room, "false 0", 0)
	own := e.say(t, field, room, "meins")
	e.wantUnread(t, field, room, "false 0", 0)
	e.say(t, fx.Tokens["teamlead"], room, "Moin")
	e.wantUnread(t, field, room, "true 0", 0)
	// Reading up to an older message leaves the newer one unread.
	e.markRead(t, field, room, own)
	e.wantUnread(t, field, room, "true 0", 0)
}

// Story: chat: Erwähnung
func TestChatMentionCountsAlsoInAMutedRoom(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	general := e.generalRoom(t, fx)
	e.expect(t, 200, "PUT", chatRoomsPath+"/"+room+"/mute", field, map[string]any{"muted": true})
	mention := e.mentionIn(t, fx, pdl, messagesPath(room), "field")
	e.wantUnread(t, field, room, "true 1", 1)
	e.wantUnread(t, field, general, "false 0", 1)
	listed := e.rooms(t, field)["Frühdienst"]
	last := listed["lastMessage"].(map[string]any)
	if listed["unread"] != true || listed["mentions"] != float64(1) || last["text"] != "@field" ||
		last["author"].(map[string]any)["name"] != "pdl" || last["at"] == nil {
		t.Errorf("room list %v", listed)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/notices", field, nil); len(items(t, got)) != 0 {
		t.Errorf("the bell shows %v", got)
	}
	e.markRead(t, field, room, mention)
	e.wantUnread(t, field, room, "false 0", 0)
}

func TestChatRepliesAreReadPerThread(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	mine := e.say(t, field, room, "Wer hat den Schlüssel?")
	theirs := e.say(t, pdl, room, "Anderes")
	answer := e.reply(t, pdl, room, mine, "Ich")
	other := e.mentionIn(t, fx, pdl, repliesPath(room, theirs), "field")
	e.wantUnread(t, field, room, "true 2", 2)

	state := func() string {
		out := ""
		for _, entry := range e.history(t, field, room) {
			r := entry["replies"].(map[string]any)
			out += fmt.Sprint(r["unread"], r["mentions"], " ")
		}
		return out
	}
	if got := state(); got != "true 1 true 1 " {
		t.Errorf("threads %q", got)
	}
	// Reading the room leaves what was answered in its threads.
	e.markRead(t, field, room, theirs)
	e.wantUnread(t, field, room, "true 2", 2)
	e.markRead(t, field, room, answer)
	e.wantUnread(t, field, room, "true 1", 1)
	if got := state(); got != "false 0 true 1 " {
		t.Errorf("threads %q", got)
	}
	e.markRead(t, field, room, other)
	e.wantUnread(t, field, room, "false 0", 0)
}

// The app places its divider for new messages there.
func TestChatPagesSayWhereTheUnreadPartStarts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	firstUnread := func(path string) any {
		t.Helper()
		return e.expect(t, 200, "GET", path, field, nil)["firstUnreadId"]
	}
	history, newest := messagesPath(room), messagesPath(room)+"?limit=1"
	e.say(t, field, room, "meins")
	if got := firstUnread(history); got != nil {
		t.Errorf("own messages are unread: %v", got)
	}

	gone := e.say(t, pdl, room, "weg")
	e.expect(t, 200, "DELETE", history+"/"+gone, pdl, nil)
	first := e.say(t, pdl, room, "eins")
	second := e.say(t, pdl, room, "zwei")
	// Also when it is older than the page.
	for _, path := range []string{history, newest, newest + "&poll=true"} {
		if got := firstUnread(path); got != first {
			t.Errorf("%s: first unread %v, want %s", path, got, first)
		}
	}
	e.markRead(t, field, room, first)
	if got := firstUnread(history); got != second {
		t.Errorf("first unread %v, want %s", got, second)
	}
	e.markRead(t, field, room, second)

	thread := repliesPath(room, first)
	e.reply(t, field, room, first, "von mir")
	answer := e.reply(t, pdl, room, first, "Antwort")
	if got := firstUnread(history); got != nil {
		t.Errorf("a reply is in the history: %v", got)
	}
	if got := firstUnread(thread); got != answer {
		t.Errorf("first unread reply %v, want %s", got, answer)
	}
	e.markRead(t, field, room, answer)
	if got := firstUnread(thread); got != nil {
		t.Errorf("the thread was read: %v", got)
	}
}

// Story: chat: Auf einem anderen Gerät gelesen
func TestChatReadStateIsTheSameOnEveryDeviceAndNowhereElse(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["pdl"], room, "Moin")
	phone := e.token(t, "field@"+fx.Slug+".test")
	web := e.token(t, "field@"+fx.Slug+".test")
	actions := len(e.actions(t, fx.ID))
	e.markRead(t, phone, room, message)
	e.wantUnread(t, web, room, "false 0", 0)
	if got := len(e.actions(t, fx.ID)); got != actions {
		t.Errorf("reading left %d events", got-actions)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity LIKE '%read%'`, fx.ID); got != "0" {
		t.Errorf("the read state has %s versions", got)
	}
	e.expect(t, 422, "POST", chatRoomsPath+"/"+room+"/read", web, map[string]any{"messageId": uuid.NewString()})
	private := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst")
	e.expect(t, 404, "POST", chatRoomsPath+"/"+private+"/read", web, map[string]any{"messageId": message})
	e.expect(t, 422, "POST", chatRoomsPath+"/"+private+"/read", fx.Tokens["pdl"], map[string]any{"messageId": message})
}

// loggedChat lists the access log's chat requests of the login.
func (e *itEnv) loggedChat(t *testing.T, fx tenantFx, name string) []string {
	t.Helper()
	out := []string{}
	for _, x := range e.accessRows(t, `user_id = $1 AND route LIKE '/api/v1/chat/%'`, e.chatUser(t, fx, name)) {
		out = append(out, fmt.Sprintf("%s %s %d", x.Method, strings.TrimPrefix(x.Route, "/api/v1/chat"), x.Status))
	}
	return out
}

// Story: implizite-protokollierung: Automatische Abfrage im Chat
func TestAutomaticChatPollsStayOutOfTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["pdl"], room, "Moin")
	e.reply(t, fx.Tokens["pdl"], room, message, "Nachtrag")
	e.history(t, field, room)
	for range 10 {
		e.expect(t, 200, "GET", messagesPath(room)+"?poll=true", field, nil)
	}
	e.expect(t, 200, "GET", chatCountersPath, field, nil)
	e.markRead(t, field, room, message)
	want := "[GET /rooms/{id}/messages 200]"
	if got := fmt.Sprint(e.loggedChat(t, fx, "field")); got != want {
		t.Errorf("logged %s, want %s", got, want)
	}
	// A refused poll is an entry of its own, and so is a poll of a room the
	// caller has not opened.
	private := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "teamlead")
	e.expect(t, 404, "GET", messagesPath(private)+"?poll=true", field, nil)
	e.expect(t, 200, "GET", messagesPath(private)+"?poll=true", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "GET", messagesPath(private)+"?poll=true", fx.Tokens["teamlead"], nil)
	if got := e.loggedChat(t, fx, "field"); len(got) != 2 || got[1] != "GET /rooms/{id}/messages 404" {
		t.Errorf("after the refusal %v", got)
	}
	if got := e.loggedChat(t, fx, "teamlead"); len(got) != 1 {
		t.Errorf("polling an unopened room logged %v", got)
	}
}

// An unlogged poll brings what is new. Reading back, from the start or into a
// thread not opened before is an entry like any other.
func TestOnlyPollsForNewChatEntriesStayUnlogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["pdl"], room, "Moin")
	e.reply(t, fx.Tokens["pdl"], room, message, "Nachtrag")
	logged := func(want int, path string) {
		t.Helper()
		before := len(e.loggedChat(t, fx, "field"))
		e.expect(t, 200, "GET", path, field, nil)
		if got := len(e.loggedChat(t, fx, "field")) - before; got != want {
			t.Errorf("%s left %d entries, want %d", path, got, want)
		}
	}
	history, thread := messagesPath(room), repliesPath(room, message)
	logged(1, history)
	logged(0, history+"?poll=true")
	logged(0, history+"?poll=true&after="+message)
	logged(1, history+"?poll=true&before="+message)
	logged(1, history+"?poll=true&from=oldest")
	// Opening the room opened none of its threads.
	logged(1, thread+"?poll=true")
	logged(0, thread+"?poll=true")
	logged(1, thread+"?poll=true&from=oldest")
}

func TestChatReactionsLeaveNoEvent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["pdl"], room, "Moin")
	before := len(e.actions(t, fx.ID))
	for range 2 {
		e.expect(t, 200, "POST", messagesPath(room)+"/"+message+"/reactions", fx.Tokens["field"], map[string]any{"emoji": "👍"})
	}
	if got := len(e.actions(t, fx.ID)); got != before {
		t.Errorf("reacting left %d events", got-before)
	}
}

// A message that arrives while the page is put together is in neither: the
// divider would otherwise point at an entry the app does not have.
func TestFirstUnreadChatMessageIsNotNewerThanThePage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	e.markRead(t, field, room, e.say(t, pdl, room, "gelesen"))

	// The page is read before the reactions on it, so holding those back stops
	// the request half way.
	ctx := context.Background()
	lock, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback(ctx) }()
	if _, err := lock.Exec(ctx, `LOCK TABLE chat_reactions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	answered := make(chan map[string]any, 1)
	go func() {
		var out map[string]any
		_ = json.Unmarshal(e.send("GET", messagesPath(room), nil, withHeader("Authorization", "Bearer "+field)).Body.Bytes(), &out)
		answered <- out
	}()
	for deadline := time.Now().Add(5 * time.Second); e.scalar(t,
		`SELECT count(*)::text FROM pg_locks WHERE relation = 'chat_reactions'::regclass AND NOT granted`) == "0"; {
		if time.Now().After(deadline) {
			t.Fatal("the request did not reach the reactions")
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.exec(t, `INSERT INTO chat_messages (tenant_id, room_id, author_id, body) VALUES ($1,$2,$3,'dazwischen')`,
		fx.ID, room, e.chatUser(t, fx, "pdl"))
	if err := lock.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := <-answered; got["firstUnreadId"] != nil {
		t.Errorf("first unread %v is not in %v", got["firstUnreadId"], got["items"])
	}
}
