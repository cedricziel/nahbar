package api

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"
)

// roomNotes are the notes a room keeps about its membership, as
// "event [membership] by actor [people]".
func (e *itEnv) roomNotes(t *testing.T, room string) string {
	t.Helper()
	return e.scalar(t, `
		SELECT coalesce(string_agg(concat_ws(' ', m.event, nullif(m.event_membership, ''), 'by', a.name,
			(SELECT string_agg(u.name, ',' ORDER BY u.name) FROM users u WHERE u.id = ANY(m.event_user_ids))),
			'; ' ORDER BY m.seq), '')
		FROM chat_messages m JOIN users a ON a.id = m.author_id WHERE m.room_id = $1`, room)
}

// Story: chat: Raum ohne Verwaltende
func TestChatRoomWithoutAManagerIsTakenOver(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	leitung := e.addStaffLogin(t, fx, "leitung", "pdl")
	room := e.privateRoom(t, fx, fx.Tokens["teamlead"], "Frühdienst", "field")

	// While a member can manage the room, nobody takes it over.
	e.expect(t, 409, "POST", chatRoomsPath+"/"+room+"/takeover", leitung, nil)

	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, e.chatUser(t, fx, "teamlead"))
	if got := e.rooms(t, leitung)["Frühdienst"]; got["canTakeOver"] != true {
		t.Errorf("list shows %v, want it offered for takeover", got)
	}
	taken := e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/takeover", leitung, nil)
	if taken["isMember"] != true || taken["kind"] != "personen" {
		t.Errorf("after the takeover %v", taken)
	}
	if got := e.membership(t, leitung, room); !slices.Equal(got, []string{"field", "leitung", "teamlead (inactive)"}) {
		t.Errorf("members %v", got)
	}
	if got, want := e.roomNotes(t, room), "taken_over by leitung leitung"; got != want {
		t.Errorf("notes %q, want %q", got, want)
	}
}

func TestTakeoverOfARoleRoomKeepsItsKind(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.createRoom(t, fx.Tokens["pdl"], map[string]any{"name": "Pflege", "kind": "rollen", "roleKeys": []string{"betreuungskraft"}})
	taken := e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/takeover", fx.Tokens["pdl"], nil)
	if taken["kind"] != "rollen" || taken["memberCount"] != float64(2) {
		t.Errorf("after the takeover %v, want the role room with one member more", taken)
	}
	// Changing the roles keeps who took it over.
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, fx.Tokens["pdl"], map[string]any{"roleKeys": []string{"betreuungskraft", "teamleitung"}})
	if got := e.memberNames(t, fx.Tokens["pdl"], room); !slices.Equal(got, []string{"field", "pdl", "teamlead"}) {
		t.Errorf("members %v", got)
	}
}

func TestChatRoomKeepsNotesAboutItsMembers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	if got := e.roomNotes(t, room); got != "" {
		t.Errorf("a new room has notes %q", got)
	}
	e.expect(t, 403, "GET", chatRoomsPath+"/"+room+"/members", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{e.chatUser(t, fx, "teamlead")}})
	if got := e.memberNames(t, fx.Tokens["teamlead"], room); !slices.Equal(got, []string{"pdl", "teamlead"}) {
		t.Errorf("members %v", got)
	}
	want := "members_added by pdl teamlead; members_removed by pdl field"
	if got := e.roomNotes(t, room); got != want {
		t.Errorf("notes %q, want %q", got, want)
	}

	// Renaming and saving the same selection say nothing about members.
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{
		"name": "Spätdienst", "purpose": "Übergaben", "userIds": []string{e.chatUser(t, fx, "teamlead")}})
	if got := e.roomNotes(t, room); got != want {
		t.Errorf("notes %q, want %q", got, want)
	}

	opened := e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"kind": "alle"})
	if opened["kind"] != "alle" || opened["memberCount"] != float64(4) || opened["name"] != "Spätdienst" || opened["purpose"] != "Übergaben" {
		t.Errorf("opened room %v", opened)
	}
	want += "; membership_changed alle by pdl"
	if got := e.roomNotes(t, room); got != want {
		t.Errorf("notes %q, want %q", got, want)
	}

	// A selection needs to be named; switching back would otherwise empty the room.
	e.expect(t, 422, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"kind": "personen"})

	// Those who lose the room with the switch are in no other note.
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"kind": "personen", "userIds": []string{e.chatUser(t, fx, "field")}})
	want += "; membership_changed personen by pdl field,pdl"
	if got := e.roomNotes(t, room); got != want {
		t.Errorf("notes %q, want %q", got, want)
	}
}

// membership lists the members token sees, marking those who cannot take part.
func (e *itEnv) membership(t *testing.T, token, room string) []string {
	t.Helper()
	names := []string{}
	for _, m := range items(t, e.expect(t, 200, "GET", chatRoomsPath+"/"+room+"/members", token, nil)) {
		name := m["name"].(string)
		if m["inactive"] == true {
			name += " (inactive)"
		}
		names = append(names, name)
	}
	return names
}

func TestSelectedPeopleWhoCannotSignInStayVisibleToManagersUntilRemoved(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field", "teamlead")
	blocked := e.chatUser(t, fx, "teamlead")
	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, blocked)

	if got := e.membership(t, pdl, room); !slices.Equal(got, []string{"field", "pdl", "teamlead (inactive)"}) {
		t.Errorf("a manager sees %v", got)
	}
	if got := e.membership(t, fx.Tokens["field"], room); !slices.Equal(got, []string{"field", "pdl"}) {
		t.Errorf("another member sees %v", got)
	}
	// Named in the selection they stay; left out of it they go, with a note.
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{e.chatUser(t, fx, "field"), blocked}})
	if got := e.roomNotes(t, room); got != "" {
		t.Errorf("notes %q after keeping everyone", got)
	}
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{}})
	if got, want := e.roomNotes(t, room), "members_removed by pdl field,teamlead"; got != want {
		t.Errorf("notes %q, want %q", got, want)
	}
	e.exec(t, `UPDATE users SET active=true WHERE id=$1`, blocked)
	if got := e.membership(t, pdl, room); !slices.Equal(got, []string{"pdl"}) {
		t.Errorf("members after unblocking %v, want pdl alone", got)
	}
}

func TestBlockedTakerOfARoleRoomIsListedUntilRemoved(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	leitung := e.addStaffLogin(t, fx, "leitung", "pdl")
	taker := e.chatUser(t, fx, "leitung")
	room := e.createRoom(t, pdl, map[string]any{"name": "Pflege", "kind": "rollen", "roleKeys": []string{"betreuungskraft"}})
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/takeover", leitung, nil)
	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, taker)
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/takeover", pdl, nil)

	listed := []string{"field", "leitung (inactive)", "pdl"}
	if got := e.membership(t, pdl, room); !slices.Equal(got, listed) {
		t.Errorf("members %v, want %v", got, listed)
	}
	if got := e.membership(t, fx.Tokens["field"], room); !slices.Equal(got, []string{"field", "pdl"}) {
		t.Errorf("a member without the right sees %v", got)
	}
	// Only those who took the room over can be named.
	e.expect(t, 422, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{e.chatUser(t, fx, "teamlead")}})
	for _, body := range []map[string]any{{"name": "Pflege neu"}, {"userIds": []string{taker}}} {
		e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, body)
		if got := e.membership(t, pdl, room); !slices.Equal(got, listed) {
			t.Errorf("after %v members %v, want %v", body, got, listed)
		}
	}

	// Who took the room over and can take part stays, named or not.
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"userIds": []string{}})
	e.exec(t, `UPDATE users SET active=true WHERE id=$1`, taker)
	if got := e.membership(t, pdl, room); !slices.Equal(got, []string{"field", "pdl"}) {
		t.Errorf("members %v after the removal", got)
	}
	if got, want := e.roomNotes(t, room), "taken_over by leitung leitung; taken_over by pdl pdl; members_removed by pdl leitung"; got != want {
		t.Errorf("notes %q, want %q", got, want)
	}

	// Who holds a named role returns by it, so there is nothing to remove.
	leitung = e.token(t, "leitung@"+fx.Slug+".test")
	other := e.createRoom(t, pdl, map[string]any{"name": "Spät", "kind": "rollen", "roleKeys": []string{"betreuungskraft"}})
	e.expect(t, 200, "POST", chatRoomsPath+"/"+other+"/takeover", leitung, nil)
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+other, leitung, map[string]any{"roleKeys": []string{"betreuungskraft", "pdl"}})
	e.exec(t, `UPDATE users SET active=false WHERE id=$1`, taker)
	if got := e.membership(t, pdl, other); !slices.Equal(got, []string{"field", "pdl"}) {
		t.Errorf("members %v, want the blocked holder of a named role left out", got)
	}
}

// Story: chat: Änderungsprotokoll ohne Mitgliedschaft
func TestChangingPurposeAndSelectionTellsOutsidersNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{
		"purpose": "Übergaben", "userIds": []string{e.chatUser(t, fx, "teamlead")}})

	// The creation, as event and change.
	got := chatKinds(e.chatEntries(t, fx.Tokens["office"], "&entityId="+room))
	if want := map[string]int{"chat_room create": 2}; !maps.Equal(got, want) {
		t.Errorf("an outsider's feed lists %v, want %v", got, want)
	}
	if got := chatKinds(e.chatEntries(t, pdl, "&entityId="+room))["chat_room update"]; got != 2 {
		t.Errorf("a member's feed lists %d updates of the room, want 2", got)
	}
}

func TestChangeLogKeepsTheSelectionAChangeLeaves(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"purpose": "Übergaben"})

	for _, entry := range e.chatEntries(t, pdl, "&entityId="+room) {
		if entry["kind"] != "event" || entry["action"] != "update" {
			continue
		}
		before, after := entry["before"].(map[string]any), entry["after"].(map[string]any)
		if got, want := fmt.Sprint(after["userIds"]), fmt.Sprint(before["userIds"]); got != want {
			t.Errorf("the selection is logged as %s after the change, want %s", got, want)
		}
		return
	}
	t.Error("no update event of the room")
}

// Both requests touch the role and the room; neither may fail with a deadlock.
func TestDeletingARoleWhileItsChatRoomChanges(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, pdl := fx.Tokens["office"], fx.Tokens["pdl"]
	for i := range 10 {
		key := fmt.Sprintf("nacht%d", i)
		e.newRole(t, office, key, "chat.nutzen")
		roles := []string{"pdl", key}
		room := e.createRoom(t, pdl, map[string]any{"name": key, "kind": "rollen", "roleKeys": roles})
		var changed, deleted int
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			changed, _ = e.call(t, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"roleKeys": roles})
		}()
		go func() {
			defer wg.Done()
			deleted, _ = e.call(t, "DELETE", "/api/v1/roles/"+key, office, nil)
		}()
		wg.Wait()
		// The change comes too late for the role in some rounds.
		if deleted != 204 || changed != 200 && changed != 422 {
			t.Fatalf("round %d: delete answers %d, change %d", i, deleted, changed)
		}
		// Whichever came first, the deleted role is gone from the room.
		if got := e.scalar(t, `SELECT array_to_string(role_keys, ',') FROM chat_rooms WHERE id=$1`, room); got != "pdl" {
			t.Fatalf("round %d: the room names %q", i, got)
		}
	}
}

// Read and mute state reference the room. Managing it must not wait for them.
func TestChangingAChatRoomDoesNotWaitForItsReaders(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	ctx := context.Background()
	reader, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Rollback(ctx) }()
	if _, err := reader.Exec(ctx, `INSERT INTO chat_read_states (tenant_id, room_id, user_id) VALUES ($1,$2,$3)`,
		fx.ID, room, e.chatUser(t, fx, "field")); err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	go func() {
		status, _ := e.call(t, "PATCH", chatRoomsPath+"/"+room, pdl, map[string]any{"purpose": "Übergaben"})
		done <- status
	}()
	select {
	case status := <-done:
		if status != 200 {
			t.Errorf("status %d", status)
		}
	case <-time.After(5 * time.Second):
		t.Error("the change waits for someone's read state")
		_ = reader.Rollback(ctx)
		<-done
	}
}

func TestChangingAChatRoomNeedsMembershipAndTheRight(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	foreign := e.privateRoom(t, other, other.Tokens["pdl"], "Fremd", "field")
	for _, r := range []struct{ method, path string }{{"PATCH", ""}, {"POST", "/takeover"}, {"POST", "/archive"}} {
		for _, role := range []string{"client", "field"} {
			e.expect(t, 403, r.method, chatRoomsPath+"/"+room+r.path, fx.Tokens[role], map[string]any{})
		}
		e.expect(t, 404, r.method, chatRoomsPath+"/"+foreign+r.path, fx.Tokens["pdl"], map[string]any{})
	}
	// A manager outside sees that the room exists but cannot change it.
	office := fx.Tokens["office"]
	e.expect(t, 403, "PATCH", chatRoomsPath+"/"+room, office, map[string]any{"userIds": []string{e.chatUser(t, fx, "office")}})
	e.expect(t, 403, "POST", chatRoomsPath+"/"+room+"/archive", office, nil)
}

func TestGeneralChatRoomStaysForEveryone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	general := e.rooms(t, office)["Allgemein"]["id"].(string)
	for _, body := range []map[string]any{{"name": "Alle"}, {"kind": "rollen", "roleKeys": []string{"pdl"}}, {"kind": "personen", "userIds": []string{}}} {
		if got := e.expect(t, 409, "PATCH", chatRoomsPath+"/"+general, office, body)["reason"]; got != "general_room" {
			t.Errorf("%v refused as %v, want general_room", body, got)
		}
	}
	e.expect(t, 409, "POST", chatRoomsPath+"/"+general+"/archive", office, nil)
	got := e.expect(t, 200, "PATCH", chatRoomsPath+"/"+general, office, map[string]any{"name": "Allgemein", "purpose": "Für alle", "kind": "alle"})
	if got["purpose"] != "Für alle" {
		t.Errorf("general room %v", got)
	}
}

func TestArchivedChatRoomStaysListed(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.privateRoom(t, fx, fx.Tokens["pdl"], "Frühdienst", "field")
	for range 2 {
		if got := e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/archive", fx.Tokens["pdl"], nil); got["archived"] != true {
			t.Errorf("archived room %v", got)
		}
	}
	if got := e.rooms(t, fx.Tokens["field"])["Frühdienst"]; got["archived"] != true {
		t.Errorf("the member sees %v, want it still listed", got)
	}
	// It stays as it was archived.
	if got := e.expect(t, 409, "PATCH", chatRoomsPath+"/"+room, fx.Tokens["pdl"], map[string]any{"name": "Neu"})["reason"]; got != "room_archived" {
		t.Errorf("refused as %v, want room_archived", got)
	}
}

func TestRoomThatLostItsRolesCanStillBeRenamed(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.newRole(t, office, "nacht", "chat.nutzen")
	room := e.createRoom(t, office, map[string]any{"name": "Nacht", "kind": "rollen", "roleKeys": []string{"nacht"}})
	e.expect(t, 204, "DELETE", "/api/v1/roles/nacht", office, nil)
	e.expect(t, 200, "POST", chatRoomsPath+"/"+room+"/takeover", office, nil)
	got := e.expect(t, 200, "PATCH", chatRoomsPath+"/"+room, office, map[string]any{"name": "Nachtdienst"})
	if got["name"] != "Nachtdienst" || got["memberCount"] != float64(1) {
		t.Errorf("renamed room %v", got)
	}
	e.expect(t, 422, "PATCH", chatRoomsPath+"/"+room, office, map[string]any{"roleKeys": []string{}})
}
