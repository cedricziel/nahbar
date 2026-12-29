package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (e *itEnv) employeeExport(t *testing.T, fx tenantFx) map[string][]byte {
	t.Helper()
	rec := e.send("GET", "/api/v1/employees/"+fx.EmployeeID+"/export", nil, withHeader("Authorization", "Bearer "+fx.Tokens["office"]))
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body)
	}
	return unzip(t, rec.Body.Bytes())
}

// Story: chat: Datenauskunft einer Mitarbeiterin
func TestEmployeeExportHoldsTheirChatMessagesAndNobodyElses(t *testing.T) {
	for name, off := range map[string]bool{"chat on": false, "chat off": true} {
		e := newEnv(t)
		fx := e.newTenant(t)
		pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
		room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
		e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{}})
		e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{e.chatUser(t, fx, "field")}})
		others := e.say(t, pdl, room, "Text der Pflegedienstleitung")
		text := "@pdl ich übernehme"
		own := uuid.NewString()
		e.expect(t, 201, "POST", messagesPath(room), field, map[string]any{"id": own, "text": text,
			"mentions": []any{e.mention(t, fx, "pdl", text, "@pdl")}})
		e.reply(t, field, room, others, "Meine Antwort")
		deleted := e.say(t, field, room, "Vertippt")
		e.expect(t, 200, "DELETE", messagesPath(room)+"/"+deleted, pdl, nil)
		e.react(t, field, room, others, "👀")
		if off {
			e.srv.cfg.ChatDisabled = true
		}

		raw := e.employeeExport(t, fx)["chat.json"]
		var chat struct {
			Messages []struct {
				Room, Text string
				At         time.Time
				Reply      bool
				DeletedAt  *time.Time
			}
			Reactions []struct{ Room, Emoji string }
			Notes     []struct{ Room, Event string }
		}
		if err := json.Unmarshal(raw, &chat); err != nil {
			t.Fatalf("%s: %v: %s", name, err, raw)
		}
		got := []string{}
		for _, m := range chat.Messages {
			got = append(got, fmt.Sprint(m.Room, "|", m.Text, "|", m.Reply, "|", m.DeletedAt != nil, "|", m.At.IsZero()))
		}
		want := []string{"Frühdienst|@pdl ich übernehme|false|false|false", "Frühdienst|Meine Antwort|true|false|false", "Frühdienst||false|true|false"}
		if !slices.Equal(got, want) {
			t.Errorf("%s: messages %q", name, got)
		}
		if len(chat.Reactions) != 1 || chat.Reactions[0].Emoji != "👀" || chat.Reactions[0].Room != "Frühdienst" {
			t.Errorf("%s: reactions %v", name, chat.Reactions)
		}
		if len(chat.Notes) != 2 || chat.Notes[0].Event != "members_removed" || chat.Notes[1].Event != "members_added" {
			t.Errorf("%s: notes %v", name, chat.Notes)
		}
		if strings.Contains(string(raw), "Pflegedienstleitung") {
			t.Errorf("%s: holds a message of someone else: %s", name, raw)
		}
	}
}

// Story: chat: Mitarbeiterin archiviert
func TestErasedEmployeeKeepsMessagesUnderAPseudonym(t *testing.T) {
	for name, c := range map[string]struct {
		evidence bool
		off      bool
	}{"archived": {evidence: true}, "deleted": {}, "archived with the chat off": {evidence: true, off: true}} {
		e := newEnv(t)
		fx := e.newTenant(t)
		pdl, field := fx.Tokens["pdl"], fx.Tokens["field"]
		room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
		e.say(t, field, room, "Ich komme später")
		e.mentionIn(t, fx, pdl, messagesPath(room), "field")
		e.history(t, field, room)
		e.exec(t, `INSERT INTO user_devices (tenant_id, user_id, key_hash, name, status)
			VALUES ($1,$2,'k','Erikas iPhone','approved')`, fx.ID, e.chatUser(t, fx, "field"))
		if c.evidence {
			e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, 0, -2), 60)
		}
		e.srv.cfg.ChatDisabled = c.off
		e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})
		e.srv.cfg.ChatDisabled = false

		entries := e.history(t, pdl, room)
		if got := texts(entries); !slices.Equal(got, []string{"Ich komme später", "@Gelöscht", "office hat Gelöscht entfernt"}) {
			t.Errorf("%s: history %q", name, got)
		}
		if author := entries[0]["author"].(map[string]any); author["name"] != "Gelöscht" {
			t.Errorf("%s: author %v", name, author)
		}
		if got := e.membership(t, pdl, room); !slices.Equal(got, []string{"pdl"}) {
			t.Errorf("%s: members %v", name, got)
		}
		if got := e.scalar(t, `SELECT concat((SELECT count(*) FROM user_devices WHERE tenant_id=$1 AND name ILIKE '%erika%'), ' ',
			(SELECT count(*) FROM entity_changes WHERE tenant_id=$1 AND entity='user_devices' AND concat(before, after) ILIKE '%erika%'))`, fx.ID); got != "0 0" {
			t.Errorf("%s: device names left %s", name, got)
		}
		if got := e.scalar(t, `SELECT count(*)::text FROM chat_read_states s JOIN users u ON u.id = s.user_id
			WHERE s.tenant_id=$1 AND u.name='Gelöscht'`, fx.ID); got != "0" {
			t.Errorf("%s: %s read states of the erased person", name, got)
		}
	}
}
