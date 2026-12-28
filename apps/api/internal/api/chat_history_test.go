package api

import (
	"fmt"
	"strings"
	"testing"
)

// No endpoint writes messages yet, so the message and its deletion go straight
// into the table, shaped as the deletion rule demands.
//
// Story: chat: Gelöschter Text im Änderungsprotokoll
func TestDeletedChatTextIsNotInTheChangeLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	room := e.scalar(t, `SELECT id::text FROM chat_rooms WHERE tenant_id=$1 AND general`, fx.ID)
	message := e.scalar(t, `INSERT INTO chat_messages (tenant_id, room_id, body) VALUES ($1,$2,'Frau Meier ist gestürzt')
		RETURNING id::text`, fx.ID, room)
	e.exec(t, `UPDATE chat_messages SET body='', deleted_at=now() WHERE id=$1`, message)

	history := e.expect(t, 200, "GET", "/api/v1/history/chat_message/"+message, office, nil)
	versions := history["versions"].([]any)
	if len(versions) != 2 || versions[0].(map[string]any)["op"] != "update" {
		t.Fatalf("versions %v, want the creation and the deletion", versions)
	}
	for _, path := range []string{"/api/v1/history/chat_message/" + message + "/1",
		"/api/v1/history/chat_message/" + message + "/2", "/api/v1/changes?entity=chat_message"} {
		if got := fmt.Sprint(e.expect(t, 200, "GET", path, office, nil)); strings.Contains(got, "gestürzt") {
			t.Errorf("%s holds the deleted text: %s", path, got)
		}
	}
}
