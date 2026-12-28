package api

import (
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
