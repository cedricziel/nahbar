package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// chatAccess is what the access log shows the token of the chat requests.
func (e *itEnv) chatAccess(t *testing.T, token, query string) string {
	t.Helper()
	var out []string
	for _, entry := range items(t, e.accessFeed(t, token, "?limit=200"+query)) {
		if strings.HasPrefix(entry["route"].(string), "/api/v1/chat/") {
			out = append(out, fmt.Sprint(entry["route"], entry["entityIds"]))
		}
	}
	return strings.Join(out, "\n")
}

// Story: chat: Zugriffsprotokoll ohne Mitgliedschaft
//
// Who opened a room or wrote in it would show who belongs to it and what they
// read, so the access log names the ids to members only.
func TestAccessLogNamesChatRoomsToTheirMembersOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl, office, field := fx.Tokens["pdl"], fx.Tokens["office"], fx.Tokens["field"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	general := e.generalRoom(t, fx)
	message := e.say(t, field, room, "intern")
	e.history(t, field, room)
	e.react(t, field, room, message, "👍")
	e.history(t, field, general)
	e.expect(t, 200, "GET", "/api/v1/history/chat_room/"+room, pdl, nil)

	for name, query := range map[string]string{"all": "", "by user": "&userId=" + e.chatUser(t, fx, "field")} {
		got := e.chatAccess(t, office, query)
		if containsAny(got, room, message) || !strings.Contains(got, general) || !strings.Contains(got, "/messages/{messageId}/reactions[]") {
			t.Errorf("%s, outside the room:\n%s", name, got)
		}
		if got := e.chatAccess(t, pdl, query); !strings.Contains(got, room) || !strings.Contains(got, message) {
			t.Errorf("%s, a member:\n%s", name, got)
		}
	}
	for _, id := range []string{room, message} {
		if got := e.chatAccess(t, office, "&entityId="+id); got != "" {
			t.Errorf("filtering by a hidden id lists\n%s", got)
		}
		if got := e.chatAccess(t, pdl, "&entityId="+id); got == "" {
			t.Error("a member finds nothing")
		}
	}
	// The lookup of the room's history hides the room as well.
	all := e.expect(t, 200, "GET", "/api/v1/access?limit=200", office, nil)
	if strings.Contains(fmt.Sprint(all), room) {
		t.Errorf("the access log holds the room: %v", all)
	}
	tool, isErr := e.callTool(t, office, "list_access", map[string]any{"limit": 200})
	if isErr || containsAny(fmt.Sprint(tool), room, message) {
		t.Errorf("list_access, outside the room: %v", tool)
	}
	tool, isErr = e.callTool(t, office, "list_access", map[string]any{"entityId": room})
	if isErr || containsAny(fmt.Sprint(tool), "messages") {
		t.Errorf("list_access by room: %v", tool)
	}

	// While the chat is off nobody belongs to a room.
	off := newEnvWith(t, func(c *config.Config) { c.ChatDisabled = true })
	got := off.chatAccess(t, pdl, "")
	if containsAny(got, room, message, general) {
		t.Errorf("with the chat off:\n%s", got)
	}
}

// The sender chooses the id of a message. One named like another record must
// neither take that record out of the access log nor add to who viewed it.
func TestAChatMessageCannotHideARecordFromTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl, office := fx.Tokens["pdl"], fx.Tokens["office"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	service := e.scalar(t, `SELECT id::text FROM service_types WHERE tenant_id = $1 LIMIT 1`, fx.ID)
	e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, pdl, nil)
	e.expect(t, 200, "GET", "/api/v1/history/client/"+fx.ClientID, pdl, nil)
	for _, id := range []string{fx.ClientID, fx.EmployeeID, service} {
		// An id of a tracked record, or of one older than the history.
		out := e.send("POST", messagesPath(room), strings.NewReader(`{"id":"`+id+`","text":"Moin"}`), withHeader("Authorization", "Bearer "+pdl))
		if id != service && out.Code != 422 {
			t.Errorf("a message named like a record: %d %s", out.Code, out.Body)
		}
		// One that got in all the same hides nothing.
		e.exec(t, `INSERT INTO chat_messages (id, tenant_id, room_id, author_id, body)
			VALUES ($1,$2,$3,$4,'x') ON CONFLICT (id) DO NOTHING`, id, fx.ID, room, e.chatUser(t, fx, "pdl"))
		e.expect(t, 200, "GET", repliesPath(room, id), pdl, nil)
	}
	e.expect(t, 200, "GET", "/api/v1/history/service_type/"+service, pdl, nil)

	for _, id := range []string{fx.ClientID, service} {
		all := fmt.Sprint(e.accessFeed(t, office, "?limit=200&entityId="+id))
		if !strings.Contains(all, "/api/v1/history/{entity}/{id}") || !strings.Contains(all, id) {
			t.Errorf("outside the room, by %s: %v", id, all)
		}
	}
	tool, isErr := e.callTool(t, office, "list_access", map[string]any{"entityId": fx.ClientID})
	if isErr || !strings.Contains(fmt.Sprint(tool), "/api/v1/clients/{id}") {
		t.Errorf("list_access by client: %v", tool)
	}
	// Opening a thread is no view of the record the message is named like.
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	history := e.expect(t, 200, "GET", "/api/v1/history/client/"+fx.ClientID, office, nil)
	viewers := history["viewedBy"].([]any)
	if len(viewers) != 1 || viewers[0].(map[string]any)["count"] != float64(1) {
		t.Errorf("viewed by %v, want pdl once", viewers)
	}
}
