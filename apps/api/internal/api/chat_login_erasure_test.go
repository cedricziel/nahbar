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
