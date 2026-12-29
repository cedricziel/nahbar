package api

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

// chatVisit is a published visit of the field login, tomorrow.
func (e *itEnv) chatVisit(t *testing.T, fx tenantFx) string {
	t.Helper()
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().Add(24*time.Hour), 90)
	e.exec(t, `UPDATE visits SET published_at=now() WHERE id=$1`, visit)
	return visit
}

func (e *itEnv) linkVisit(t *testing.T, token, room, visit string) {
	t.Helper()
	e.expect(t, 201, "POST", messagesPath(room), token, map[string]any{"id": uuid.NewString(), "visitId": visit})
}

// Story: chat: Mitglied ohne Zugriff auf den Einsatz
// Story: chat: Zusage im Chat
// Story: teamuebergreifende-einsicht: Fremder Einsatz im Chat
func TestLinkedVisitShowsNoClientToThoseWhoMayNotOpenIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	visit := e.chatVisit(t, fx)
	aylin := fx.Tokens["field"]
	petra := e.addStaffLogin(t, fx, "petra", "field")
	e.exec(t, `UPDATE clients SET first_name='Erna', last_name='Meier', street='Weg 1', zip='50667', city='Köln' WHERE id=$1`, fx.ClientID)
	e.linkVisit(t, aylin, room, visit)
	e.say(t, petra, room, "Ich übernehme")

	seen := func(token string) map[string]any {
		return e.history(t, token, room)[0]["visit"].(map[string]any)
	}
	got := seen(petra)
	if got["id"] != visit || got["start"] == nil || got["end"] == nil || got["service"] == "" || len(got) != 4 {
		t.Errorf("petra sees %v, want day, time and service only", got)
	}
	for name, token := range map[string]string{"aylin": aylin, "pdl": fx.Tokens["pdl"]} {
		if got := seen(token); got["client"] != "Erna Meier" || got["address"] != "Weg 1, 50667 Köln" {
			t.Errorf("%s sees %v", name, got)
		}
	}
	if list := items(t, e.expect(t, 200, "GET", "/api/v1/visits", petra, nil)); len(list) != 0 {
		t.Errorf("petra's visits %v", list)
	}
	if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit); got != fx.EmployeeID {
		t.Errorf("the visit moved to %s", got)
	}
	logged := e.scalar(t, `SELECT coalesce(string_agg(concat(before, after), ' '), '') FROM entity_changes
		WHERE tenant_id=$1 AND entity='chat_message'`, fx.ID)
	if fmt.Sprint(logged) == "" || containsAny(logged, visit, "visit_service") {
		t.Errorf("the change log holds the link: %s", logged)
	}
}

func TestLinkedVisitKeepsTheTimeOfSending(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	visit := e.chatVisit(t, fx)
	e.linkVisit(t, fx.Tokens["pdl"], room, visit)
	before := e.history(t, fx.Tokens["field"], room)[0]["visit"].(map[string]any)
	e.exec(t, `UPDATE visits SET planned_start=planned_start + interval '1 day', planned_end=planned_end + interval '1 day',
		published_at=NULL WHERE id=$1`, visit)
	after := e.history(t, fx.Tokens["field"], room)[0]["visit"].(map[string]any)
	if after["start"] != before["start"] || after["end"] != before["end"] || after["client"] != nil {
		t.Errorf("after the visit became a draft the carer sees %v, before %v", after, before)
	}
}

// Story: chat: Entwurf verknüpfen
func TestOnlyPublishedVisitsTheSenderMayOpenAreLinked(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	room := e.generalRoom(t, fx)
	draft := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().Add(24*time.Hour), 60)
	petra := e.addStaffLogin(t, fx, "petra", "field")
	replanned := e.chatVisit(t, fx)
	e.exec(t, `UPDATE visits SET replan_reason='holiday' WHERE id=$1`, replanned)
	for name, c := range map[string]struct{ token, visit string }{
		"draft":                   {fx.Tokens["pdl"], draft},
		"a visit to be replanned": {fx.Tokens["pdl"], replanned},
		"someone else's visit":    {petra, e.chatVisit(t, fx)},
		"another tenant's visit":  {fx.Tokens["pdl"], e.chatVisit(t, other)},
		"an unknown visit":        {fx.Tokens["pdl"], uuid.NewString()},
		"something that is no id": {fx.Tokens["pdl"], "x"},
	} {
		out := e.expect(t, 422, "POST", messagesPath(room), c.token, map[string]any{"id": uuid.NewString(), "visitId": c.visit})
		if fmt.Sprint(out["fields"]) != "map[visitId:unknown_reference]" {
			t.Errorf("%s: %v", name, out)
		}
	}
}
