package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// stalledBody is the body of a client that stops sending: reading it blocks
// until the test is over.
type stalledBody struct {
	reading chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *stalledBody) Read([]byte) (int, error) {
	b.once.Do(func() { close(b.reading) })
	<-b.release
	return 0, io.ErrUnexpectedEOF
}

// unhindered fails the test when next cannot be served while the body of
// another request never arrives.
func (e *itEnv) unhindered(t *testing.T, method, path, token string, next func(context.Context) int) {
	t.Helper()
	body := &stalledBody{reading: make(chan struct{}), release: make(chan struct{})}
	done := make(chan struct{})
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	go func() {
		defer close(done)
		e.handler.ServeHTTP(httptest.NewRecorder(), req)
	}()
	defer func() {
		close(body.release)
		<-done
	}()
	<-body.reading
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if status := next(ctx); status >= 300 {
		t.Errorf("%s %s with a stalled body holds up the room: %d", method, path, status)
	}
}

// sendWithin sends a message, giving up with ctx.
func (e *itEnv) sendWithin(token, room string) func(context.Context) int {
	return func(ctx context.Context) int {
		return e.send("POST", messagesPath(room), strings.NewReader(`{"id":"`+uuid.NewString()+`","text":"Moin"}`),
			withHeader("Authorization", "Bearer "+token), func(r *http.Request) { *r = *r.WithContext(ctx) }).Code
	}
}

// The room is locked for a change only once the request has arrived whole.
func TestAStalledClientDoesNotHoldUpAChatRoom(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	e.unhindered(t, "POST", messagesPath(room), field, e.sendWithin(pdl, room))
	message := e.say(t, pdl, room, "Hallo")
	for _, route := range []string{"/replies", "/reactions"} {
		e.unhindered(t, "POST", messagesPath(room)+"/"+message+route, field, e.sendWithin(pdl, room))
	}
	e.unhindered(t, "PATCH", chatRoomsPath+"/"+room, pdl, e.sendWithin(pdl, room))
}

// The driver writes values into the statement by default, and the database logs
// statements that fail or are cancelled.
func TestChatTextIsNotPartOfAStatement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	text := "Vertraulich " + uuid.NewString()
	seen := e.statementsWriting(t, text, func() { e.say(t, fx.Tokens["pdl"], room, text) })
	if len(seen) != 1 || strings.Contains(seen[0], text) {
		t.Errorf("statements %q", seen)
	}
}

func TestChatReplyTextIsNotPartOfAStatement(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["pdl"], room, "Hallo")
	text := "Vertraulich " + uuid.NewString()
	seen := e.statementsWriting(t, text, func() { e.reply(t, fx.Tokens["pdl"], room, message, text) })
	if len(seen) != 1 || strings.Contains(seen[0], text) {
		t.Errorf("statements %q", seen)
	}
}

// statementsWriting are the statements that stored a message with the text, as
// the database received them.
func (e *itEnv) statementsWriting(t *testing.T, text string, write func()) []string {
	t.Helper()
	name := "seen_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	ctx := context.Background()
	exec := func(sql string) {
		t.Helper()
		if _, err := e.owner.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE ` + name + ` (statement TEXT)`)
	exec(`CREATE FUNCTION ` + name + `() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER AS
		$$ BEGIN INSERT INTO ` + name + ` VALUES (current_query()); RETURN NEW; END $$`)
	exec(`CREATE TRIGGER ` + name + ` BEFORE INSERT ON chat_messages FOR EACH ROW
		WHEN (NEW.body = '` + text + `') EXECUTE FUNCTION ` + name + `()`)
	t.Cleanup(func() { exec(`DROP FUNCTION ` + name + ` CASCADE`); exec(`DROP TABLE ` + name) })
	write()
	rows, err := e.owner.Query(ctx, `SELECT statement FROM `+name)
	if err != nil {
		t.Fatal(err)
	}
	seen, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return seen
}

// A repeated send changed nothing and leaves no event: it would keep who wrote
// in which room.
func TestRepeatedChatSendLeavesNoEvent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	body := map[string]any{"id": uuid.NewString(), "text": "Moin"}
	e.expect(t, 201, "POST", messagesPath(room), fx.Tokens["pdl"], body)
	before := len(e.actions(t, fx.ID))
	e.expect(t, 200, "POST", messagesPath(room), fx.Tokens["pdl"], body)
	if got := len(e.actions(t, fx.ID)); got != before {
		t.Errorf("the retry left %d events", got-before)
	}
}

func TestRepeatedChatDeletionLeavesNoEvent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.generalRoom(t, fx)
	path := messagesPath(room) + "/" + e.say(t, pdl, room, "Moin")
	e.expect(t, 200, "DELETE", path, pdl, nil)
	before := len(e.actions(t, fx.ID))
	e.expect(t, 200, "DELETE", path, pdl, nil)
	if got := len(e.actions(t, fx.ID)); got != before {
		t.Errorf("the repeat left %d events", got-before)
	}
}
