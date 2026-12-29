package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Story: chat: Pflegedienstleitung löscht eine Nachricht
func TestDeletedChatMessageLeavesOnlyItsTrace(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	field, pdl := fx.Tokens["field"], fx.Tokens["pdl"]
	visit := e.chatVisit(t, fx)
	id := uuid.NewString()
	text := "@pdl Frau Meier ist gestürzt"
	e.expect(t, 201, "POST", messagesPath(room), field, map[string]any{"id": id, "text": text, "visitId": visit,
		"mentions": []any{e.mention(t, fx, "pdl", text, "@pdl")}})
	e.react(t, field, room, id, "👀")
	e.reply(t, pdl, room, id, "Ich rufe an")

	deleted := e.expect(t, 200, "DELETE", messagesPath(room)+"/"+id, pdl, nil)
	listed := e.history(t, field, room)[0]
	for where, got := range map[string]map[string]any{"the answer": deleted, "the history": listed} {
		deletion := got["deletion"].(map[string]any)
		if got["text"] != "" || got["mentions"] != nil || got["visit"] != nil || got["reactions"] != nil ||
			got["author"].(map[string]any)["name"] != "field" || deletion["by"].(map[string]any)["name"] != "pdl" || deletion["at"] == nil {
			t.Errorf("%s: %v", where, got)
		}
	}
	if listed["replies"].(map[string]any)["count"] != float64(1) {
		t.Errorf("replies %v", listed["replies"])
	}
	left := e.scalar(t, `SELECT concat(body, mentions, mention_at, visit_id, visit_start, visit_end, visit_service,
		(SELECT count(*) FROM chat_reactions WHERE message_id = m.id)) FROM chat_messages m WHERE id=$1`, id)
	if left != "{}{}0" {
		t.Errorf("stored content %q", left)
	}
	// Deleting again changes nothing.
	again := e.expect(t, 200, "DELETE", messagesPath(room)+"/"+id, fx.Tokens["office"], nil)
	if fmt.Sprint(again["deletion"]) != fmt.Sprint(deleted["deletion"]) {
		t.Errorf("second deletion %v", again["deletion"])
	}
	if got := e.scalar(t, `SELECT string_agg(action || ' ' || (after->>'roomId'), ', ' ORDER BY seq) FROM audit_log
		WHERE tenant_id=$1 AND entity_id=$2`, fx.ID, id); got != "create "+room+", delete "+room {
		t.Errorf("events %q", got)
	}
	// A retry of the send does not bring the content back.
	e.expect(t, 200, "POST", messagesPath(room), field, map[string]any{"id": id, "text": text})
	e.expect(t, 409, "POST", messagesPath(room)+"/"+id+"/reactions", field, map[string]any{"emoji": "👍"})
}

// Story: chat: Eigene Nachricht ohne Berechtigung
func TestDeletingAChatMessageTakesTheRightAndMembership(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	general := e.generalRoom(t, fx)
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	own := e.say(t, fx.Tokens["field"], general, "mein Text")
	private := e.say(t, pdl, room, "privat")
	for _, token := range []string{fx.Tokens["field"], fx.Tokens["teamlead"]} {
		e.expect(t, 403, "DELETE", messagesPath(general)+"/"+own, token, nil)
	}
	verwaltung := e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "verwaltung")
	e.expect(t, 403, "DELETE", messagesPath(general)+"/"+own, verwaltung, nil)
	// The right opens no room.
	e.expect(t, 403, "DELETE", messagesPath(room)+"/"+private, fx.Tokens["office"], nil)
	// Nor does a message answer under another room, or a note at all.
	e.expect(t, 404, "DELETE", messagesPath(general)+"/"+private, pdl, nil)
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{}})
	note := e.scalar(t, `SELECT id::text FROM chat_messages WHERE room_id=$1 AND event IS NOT NULL`, room)
	e.expect(t, 404, "DELETE", messagesPath(room)+"/"+note, pdl, nil)
	// An archived room keeps deletion.
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/archive", pdl, nil)
	e.expect(t, 200, "DELETE", messagesPath(room)+"/"+private, pdl, nil)
}

func TestSendWithAnIdempotencyKeyStoresNoText(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	body := fmt.Sprintf(`{"id":%q,"text":"Frau Meier ist gestürzt"}`, uuid.NewString())
	for _, want := range []int{http.StatusCreated, http.StatusOK} {
		rec := e.send("POST", messagesPath(room), strings.NewReader(body),
			withHeader("Authorization", "Bearer "+fx.Tokens["pdl"]), withHeader("Idempotency-Key", "send-1"))
		if rec.Code != want || strings.Contains(rec.Body.String(), "gestürzt") {
			t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body)
		}
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM idempotency_keys WHERE tenant_id=$1 AND response::text LIKE '%gestürzt%'`, fx.ID); got != "0" {
		t.Errorf("%s stored answers hold the text", got)
	}
}
