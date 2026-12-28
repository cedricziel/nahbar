package api

import (
	"slices"
	"strings"
	"testing"
)

const chatRoomsPath = "/api/v1/chat/rooms"

// chatUser is the id of the tenant's login of that name.
func (e *itEnv) chatUser(t *testing.T, fx tenantFx, name string) string {
	t.Helper()
	return e.userID(t, name+"@"+fx.Slug+".test")
}

// addStaffLogin adds another staff login named name and signs it in.
func (e *itEnv) addStaffLogin(t *testing.T, fx tenantFx, name, role string) string {
	t.Helper()
	email := name + "@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1,$2,$3,$4,$5)`,
		fx.ID, email, e.hash, name, role)
	return e.token(t, email)
}

// rooms is the room list of token by room name.
func (e *itEnv) rooms(t *testing.T, token string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, room := range items(t, e.expect(t, 200, "GET", chatRoomsPath, token, nil)) {
		out[room["name"].(string)] = room
	}
	return out
}

func (e *itEnv) createRoom(t *testing.T, token string, body map[string]any) string {
	t.Helper()
	return e.expect(t, 201, "POST", chatRoomsPath, token, body)["id"].(string)
}

// privateRoom creates a room of the selected people, named by their logins.
func (e *itEnv) privateRoom(t *testing.T, fx tenantFx, token, name string, people ...string) string {
	t.Helper()
	ids := []string{}
	for _, p := range people {
		ids = append(ids, e.chatUser(t, fx, p))
	}
	return e.createRoom(t, token, map[string]any{"name": name, "kind": "personen", "userIds": ids})
}

// memberNames lists the members of the room who can take part.
func (e *itEnv) memberNames(t *testing.T, token, room string) []string {
	t.Helper()
	return slices.DeleteFunc(e.membership(t, token, room), func(name string) bool { return strings.HasSuffix(name, " (inactive)") })
}

// Story: chat: Raum mit ausgewählten Personen
func TestChatRoomOfSelectedPeople(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	outsider := e.addStaffLogin(t, fx, "aylin", "field")
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field", "teamlead")

	for _, member := range []string{"pdl", "field", "teamlead"} {
		got := e.rooms(t, fx.Tokens[member])["Frühdienst"]
		if got == nil || got["isMember"] != true || got["memberCount"] != float64(3) {
			t.Errorf("%s sees %v, want a room of three they belong to", member, got)
		}
	}
	if got := e.memberNames(t, fx.Tokens["field"], room); !slices.Equal(got, []string{"field", "pdl", "teamlead"}) {
		t.Errorf("members %v", got)
	}
	if got := e.rooms(t, outsider)["Frühdienst"]; got != nil {
		t.Errorf("a care worker outside sees %v", got)
	}
	e.expect(t, 404, "GET", chatRoomsPath+"/"+room+"/members", outsider, nil)
	e.expect(t, 404, "PUT", chatRoomsPath+"/"+room+"/mute", outsider, map[string]any{"muted": true})
}

// Story: chat: Neue Mitarbeiterin und ausgewählte Personen
func TestNewStaffIsNotInARoomOfSelectedPeople(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	newcomer := e.addStaffLogin(t, fx, "petra", "field")

	if got := e.rooms(t, newcomer); got["Frühdienst"] != nil || got["Allgemein"] == nil {
		t.Errorf("a new care worker sees %v, want Allgemein only", got)
	}
}

func TestEveryNewStaffLoginIsInTheRoomForEveryone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	before := e.rooms(t, fx.Tokens["office"])["Allgemein"]
	newcomer := e.addStaffLogin(t, fx, "petra", "field")
	got := e.rooms(t, newcomer)["Allgemein"]
	if got == nil || got["general"] != true || got["isMember"] != true {
		t.Fatalf("new staff sees %v", got)
	}
	// office, pdl, teamlead and field, then petra; never the client.
	if before["memberCount"] != float64(4) || got["memberCount"] != float64(5) {
		t.Errorf("member count %v then %v, want 4 then 5", before["memberCount"], got["memberCount"])
	}
}

func TestChatRoomForARoleFollowsTheRole(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.createRoom(t, fx.Tokens["pdl"], map[string]any{"name": "Leitung", "kind": "rollen", "roleKeys": []string{"teamleitung"}})
	nicole := fx.Tokens["teamlead"]
	if got := e.memberNames(t, nicole, room); !slices.Equal(got, []string{"teamlead"}) {
		t.Errorf("members %v, want the holder of the role only", got)
	}
	if got := e.rooms(t, fx.Tokens["pdl"])["Leitung"]; got["isMember"] != false {
		t.Errorf("the creator without the role sees %v, want no membership", got)
	}

	nicole = e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "betreuungskraft")
	if got := e.rooms(t, nicole)["Leitung"]; got != nil {
		t.Errorf("after losing the role the list still has %v", got)
	}
	e.expect(t, 404, "GET", chatRoomsPath+"/"+room+"/members", nicole, nil)
}

func TestBlockedAndLeftStaffAreNoChatMembers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field", "teamlead")
	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, e.chatUser(t, fx, "teamlead"))
	e.exec(t, `UPDATE employees SET start_date='2020-01-01', exit_date=current_date - 1 WHERE id=$1`, fx.EmployeeID)
	if got := e.memberNames(t, fx.Tokens["pdl"], room); !slices.Equal(got, []string{"pdl"}) {
		t.Errorf("members %v, want the blocked and the left login gone", got)
	}
	if got := e.rooms(t, fx.Tokens["pdl"])["Allgemein"]["memberCount"]; got != float64(2) {
		t.Errorf("Allgemein counts %v, want office and pdl", got)
	}
}

// Room membership reads the grants in SQL. This pins it to what the permission
// gate of the API lets through.
func TestChatMembershipAgreesWithThePermissions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "mit", "chat.nutzen")
	e.newRole(t, office, "ohne", "feiertage.lesen")
	tokens := map[string]string{}
	for _, name := range []string{"office", "pdl", "teamlead", "field"} {
		tokens[name] = fx.Tokens[name]
	}
	for _, role := range []string{"mit", "ohne"} {
		e.addStaffLogin(t, fx, role, "field")
		tokens[role] = e.holdOnly(t, office, role+"@"+fx.Slug+".test", role)
	}
	members := e.memberNames(t, office, e.rooms(t, office)["Allgemein"]["id"].(string))
	for name, token := range tokens {
		status, _ := e.call(t, "GET", chatRoomsPath, token, nil)
		if allowed := status == 200; allowed != slices.Contains(members, name) {
			t.Errorf("%s: the API answers %d, members are %v", name, status, members)
		}
	}
}

// Story: chat: Kunde ruft den Chat auf
func TestClientLoginIsRefusedByTheChat(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	client := fx.Tokens["client"]
	for _, r := range []struct{ method, path string }{
		{"GET", ""}, {"POST", ""}, {"PUT", "/" + room + "/mute"}, {"GET", "/" + room + "/members"},
	} {
		e.expect(t, 403, r.method, chatRoomsPath+r.path, client, map[string]any{})
	}
	e.expect(t, 403, "GET", "/api/v1/chat/candidates", client, nil)
	// Nor can a client be chosen.
	e.expect(t, 422, "POST", chatRoomsPath, fx.Tokens["pdl"], map[string]any{
		"name": "Mit Kundschaft", "kind": "personen", "userIds": []string{e.chatUser(t, fx, "client")}})
}

// Story: chat: Anderer Mandant
func TestChatRoomsOfAnotherTenantAreAbsent(t *testing.T) {
	e := newEnv(t)
	own, other := e.newTenant(t), e.newTenant(t)
	foreign := e.privateRoom(t, other, other.Tokens["pdl"], "Fremd", "field")
	pdl := own.Tokens["pdl"]
	e.expect(t, 404, "PUT", chatRoomsPath+"/"+foreign+"/mute", pdl, map[string]any{"muted": true})
	e.expect(t, 404, "GET", chatRoomsPath+"/"+foreign+"/members", pdl, nil)
	e.expect(t, 404, "GET", chatRoomsPath+"/not-a-room/members", pdl, nil)
	if got := e.rooms(t, pdl)["Fremd"]; got != nil {
		t.Errorf("the list shows the other tenant's room: %v", got)
	}
	e.expect(t, 422, "POST", chatRoomsPath, pdl, map[string]any{
		"name": "Fremde Leute", "kind": "personen", "userIds": []string{e.chatUser(t, other, "field")}})
}

func TestManagingAChatRoomDoesNotOpenIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	office := fx.Tokens["office"]

	got := e.rooms(t, office)["Frühdienst"]
	want := map[string]any{"id": room, "name": "Frühdienst", "kind": "personen", "memberCount": float64(2), "isMember": false, "canTakeOver": false}
	if len(got) != len(want) {
		t.Errorf("a manager outside sees %v, want only %v", got, want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %v, want %v", key, got[key], value)
		}
	}
	e.expect(t, 403, "GET", chatRoomsPath+"/"+room+"/members", office, nil)
	e.expect(t, 403, "PUT", chatRoomsPath+"/"+room+"/mute", office, map[string]any{"muted": true})
}

func TestCareWorkersDoNotCreateChatRooms(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	e.expect(t, 403, "POST", chatRoomsPath, field, map[string]any{"name": "Eigener", "kind": "alle"})
	e.expect(t, 403, "GET", "/api/v1/chat/candidates", field, nil)
}

func TestChatRoomIsMutedPerMember(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	for _, muted := range []bool{true, false} {
		got := e.expect(t, 200, "PUT", chatRoomsPath+"/"+room+"/mute", fx.Tokens["field"], map[string]any{"muted": muted})
		if got["muted"] != muted || e.rooms(t, fx.Tokens["field"])["Frühdienst"]["muted"] != muted {
			t.Errorf("after muting %v: %v", muted, got)
		}
		if other := e.rooms(t, fx.Tokens["pdl"])["Frühdienst"]["muted"]; other != false {
			t.Errorf("another member's room is muted = %v", other)
		}
	}
	// Muting is for the person alone, so the change log does not tell of it.
	for _, entry := range items(t, e.expect(t, 200, "GET", "/api/v1/changes?limit=200", fx.Tokens["office"], nil)) {
		if entry["entity"] == "chat" {
			t.Errorf("the change log lists %v", entry)
		}
	}
}

func TestChatRoomInputIsChecked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	e.expect(t, 201, "POST", "/api/v1/roles", fx.Tokens["office"], map[string]any{
		"key": "angehoerige", "name": "Angehörige", "kind": "kunde", "permissions": []string{"klienten.lesen:eigene"}})
	blocked := e.chatUser(t, fx, "field")
	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, blocked)
	for field, body := range map[string]map[string]any{
		"name":     {"name": "  ", "kind": "alle"},
		"purpose":  {"name": "R", "kind": "alle", "purpose": string(make([]byte, 201))},
		"kind":     {"name": "R", "kind": "team"},
		"roleKeys": {"name": "R", "kind": "rollen", "roleKeys": []string{}},
		"userIds":  {"name": "R", "kind": "personen", "userIds": []string{blocked}},
	} {
		fields, _ := e.expect(t, 422, "POST", chatRoomsPath, pdl, body)["fields"].(map[string]any)
		if fields[field] == nil {
			t.Errorf("%v: fields %v, want %s", body, fields, field)
		}
	}
	for _, body := range []map[string]any{
		{"name": "R", "kind": "rollen", "roleKeys": []string{"kunde"}},
		{"name": "R", "kind": "rollen", "roleKeys": []string{"angehoerige"}},
		{"name": "R", "kind": "rollen", "roleKeys": []string{"gibt-es-nicht"}},
		{"name": "R", "kind": "alle", "roleKeys": []string{"pdl"}},
		{"name": "R", "kind": "alle", "userIds": []string{}},
		{"name": "R", "kind": "personen", "userIds": []string{"keine-id"}},
	} {
		e.expect(t, 422, "POST", chatRoomsPath, pdl, body)
	}
	e.expect(t, 400, "POST", chatRoomsPath, pdl, map[string]any{"name": "R", "kind": "alle", "teams": []string{"Team A"}})
	// The database takes no NUL in text.
	for field, body := range map[string]map[string]any{
		"name":     {"name": "R\x00", "kind": "alle"},
		"purpose":  {"name": "R", "kind": "alle", "purpose": "\x00"},
		"roleKeys": {"name": "R", "kind": "rollen", "roleKeys": []string{"pdl\x00"}},
	} {
		fields, _ := e.expect(t, 422, "POST", chatRoomsPath, pdl, body)["fields"].(map[string]any)
		if fields[field] == nil {
			t.Errorf("%q: fields %v, want %s", body, fields, field)
		}
	}

	// Alone is a selection too.
	created := e.expect(t, 201, "POST", chatRoomsPath, pdl, map[string]any{"name": " Nur ich ", "kind": "personen"})
	if created["name"] != "Nur ich" || created["memberCount"] != float64(1) {
		t.Errorf("created %v", created)
	}
	empty := e.expect(t, 201, "POST", chatRoomsPath, pdl, map[string]any{"name": "Leer", "kind": "personen", "userIds": []string{}})
	if empty["memberCount"] != float64(1) || empty["isMember"] != true {
		t.Errorf("a room of an empty selection %v, want its creator in it", empty)
	}
}

func TestDeletedRoleLeavesItsChatRooms(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "nacht", "chat.nutzen")
	room := e.createRoom(t, office, map[string]any{"name": "Nacht", "kind": "rollen", "roleKeys": []string{"nacht", "pdl"}})
	e.expect(t, 204, "DELETE", "/api/v1/roles/nacht", office, nil)
	if got := e.scalar(t, `SELECT array_to_string(role_keys, ',') FROM chat_rooms WHERE id=$1`, room); got != "pdl" {
		t.Errorf("role keys %q, so a new role of the same key would open the history", got)
	}
	e.newRole(t, office, "nacht", "chat.nutzen")
	e.addStaffLogin(t, fx, "petra", "field")
	petra := e.holdOnly(t, office, "petra@"+fx.Slug+".test", "nacht")
	e.expect(t, 404, "GET", chatRoomsPath+"/"+room+"/members", petra, nil)
}

// Story: chat: Änderungsprotokoll ohne Mitgliedschaft
func TestDeletingARoleTellsOutsidersNothingOfItsChatRooms(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "betriebsrat", "chat.nutzen")
	room := e.createRoom(t, fx.Tokens["pdl"], map[string]any{
		"name": "Gremium", "kind": "rollen", "roleKeys": []string{"betriebsrat", "pdl"}})
	e.expect(t, 204, "DELETE", "/api/v1/roles/betriebsrat", office, nil)

	if got := chatKinds(e.chatEntries(t, office, ""))["chat_room update"]; got != 0 {
		t.Errorf("the feed shows an outsider %d updates of the room", got)
	}
	e.expect(t, 404, "GET", "/api/v1/history/chat_room/"+room+"/2", office, nil)
	// The member sees the change.
	e.expect(t, 200, "GET", "/api/v1/history/chat_room/"+room+"/2", fx.Tokens["pdl"], nil)
}

func TestRetriedChatRoomCreationMakesOneRoom(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	body := map[string]any{"name": "Frühdienst", "kind": "alle"}
	create := func() map[string]any {
		t.Helper()
		status, out, _ := e.keyed(t, chatRoomsPath, fx.Tokens["pdl"], "raum-"+fx.Slug, body)
		if status != 201 {
			t.Fatalf("status %d: %v", status, out)
		}
		return out
	}
	first, second := create(), create()
	if first["id"] != second["id"] {
		t.Errorf("the retry answered another room: %v, then %v", first["id"], second["id"])
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM chat_rooms WHERE tenant_id=$1 AND NOT general`, fx.ID); got != "1" {
		t.Errorf("%s rooms, want one", got)
	}
}

func TestChatCandidatesAreTheStaffWhoMayUseTheChat(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.newRole(t, fx.Tokens["office"], "nacht", "chat.nutzen")
	out := e.expect(t, 200, "GET", "/api/v1/chat/candidates", fx.Tokens["teamlead"], nil)
	names := []string{}
	for _, u := range out["users"].([]any) {
		names = append(names, u.(map[string]any)["name"].(string))
	}
	if !slices.Equal(names, []string{"field", "office", "pdl", "teamlead"}) {
		t.Errorf("users %v, want the whole staff of the tenant, not only the team", names)
	}
	keys := []string{}
	for _, r := range out["roles"].([]any) {
		keys = append(keys, r.(map[string]any)["key"].(string))
	}
	if !slices.Contains(keys, "nacht") || !slices.Contains(keys, "betreuungskraft") || slices.Contains(keys, "kunde") {
		t.Errorf("roles %v, want the staff roles", keys)
	}
}

// The dialog the candidates fill creates a room, which takes chat.nutzen.
func TestChatCandidatesNeedTheChatItself(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "raumpflege", "chatraeume.verwalten")
	e.addStaffLogin(t, fx, "petra", "field")
	petra := e.holdOnly(t, office, "petra@"+fx.Slug+".test", "raumpflege")
	e.expect(t, 403, "GET", chatRoomsPath, petra, nil)
	e.expect(t, 403, "GET", "/api/v1/chat/candidates", petra, nil)
}

func TestChatRoomsAreAbsentWhileTheModuleIsOff(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/modules/chat", fx.Tokens["office"], map[string]any{"enabled": false})
	e.expect(t, 404, "GET", chatRoomsPath, fx.Tokens["pdl"], nil)
}
