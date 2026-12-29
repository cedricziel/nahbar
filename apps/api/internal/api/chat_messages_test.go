package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func messagesPath(room string) string { return chatRoomsPath + "/" + room + "/messages" }

// say writes a message and returns its id.
func (e *itEnv) say(t *testing.T, token, room, text string) string {
	t.Helper()
	id := uuid.NewString()
	e.expect(t, 201, "POST", messagesPath(room), token, map[string]any{"id": id, "text": text})
	return id
}

// history is the newest page of the room.
func (e *itEnv) history(t *testing.T, token, room string) []map[string]any {
	t.Helper()
	return items(t, e.expect(t, 200, "GET", messagesPath(room), token, nil))
}

func texts(entries []map[string]any) []string {
	out := []string{}
	for _, entry := range entries {
		out = append(out, entry["text"].(string))
	}
	return out
}

func (e *itEnv) generalRoom(t *testing.T, fx tenantFx) string {
	t.Helper()
	return e.scalar(t, `SELECT id::text FROM chat_rooms WHERE tenant_id=$1 AND general`, fx.ID)
}

func TestChatMessageIsSentAndListed(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	id := uuid.NewString()
	sent := e.expect(t, 201, "POST", messagesPath(room), fx.Tokens["field"], map[string]any{"id": id, "text": " Frau Meier ist gestürzt\n"})
	if sent["id"] != id || sent["at"] == nil || len(sent) != 2 {
		t.Errorf("the answer is %v, want id and time only", sent)
	}
	got := e.history(t, fx.Tokens["pdl"], room)
	if len(got) != 1 {
		t.Fatalf("history %v", got)
	}
	author := got[0]["author"].(map[string]any)
	if got[0]["id"] != id || got[0]["type"] != "message" || got[0]["text"] != " Frau Meier ist gestürzt\n" ||
		author["id"] != e.chatUser(t, fx, "field") || author["name"] != "field" {
		t.Errorf("entry %v", got[0])
	}
	if stored := e.scalar(t, `SELECT count(*)::text FROM idempotency_keys WHERE tenant_id=$1`, fx.ID); stored != "0" {
		t.Errorf("idempotency_keys holds %s rows", stored)
	}
}

func TestChatMessageTextIsChecked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	for name, text := range map[string]string{
		"blank": " \n ", "NUL": "a\x00b", "too long": strings.Repeat("ü", 4001),
	} {
		out := e.expect(t, 422, "POST", messagesPath(room), fx.Tokens["field"], map[string]any{"id": uuid.NewString(), "text": text})
		if out["fields"].(map[string]any)["text"] == nil {
			t.Errorf("%s: %v", name, out)
		}
	}
	e.say(t, fx.Tokens["field"], room, strings.Repeat("😊", 4000))
	e.expect(t, 422, "POST", messagesPath(room), fx.Tokens["field"], map[string]any{"text": "ohne Kennung"})
	e.expect(t, 422, "POST", messagesPath(room), fx.Tokens["field"], map[string]any{"id": "7", "text": "x"})
}

// Story: chat: Antwort auf das Senden geht verloren
func TestChatMessageIDMakesSendingSafeToRetry(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	room := e.generalRoom(t, fx)
	field := fx.Tokens["field"]
	second := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	body := map[string]any{"id": uuid.NewString(), "text": "einmal"}
	first := e.expect(t, 201, "POST", messagesPath(room), field, body)
	again := e.expect(t, 200, "POST", messagesPath(room), field, body)
	if again["id"] != first["id"] || again["at"] != first["at"] {
		t.Errorf("the retry answers %v, want %v", again, first)
	}
	if got := texts(e.history(t, field, room)); !slices.Equal(got, []string{"einmal"}) {
		t.Errorf("history %v", got)
	}
	// Someone else's id, one of another room, of a note and of another tenant
	// are refused alike.
	foreign := e.say(t, other.Tokens["field"], e.generalRoom(t, other), "fremd")
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+second, fx.Tokens["pdl"], map[string]any{"userIds": []string{}})
	note := e.scalar(t, `SELECT id::text FROM chat_messages WHERE room_id=$1 AND event IS NOT NULL`, second)
	for name, refused := range map[string]struct {
		room, token string
		id          any
	}{
		"someone else":   {room, fx.Tokens["pdl"], body["id"]},
		"another room":   {second, fx.Tokens["pdl"], body["id"]},
		"a note":         {second, fx.Tokens["pdl"], note},
		"another tenant": {room, field, foreign},
	} {
		out := e.expect(t, 422, "POST", messagesPath(refused.room), refused.token, map[string]any{"id": refused.id, "text": "neu"})
		if fmt.Sprint(out["fields"]) != "map[id:invalid]" || strings.Contains(fmt.Sprint(out), "fremd") {
			t.Errorf("%s: %v", name, out)
		}
	}
}

// Story: chat: Archivierter Raum
func TestArchivedChatRoomRefusesMessagesAndStaysReadable(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Alt", "field")
	body := map[string]any{"id": uuid.NewString(), "text": "vorher"}
	e.expect(t, 201, "POST", messagesPath(room), pdl, body)
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/archive", pdl, nil)

	out := e.expect(t, 409, "POST", messagesPath(room), fx.Tokens["field"], map[string]any{"id": uuid.NewString(), "text": "nachher"})
	if out["reason"] != "room_archived" {
		t.Errorf("refusal %v", out)
	}
	// A message that arrived before is confirmed, so the app stops retrying.
	e.expect(t, 200, "POST", messagesPath(room), pdl, body)
	if got := texts(e.history(t, fx.Tokens["field"], room)); !slices.Equal(got, []string{"vorher"}) {
		t.Errorf("history %v", got)
	}
}

// Story: chat: Verwalten ohne Mitgliedschaft
// Story: chat: Kunde ruft den Chat auf
// Story: chat: Anderer Mandant
func TestChatMessagesAreForMembersOnly(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	e.say(t, fx.Tokens["field"], room, "intern")
	outsider := e.addStaffLogin(t, fx, "aylin", "field")
	foreign := e.generalRoom(t, other)
	for name, c := range map[string]struct {
		room, token string
		status      int
	}{
		"manager outside": {room, fx.Tokens["office"], 403},
		"carer outside":   {room, outsider, 404},
		"client":          {room, fx.Tokens["client"], 403},
		"other tenant":    {foreign, fx.Tokens["pdl"], 404},
		"not an id":       {"x", fx.Tokens["pdl"], 404},
	} {
		for _, method := range []string{"GET", "POST"} {
			out := e.expect(t, c.status, method, messagesPath(c.room), c.token, map[string]any{"id": uuid.NewString(), "text": "x"})
			if strings.Contains(fmt.Sprint(out), "intern") {
				t.Errorf("%s reads %v", name, out)
			}
		}
	}
}

// Story: chat: Anderer Mandant
func TestChatMessageOfAnotherTenantIsAbsent(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	room := e.generalRoom(t, fx)
	foreign := e.say(t, other.Tokens["pdl"], e.generalRoom(t, other), "fremd")
	pdl := fx.Tokens["pdl"]
	e.expect(t, 404, "GET", repliesPath(room, foreign), pdl, nil)
	e.expect(t, 404, "POST", repliesPath(room, foreign), pdl, map[string]any{"id": uuid.NewString(), "text": "x"})
	e.expect(t, 404, "POST", messagesPath(room)+"/"+foreign+"/reactions", pdl, map[string]any{"emoji": "👍"})
	e.expect(t, 404, "DELETE", messagesPath(room)+"/"+foreign, pdl, nil)
	e.expect(t, 422, "POST", chatRoomsPath+"/"+room+"/read", pdl, map[string]any{"messageId": foreign})
}

// Story: chat: Eigene Rolle des Mandanten
func TestStaffWithOnlyAnOwnRoleWritesInTheChat(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	e.newRole(t, fx.Tokens["office"], "eigene", "chat.nutzen")
	thomas := e.holdOnly(t, fx.Tokens["office"], "field@"+fx.Slug+".test", "eigene")
	e.say(t, thomas, room, "Hallo")
	if got := texts(e.history(t, thomas, room)); !slices.Equal(got, []string{"Hallo"}) {
		t.Errorf("history %v", got)
	}
}

// The cheap member check of the message routes agrees with the computed
// membership for every kind of room.
func TestChatMessageAccessFollowsMembership(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	rooms := []string{
		e.generalRoom(t, fx),
		e.createRoom(t, pdl, map[string]any{"name": "Leitung", "kind": "rollen", "roleKeys": []string{"teamleitung"}}),
		e.privateRoom(t, fx, pdl, "Frühdienst", "field"),
	}
	for _, name := range []string{"office", "pdl", "teamlead", "field"} {
		list := e.rooms(t, fx.Tokens[name])
		for _, room := range rooms {
			member := false
			for _, got := range list {
				member = member || got["id"] == room && got["isMember"] == true
			}
			status, _ := e.call(t, "GET", messagesPath(room), fx.Tokens[name], nil)
			if (status == 200) != member {
				t.Errorf("%s reads room %s with %d, member %v", name, room, status, member)
			}
		}
	}
}

// Story: chat: Neue Mitarbeiterin ist sofort dabei
// Story: chat: Später hinzugefügt
func TestNewMembersSeeTheWholeChatHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	general := e.generalRoom(t, fx)
	early := e.privateRoom(t, fx, pdl, "Frühdienst")
	e.say(t, pdl, general, "Willkommen")
	e.say(t, pdl, early, "vor Aylin")

	aylin := e.addStaffLogin(t, fx, "aylin", "field")
	if got := texts(e.history(t, aylin, general)); !slices.Equal(got, []string{"Willkommen"}) {
		t.Errorf("Allgemein %v", got)
	}
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+early, pdl, map[string]any{"userIds": []string{e.chatUser(t, fx, "aylin")}})
	got := e.history(t, aylin, early)
	if want := []string{"vor Aylin", "pdl hat aylin hinzugefügt"}; !slices.Equal(texts(got), want) {
		t.Fatalf("Frühdienst %v, want %v", texts(got), want)
	}
	if note := got[1]; note["type"] != "note" || note["event"] != "members_added" {
		t.Errorf("note %v", note)
	}
}

// Story: chat: Raum für eine Rolle
func TestLosingTheRoleEndsReadingTheChatRoom(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.createRoom(t, fx.Tokens["pdl"], map[string]any{"name": "Leitung", "kind": "rollen", "roleKeys": []string{"teamleitung"}})
	e.say(t, fx.Tokens["teamlead"], room, "Leitungssache")
	nicole := e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "betreuungskraft")
	e.expect(t, 404, "GET", messagesPath(room), nicole, nil)
	e.expect(t, 404, "POST", messagesPath(room), nicole, map[string]any{"id": uuid.NewString(), "text": "noch da?"})
}

// Story: chat: Gesperrter Zugang
func TestBlockedLoginKeepsItsMessagesAndReadsNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	e.say(t, fx.Tokens["field"], room, "bis dann")
	e.expect(t, 200, "POST", "/api/v1/users/"+e.chatUser(t, fx, "field")+"/block", fx.Tokens["office"], nil)
	e.expect(t, 401, "GET", messagesPath(room), fx.Tokens["field"], nil)
	if got := texts(e.history(t, fx.Tokens["pdl"], room)); !slices.Equal(got, []string{"bis dann"}) {
		t.Errorf("history %v", got)
	}
}

func TestChatHistoryIsPaged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	pdl := fx.Tokens["pdl"]
	var ids []string
	for i := range 5 {
		ids = append(ids, e.say(t, pdl, room, fmt.Sprint(i)))
	}
	page := func(query string, want []string, older, newer bool) {
		t.Helper()
		out := e.expect(t, 200, "GET", messagesPath(room)+query, pdl, nil)
		if got := texts(items(t, out)); !slices.Equal(got, want) || out["hasOlder"] != older || out["hasNewer"] != newer {
			t.Errorf("%s: %v older %v newer %v, want %v %v %v", query, got, out["hasOlder"], out["hasNewer"], want, older, newer)
		}
	}
	page("", []string{"0", "1", "2", "3", "4"}, false, false)
	page("?limit=2", []string{"3", "4"}, true, false)
	page("?limit=2&before="+ids[3], []string{"1", "2"}, true, true)
	page("?limit=2&before="+ids[1], []string{"0"}, false, true)
	page("?limit=2&from=oldest", []string{"0", "1"}, false, true)
	page("?limit=2&after="+ids[1], []string{"2", "3"}, true, true)
	page("?after="+ids[4], []string{}, true, false)
	e.expect(t, 422, "GET", messagesPath(room)+"?before="+uuid.NewString(), pdl, nil)
	for _, query := range []string{"?before=x", "?limit=0", "?limit=201", "?from=middle", "?befor=" + ids[0],
		"?before=" + ids[1] + "&after=" + ids[2]} {
		e.expect(t, 400, "GET", messagesPath(room)+query, pdl, nil)
	}
}

func TestChatSendIsAnEventOfItsRoomWithoutText(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	id := e.say(t, fx.Tokens["pdl"], room, "Frau Meier ist gestürzt")
	if got := e.scalar(t, `SELECT action || ' ' || entity || ' ' || (after->>'roomId') || ' ' || (before IS NULL)::text
		FROM audit_log WHERE tenant_id=$1 AND entity_id=$2`, fx.ID, id); got != "create chat_message "+room+" true" {
		t.Errorf("event %q", got)
	}
	stored := e.scalar(t, `SELECT coalesce(string_agg(t, ' '), '') FROM (
		SELECT concat(before, after) AS t FROM audit_log WHERE tenant_id=$1
		UNION ALL SELECT concat(before, after) FROM entity_changes WHERE tenant_id=$1) x`, fx.ID)
	if strings.Contains(stored, "gestürzt") {
		t.Errorf("the protocols hold the text: %s", stored)
	}
}

func containsAny(s string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(s, part) })
}
