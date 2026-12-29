package api

import (
	"slices"
	"testing"
)

// A staff login without an employee record is never erased with a record, so it
// has its own way to the pseudonym.
func TestBlockedStaffLoginWithoutEmployeeIsAnonymised(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	office, pdl := fx.Tokens["office"], fx.Tokens["pdl"]
	aylin := e.addStaffLogin(t, fx, "aylin", "field")
	id := e.chatUser(t, fx, "aylin")
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "aylin")
	e.say(t, aylin, room, "Ich komme später")
	e.mentionIn(t, fx, pdl, messagesPath(room), "aylin")
	path := "/api/v1/users/" + id + "/anonymize"
	body := map[string]string{"confirmName": "aylin"}

	e.expect(t, 409, "POST", path, office, body)
	e.expect(t, 200, "POST", "/api/v1/users/"+id+"/block", office, nil)
	e.expect(t, 403, "POST", path, fx.Tokens["teamlead"], body)
	e.expect(t, 422, "POST", path, office, map[string]string{"confirmName": "Aylin Y"})
	e.expect(t, 404, "POST", path, other.Tokens["office"], body)
	// Logins of an employee or a client go with their record.
	for _, linked := range []string{e.chatUser(t, fx, "field"), e.chatUser(t, fx, "client")} {
		e.expect(t, 404, "POST", "/api/v1/users/"+linked+"/anonymize", office, body)
	}
	e.expect(t, 204, "POST", path, office, body)
	e.expect(t, 204, "POST", path, office, body)

	entries := e.history(t, pdl, room)
	if got := texts(entries); !slices.Equal(got, []string{"Ich komme später", "@Gelöscht", "office hat Gelöscht entfernt"}) {
		t.Errorf("history %q", got)
	}
	if author := entries[0]["author"].(map[string]any); author["name"] != "Gelöscht" || author["pseudonymised"] != true || author["role"] != nil {
		t.Errorf("author %v", author)
	}
	if got := e.membership(t, pdl, room); !slices.Equal(got, []string{"pdl"}) {
		t.Errorf("members %v", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity_id=$2
		AND concat(before, after, actor_name) ILIKE '%aylin%'`, fx.ID, id); got != "0" {
		t.Errorf("the change history still names the login %s times", got)
	}
}

func TestChatEntriesNameTheRoleOfTheirPeople(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	id := e.say(t, fx.Tokens["field"], room, "Vertippt")
	e.reply(t, fx.Tokens["teamlead"], room, id, "Ok")
	e.expect(t, 200, "DELETE", messagesPath(room)+"/"+id, fx.Tokens["pdl"], nil)
	entry := e.history(t, fx.Tokens["field"], room)[0]
	role := func(who any) any { return who.(map[string]any)["role"] }
	got := []any{role(entry["author"]), role(entry["deletion"].(map[string]any)["by"]), role(entry["replies"].(map[string]any)["people"].([]any)[0])}
	if got[0] != "Betreuungskraft" || got[1] != "Pflegedienstleitung" || got[2] != "Teamleitung" {
		t.Errorf("roles %v", got)
	}
	if entry["author"].(map[string]any)["pseudonymised"] != nil {
		t.Errorf("author %v", entry["author"])
	}
}

func TestAnonymisingALoginForgetsItsDevicesAndNotices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addStaffLogin(t, fx, "aylin", "field")
	id := e.chatUser(t, fx, "aylin")
	device := func() {
		e.exec(t, `INSERT INTO user_devices (tenant_id, user_id, key_hash, name, status)
			VALUES ($1,$2,gen_random_uuid()::text,'Aylins iPhone','approved')`, fx.ID, id)
		e.exec(t, `INSERT INTO notices (tenant_id, user_id, kind, text) VALUES ($1,$2,'x','Hallo Aylin')`, fx.ID, id)
	}
	left := func() string {
		return e.scalar(t, `SELECT concat(
			(SELECT count(*) FROM user_devices WHERE user_id=$2 AND name ILIKE '%aylin%'), ' ',
			(SELECT count(*) FROM notices WHERE user_id=$2), ' ',
			(SELECT count(*) FROM entity_changes WHERE tenant_id=$1 AND entity='user_devices' AND concat(before, after) ILIKE '%aylin%'))`, fx.ID, id)
	}
	device()
	path, body := "/api/v1/users/"+id+"/anonymize", map[string]string{"confirmName": "aylin"}
	e.expect(t, 200, "POST", "/api/v1/users/"+id+"/block", office, nil)
	e.expect(t, 204, "POST", path, office, body)
	if got := left(); got != "0 0 0" {
		t.Errorf("devices, notices and device history left: %s", got)
	}
	// A login erased before this was cleared up is repaired by asking again.
	device()
	e.expect(t, 204, "POST", path, office, body)
	if got := left(); got != "0 0 0" {
		t.Errorf("after asking again: %s", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='anonymize'`, fx.ID, id); got != "1" {
		t.Errorf("%s anonymisation events", got)
	}
}

// Anonymising cannot be undone, so it takes no less than unblocking does.
func TestAnAnonymisedLoginStaysBlocked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, pdl := fx.Tokens["office"], fx.Tokens["pdl"]
	e.addStaffLogin(t, fx, "chefin", "office")
	id := e.chatUser(t, fx, "chefin")
	path, body := "/api/v1/users/"+id+"/anonymize", map[string]string{"confirmName": "chefin"}
	e.expect(t, 200, "POST", "/api/v1/users/"+id+"/block", office, nil)
	e.expect(t, 403, "POST", "/api/v1/users/"+id+"/unblock", pdl, nil)
	e.expect(t, 403, "POST", path, pdl, body)
	e.expect(t, 204, "POST", path, office, body)
	e.expect(t, 409, "POST", "/api/v1/users/"+id+"/unblock", office, nil)
}
