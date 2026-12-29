package api

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/retention"
)

// Story: chat: Keine Frist eingestellt
func TestChatRetentionIsSetByWhoeverSetsTheRetentionPeriods(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/tenant/retention/chat"
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["chatRetentionMonths"] != nil {
		t.Errorf("a new tenant keeps messages for %v months, want indefinitely", got["chatRetentionMonths"])
	}
	for _, months := range []any{0, -1, 361} {
		e.expect(t, 422, "PUT", path, office, map[string]any{"months": months})
	}
	e.expect(t, 400, "PUT", path, office, map[string]any{})
	e.expect(t, 403, "PUT", path, fx.Tokens["pdl"], map[string]any{"months": 12})

	if got := e.expect(t, 200, "PUT", path, office, map[string]any{"months": 12}); got["chatRetentionMonths"] != float64(12) {
		t.Errorf("saved %v", got["chatRetentionMonths"])
	}
	// The other periods keep theirs, and the form for them leaves this one.
	e.expect(t, 200, "PUT", "/api/v1/tenant/retention", office, map[string]int{"careRecordRetentionYears": 3, "billingRecordRetentionYears": 8})
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["chatRetentionMonths"] != float64(12) {
		t.Errorf("after saving the other periods: %v", got["chatRetentionMonths"])
	}
	if got := e.expect(t, 200, "PUT", path, office, map[string]any{"months": nil}); got["chatRetentionMonths"] != nil {
		t.Errorf("indefinitely again: %v", got["chatRetentionMonths"])
	}
	// The setting stays with the module off.
	e.expect(t, 200, "PUT", "/api/v1/modules/chat", office, map[string]any{"enabled": false})
	e.expect(t, 200, "PUT", path, office, map[string]any{"months": 6})
}

// A purged message leaves only its history, which must not tell outsiders more
// than the message did.
func TestPurgedChatMessagesStayHiddenFromOutsiders(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, pdl, field := fx.Tokens["office"], fx.Tokens["pdl"], fx.Tokens["field"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	message := e.say(t, field, room, "Frau Meier")
	reply := e.reply(t, pdl, room, message, "Ich komme")
	e.react(t, pdl, room, message, "👍")
	e.exec(t, `UPDATE chat_messages SET created_at = now() - interval '2 months' WHERE tenant_id=$1`, fx.ID)
	e.expect(t, 200, "PUT", "/api/v1/tenant/retention/chat", office, map[string]any{"months": 1})
	if n, err := retention.PurgeChat(context.Background(), e.app, time.Now()); err != nil || n < 2 {
		t.Fatal(n, err)
	}

	feed := func(token string) string { return fmt.Sprint(e.accessFeed(t, token, "?limit=200")) }
	changes := func(token string) string {
		return fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?limit=200", token, nil))
	}
	for _, id := range []string{message, reply} {
		if strings.Contains(feed(office), id) {
			t.Errorf("the access log names a purged message to an outsider")
		}
		if strings.Contains(changes(office), id) {
			t.Errorf("the change log names a purged message to an outsider")
		}
		if !strings.Contains(changes(pdl), id) {
			t.Errorf("a member of the room no longer sees the purge")
		}
	}
	// The log knows a reply by the message it was written under.
	if !strings.Contains(feed(pdl), message) {
		t.Errorf("a member of the room no longer sees who opened the message")
	}
}
