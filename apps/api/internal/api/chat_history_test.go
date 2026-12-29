package api

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

// Story: chat: Gelöschter Text im Änderungsprotokoll
func TestDeletedChatTextIsNotInTheChangeLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	room := e.generalRoom(t, fx)
	message := e.say(t, fx.Tokens["field"], room, "Frau Meier ist gestürzt")
	e.expect(t, 200, "DELETE", messagesPath(room)+"/"+message, fx.Tokens["pdl"], nil)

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

// What the endpoints leave in the change log shows someone outside the room the
// deletion only.
func TestChangeLogShowsOutsidersOnlyTheDeletionOfAMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl, office := fx.Tokens["pdl"], fx.Tokens["office"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	message := e.say(t, fx.Tokens["field"], room, "intern")
	e.react(t, pdl, room, message, "👍")
	e.reply(t, pdl, room, message, "auch intern")
	if got := e.chatEntries(t, office, "&entity=chat_message"); len(got) != 0 {
		t.Errorf("before the deletion an outsider sees %v", got)
	}
	e.expect(t, 200, "DELETE", messagesPath(room)+"/"+message, pdl, nil)
	all := e.chatEntries(t, office, "")
	got := chatKinds(all)
	if got["chat_message delete"] != 1 || got["chat_message update"] != 1 || got["chat_message create"] != 0 {
		t.Errorf("an outsider's feed lists %v", got)
	}
	if containsAny(fmt.Sprint(all), "intern", e.chatUser(t, fx, "field")) {
		t.Errorf("the feed tells an outsider %v", all)
	}
}

// chatLog is the change log of a room of selected people that the Admin
// ("office") does not belong to, written as the endpoints will write it.
type chatLog struct {
	room, member, message, deleted, selected string
}

const chatPurpose = "Abmahnung vorbereiten"

func (e *itEnv) writeChatLog(t *testing.T, fx tenantFx) chatLog {
	t.Helper()
	ctx := context.Background()
	pdl := e.userID(t, "pdl@"+fx.Slug+".test")
	log := chatLog{selected: e.userID(t, "field@"+fx.Slug+".test")}
	// One transaction, so the events carry the changes of their request.
	write := func(statements func(exec func(sql string, args ...any), scan func(sql string, args ...any) string)) {
		t.Helper()
		tx, err := e.owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := db.WithActor(ctx, tx, db.Actor{TenantID: fx.ID, Channel: "app", UserID: pdl}); err != nil {
			t.Fatal(err)
		}
		statements(func(sql string, args ...any) {
			t.Helper()
			if _, err := tx.Exec(ctx, sql, args...); err != nil {
				t.Fatalf("%v\n%s", err, sql)
			}
		}, func(sql string, args ...any) (v string) {
			t.Helper()
			if err := tx.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
				t.Fatalf("%v\n%s", err, sql)
			}
			return v
		})
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	const event = `INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, after)
		VALUES ($1,$2,$3,$4,$5, jsonb_build_object('name','Personalfragen','kind','personen','purpose',$6::text,
			'roleKeys', jsonb_build_array('teamleitung'), 'userIds', jsonb_build_array($7::text), 'roomId', $8::text))`
	const update = `INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, before, after)
		VALUES ($1,$2,'update','chat_room',$3, jsonb_build_object('name',$4::text,'kind','personen','purpose',''),
			jsonb_build_object('name',$5::text,'kind','personen','purpose',$6::text))`
	write(func(exec func(string, ...any), scan func(string, ...any) string) {
		log.room = scan(`INSERT INTO chat_rooms (tenant_id, name, purpose, kind, role_keys)
			VALUES ($1,'Personalfragen',$2,'personen','{teamleitung}') RETURNING id::text`, fx.ID, chatPurpose)
		log.member = scan(`INSERT INTO chat_room_members (tenant_id, room_id, user_id) VALUES ($1,$2,$3) RETURNING id::text`,
			fx.ID, log.room, log.selected)
		exec(`INSERT INTO chat_room_members (tenant_id, room_id, user_id) VALUES ($1,$2,$3)`, fx.ID, log.room, pdl)
		exec(event, fx.ID, pdl, "create", "chat_room", log.room, chatPurpose, log.selected, log.room)
		// What a chat route leaves that names no action, muting a room for one.
		exec(`INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, after)
			VALUES ($1,$2,'chat.nutzen','chat',$3,'{"method":"PUT","route":"/api/v1/chat/rooms/{id}/mute"}')`,
			fx.ID, log.selected, log.room)
		// Someone who opened the room's members.
		exec(`INSERT INTO access_log (tenant_id, user_id, channel, method, route, entity_ids, status, duration_ms)
			VALUES ($1,$2,'app','GET','/api/v1/chat/rooms/{id}/members',ARRAY[$3::uuid],200,1)`, fx.ID, log.selected, log.room)
	})
	write(func(exec func(string, ...any), scan func(string, ...any) string) {
		exec(`UPDATE chat_rooms SET purpose=$2, name='Personal' WHERE id=$1`, log.room, chatPurpose+" bis Freitag")
		const message = `INSERT INTO chat_messages (tenant_id, room_id, author_id, body) VALUES ($1,$2,$3,'x') RETURNING id::text`
		log.message = scan(message, fx.ID, log.room, log.selected)
		log.deleted = scan(message, fx.ID, log.room, log.selected)
		exec(event, fx.ID, pdl, "create", "chat_message", log.message, chatPurpose, log.selected, log.room)
		exec(update, fx.ID, pdl, log.room, "Personalfragen", "Personal", chatPurpose)
	})
	write(func(exec func(string, ...any), _ func(string, ...any) string) {
		exec(`UPDATE chat_messages SET body='', deleted_at=now(), deleted_by=$2 WHERE id=$1`, log.deleted, pdl)
		exec(event, fx.ID, pdl, "delete", "chat_message", log.deleted, chatPurpose, log.selected, log.room)
	})
	// Changes that leave name, kind and archive state: of the purpose, and of
	// the roles as the deletion of a role makes it.
	write(func(exec func(string, ...any), _ func(string, ...any) string) {
		exec(`UPDATE chat_rooms SET purpose=$2 WHERE id=$1`, log.room, chatPurpose+" bis Montag")
		exec(update, fx.ID, pdl, log.room, "Personal", "Personal", chatPurpose)
	})
	write(func(exec func(string, ...any), _ func(string, ...any) string) {
		exec(`UPDATE chat_rooms SET role_keys='{}' WHERE id=$1`, log.room)
		exec(`INSERT INTO audit_log (tenant_id, user_id, action, entity) VALUES ($1,$2,'delete','role')`, fx.ID, pdl)
	})
	return log
}

// chatEntries are the chat entries of the whole feed: events, data changes and
// the changes grouped under events.
func (e *itEnv) chatEntries(t *testing.T, token, query string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, entry := range items(t, e.expect(t, 200, "GET", "/api/v1/changes?limit=200"+query, token, nil)) {
		grouped, _ := entry["changes"].([]any)
		if entry["kind"] == "event" && entry["changesTotal"] != float64(len(grouped)) {
			t.Errorf("event %v counts %v changes and shows %d", entry["action"], entry["changesTotal"], len(grouped))
		}
		for _, change := range grouped {
			if c := change.(map[string]any); strings.HasPrefix(c["entity"].(string), "chat_") {
				out = append(out, c)
			}
		}
		if strings.HasPrefix(entry["entity"].(string), "chat") {
			delete(entry, "changes")
			out = append(out, entry)
		}
	}
	return out
}

// chatKinds counts entries as "kind entity op-or-action".
func chatKinds(entries []map[string]any) map[string]int {
	out := map[string]int{}
	for _, entry := range entries {
		what := entry["op"]
		if entry["kind"] == "event" {
			what = entry["action"]
		}
		out[fmt.Sprintf("%v %v", entry["entity"], what)]++
	}
	return out
}

// expectChatLogOfOutsider asserts that token learns no more about the room than
// the room list tells: nothing of its purpose, roles, people or messages.
func (e *itEnv) expectChatLogOfOutsider(t *testing.T, fx tenantFx, token string, log chatLog) {
	t.Helper()
	secrets := func(where string, got any) {
		t.Helper()
		for _, secret := range []string{chatPurpose, "teamleitung", log.selected, log.message, log.member} {
			if strings.Contains(fmt.Sprint(got), secret) {
				t.Errorf("%s holds %q: %v", where, secret, got)
			}
		}
	}
	all := e.chatEntries(t, token, "")
	secrets("the feed", all)
	// The rooms, "Allgemein" among them, their event, the renaming as event and
	// change, and of the messages only the deletion.
	want := map[string]int{"chat_room create": 3, "chat_room update": 2, "chat_message update": 1, "chat_message delete": 1}
	if got := chatKinds(all); !maps.Equal(got, want) {
		t.Errorf("the feed lists %v, want %v", got, want)
	}
	for _, query := range []string{"&entity=chat_room_member", "&entityId=" + log.member, "&entityId=" + log.message} {
		if got := e.chatEntries(t, token, query); len(got) != 0 {
			t.Errorf("the feed filtered by %s lists %v", query, got)
		}
	}

	room := "/api/v1/history/chat_room/" + log.room
	history := e.expect(t, 200, "GET", room, token, nil)
	secrets("the room's history", history)
	if got := history["viewedBy"].([]any); len(got) != 0 {
		t.Errorf("the room's history names who opened it: %v", got)
	}
	for _, v := range history["versions"].([]any) {
		for _, field := range strs(v.(map[string]any)["changedFields"]) {
			if !slices.Contains(chatRoomFields, field) {
				t.Errorf("the room's history names the field %s", field)
			}
		}
	}
	for _, path := range []string{room + "/1", room + "/2", room + "/1?compare=2"} {
		secrets(path, e.expect(t, 200, "GET", path, token, nil))
	}
	state := e.expect(t, 200, "GET", room+"/2", token, nil)["state"].(map[string]any)
	if got := slices.Sorted(maps.Keys(state)); !slices.Equal(got, []string{"archived_at", "id", "kind", "name"}) || state["name"] != "Personal" {
		t.Errorf("the room's state is %v, want name, kind and archive state", state)
	}

	// The versions that changed neither name, kind nor archive state.
	for _, path := range []string{room + "/3", room + "/4", room + "/2?compare=3"} {
		e.expect(t, 404, "GET", path, token, nil)
	}

	for _, path := range []string{"chat_room_member/" + log.member, "chat_room_member/" + log.member + "/1",
		"chat_message/" + log.message, "chat_message/" + log.message + "/1",
		"chat_message/" + log.deleted + "/1", "chat_message/" + log.deleted + "/1?compare=2"} {
		e.expect(t, 404, "GET", "/api/v1/history/"+path, token, nil)
	}
	deletion := e.expect(t, 200, "GET", "/api/v1/history/chat_message/"+log.deleted+"/2", token, nil)
	secrets("the deletion", deletion)
	state = deletion["state"].(map[string]any)
	if got := slices.Sorted(maps.Keys(state)); !slices.Equal(got, []string{"deleted_at", "deleted_by", "id", "room_id"}) ||
		state["room_id"] != log.room || deletion["actorName"] != "pdl" || deletion["previousState"].(map[string]any)["author_id"] != nil {
		t.Errorf("the deletion shows %v, want room, who and when", deletion)
	}

	for name, args := range map[string]map[string]any{
		"list_changes":   {"entity": "chat_room", "limit": 50},
		"entity_history": {"entity": "chat_room", "entityId": log.room},
		"entity_version": {"entity": "chat_room", "entityId": log.room, "version": 1},
	} {
		got, isErr := e.callTool(t, token, name, args)
		if isErr {
			t.Errorf("%s failed: %v", name, got)
		}
		secrets(name, got)
	}
	if got, isErr := e.callTool(t, token, "entity_history", map[string]any{"entity": "chat_room_member", "entityId": log.member}); !isErr {
		t.Errorf("entity_history shows the member: %v", got)
	}
}

// Story: chat: Änderungsprotokoll ohne Mitgliedschaft
func TestChangeLogShowsOutsidersNoMoreThanTheRoomList(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	log := e.writeChatLog(t, fx)
	e.expectChatLogOfOutsider(t, fx, fx.Tokens["office"], log)
}

func TestChangeLogShowsMembersTheirRooms(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	log := e.writeChatLog(t, fx)
	pdl := fx.Tokens["pdl"]

	version := e.expect(t, 200, "GET", "/api/v1/history/chat_room/"+log.room+"/1", pdl, nil)
	if state := version["state"].(map[string]any); state["purpose"] != chatPurpose {
		t.Errorf("a member reads the state %v", state)
	}
	e.expect(t, 200, "GET", "/api/v1/history/chat_room_member/"+log.member+"/1", pdl, nil)
	// Who opened a room and who muted it serves no member either.
	history := e.expect(t, 200, "GET", "/api/v1/history/chat_room/"+log.room, pdl, nil)
	if got := history["viewedBy"].([]any); len(got) != 0 {
		t.Errorf("the room's history names who opened it: %v", got)
	}
	if got := e.chatEntries(t, pdl, "&entityId="+log.room); slices.ContainsFunc(got, func(c map[string]any) bool { return c["entity"] == "chat" }) {
		t.Errorf("the feed lists the mute of another member: %v", got)
	}
	e.expect(t, 200, "GET", "/api/v1/history/chat_message/"+log.message+"/1", pdl, nil)
	// Two events, and the changes of name, purpose and roles.
	if got := chatKinds(e.chatEntries(t, pdl, "&entityId="+log.room))["chat_room update"]; got != 5 {
		t.Errorf("a member's feed lists %d updates of the room, want 5", got)
	}
	got := chatKinds(e.chatEntries(t, pdl, "&entity=chat_message"))
	// A matching event shows all changes of its request.
	maps.DeleteFunc(got, func(kind string, _ int) bool { return !strings.HasPrefix(kind, "chat_message ") })
	if want := map[string]int{"chat_message create": 3, "chat_message update": 1, "chat_message delete": 1}; !maps.Equal(got, want) {
		t.Errorf("a member's feed lists %v, want %v", got, want)
	}
}

// While the chat is off nobody opens a room, so nobody is a member of one.
func TestChangeLogHidesRoomsWhileTheChatIsOff(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	log := e.writeChatLog(t, fx)
	withheld := newEnvWith(t, func(c *config.Config) { c.ChatDisabled = true })
	withheld.expect(t, 404, "GET", "/api/v1/history/chat_room_member/"+log.member, fx.Tokens["pdl"], nil)
	withheld.expectChatLogOfOutsider(t, fx, fx.Tokens["pdl"], log)

	e.exec(t, `UPDATE tenants SET disabled_modules = array_append(disabled_modules, 'chat') WHERE id=$1`, fx.ID)
	e.expectChatLogOfOutsider(t, fx, fx.Tokens["pdl"], log)
}
