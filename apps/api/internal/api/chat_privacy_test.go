package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"matthias/api/internal/config"
)

const (
	privacySearchPath = "/api/v1/privacy/chat/search"
	privacyReason     = "Löschersuchen vom 3. Mai"
)

func privacyDeletePath(message string) string {
	return "/api/v1/privacy/chat/messages/" + message + "/delete"
}

func (e *itEnv) privacySearch(t *testing.T, token, query string) map[string]any {
	t.Helper()
	return e.expect(t, 200, "POST", privacySearchPath, token, map[string]any{"query": query, "reason": privacyReason})
}

// Story: chat: Löschersuchen einer Kundin
func TestPrivacySearchFindsAndDeletesInRoomsOfOthers(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	office, pdl, field := fx.Tokens["office"], fx.Tokens["pdl"], fx.Tokens["field"]
	room := e.privateRoom(t, fx, pdl, "Frühdienst", "field")
	general := e.generalRoom(t, fx)
	first := e.say(t, field, room, "Frau MÜLLER ist gestürzt")
	reply := e.reply(t, pdl, room, first, "Ich rufe Frau Müller an")
	e.say(t, field, general, "Dienstplan steht")
	e.say(t, other.Tokens["field"], e.generalRoom(t, other), "Frau Müller nebenan")

	found := e.privacySearch(t, office, "  frau müller ")
	hits := items(t, found)
	if found["total"] != float64(2) || len(hits) != 2 || hits[0]["id"] != reply || hits[1]["id"] != first {
		t.Fatalf("hits %v", found)
	}
	if hits[1]["roomName"] != "Frühdienst" || hits[1]["roomId"] != room || hits[0]["parentId"] != first ||
		hits[1]["text"] != "Frau MÜLLER ist gestürzt" || hits[1]["author"].(map[string]any)["name"] != "field" || hits[1]["at"] == nil {
		t.Errorf("hit %v", hits)
	}

	// The search right opens no room and no deletion there.
	e.expect(t, 403, "GET", messagesPath(room), office, nil)
	e.expect(t, 403, "DELETE", messagesPath(room)+"/"+first, office, nil)
	e.expect(t, 422, "POST", privacyDeletePath(first), office, map[string]any{})
	deleted := e.expect(t, 200, "POST", privacyDeletePath(first), office, map[string]any{"reason": privacyReason})
	if deleted["text"] != "" || deleted["deletion"].(map[string]any)["by"].(map[string]any)["name"] != "office" {
		t.Errorf("deletion answers %v", deleted)
	}
	entry := e.history(t, field, room)[0]
	if entry["text"] != "" || entry["deletion"] == nil || entry["replies"].(map[string]any)["count"] != float64(1) {
		t.Errorf("the room shows %v", entry)
	}
	if got := e.privacySearch(t, office, "frau müller"); got["total"] != float64(1) {
		t.Errorf("after deleting: %v", got)
	}

	// Nor does the access log name a message of the room to one outside it.
	if feed := fmt.Sprint(e.accessFeed(t, office, "?limit=200")); !strings.Contains(feed, "/api/v1/privacy/chat/search") || strings.Contains(feed, first) {
		t.Errorf("access log %s", feed)
	}
	// Who searched and deleted, when and why, and never what for.
	logged := e.scalar(t, `SELECT string_agg(a.action || ' ' || (a.after->>'reason') || ' ' || coalesce(a.after->>'hits', '-') || ' ' || u.name,
		'; ' ORDER BY a.seq) FROM audit_log a JOIN users u ON u.id = a.user_id
		WHERE a.tenant_id=$1 AND a.entity='privacy_search'`, fx.ID)
	want := fmt.Sprintf("search %[1]s 2 office; delete_hit %[1]s - office; search %[1]s 1 office", privacyReason)
	if logged != want {
		t.Errorf("logged %q, want %q", logged, want)
	}
	for _, table := range []string{"audit_log", "entity_changes", "idempotency_keys"} {
		if got := e.scalar(t, `SELECT count(*)::text FROM `+table+` x WHERE tenant_id=$1 AND to_jsonb(x)::text ILIKE '%müller%'`, fx.ID); got != "0" {
			t.Errorf("%s holds the text %s times", table, got)
		}
	}
	// Readers of the change log outside the room see that someone searched and
	// why, and the deletion like any other.
	events := fmt.Sprint(e.expect(t, 200, "GET", "/api/v1/changes?limit=200", office, nil))
	if !strings.Contains(events, privacyReason) || strings.Contains(strings.ToLower(events), "müller") {
		t.Errorf("change log %s", events)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='delete'
		AND after->>'roomId'=$3`, fx.ID, first, room); got != "1" {
		t.Errorf("%s deletion events of the message", got)
	}
}

func TestPrivacySearchSeesTheNamesOfMentions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	id := e.mentionIn(t, fx, fx.Tokens["field"], messagesPath(room), "pdl")
	hits := items(t, e.privacySearch(t, fx.Tokens["office"], "@PDL"))
	if len(hits) != 1 || hits[0]["id"] != id || hits[0]["text"] != "@pdl" {
		t.Errorf("hits %v", hits)
	}
}

func TestPrivacySearchNeedsAReasonAndThreeCharacters(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for name, c := range map[string]struct {
		query, reason, field string
	}{
		"short":             {" Mü ", "Anfrage", "query"},
		"no reason":         {"Meier", "  ", "reason"},
		"long reason":       {"Meier", strings.Repeat("a", 201), "reason"},
		"term in reason":    {"Meier", "Frau MEIER bittet", "reason"},
		"NUL in the reason": {"Meier", "a\x00", "reason"},
		"surname in reason": {"Hanna Meier", "Frau Meier bittet um Löschung", "reason"},
		"spaces in term":    {"Frau  Meier", "Meier bittet", "reason"},
		"decomposed reason": {"Müller", "Mu\u0308ller bittet", "reason"},
	} {
		out := e.expect(t, 422, "POST", privacySearchPath, fx.Tokens["office"], map[string]any{"query": c.query, "reason": c.reason})
		if out["fields"].(map[string]any)[c.field] == nil {
			t.Errorf("%s: %v", name, out)
		}
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='privacy_search'`, fx.ID); got != "0" {
		t.Errorf("%s refused searches logged as searches", got)
	}
}

// Story: chat: Suche ohne Berechtigung
func TestPrivacySearchTakesTheDataProtectionRight(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	id := e.say(t, fx.Tokens["field"], e.generalRoom(t, fx), "Frau Meier")
	foreign := e.say(t, other.Tokens["field"], e.generalRoom(t, other), "Frau Meier")
	for _, role := range []string{"teamlead", "field", "client"} {
		e.expect(t, 403, "POST", privacySearchPath, fx.Tokens[role], map[string]any{"query": "Meier", "reason": "x"})
		e.expect(t, 403, "POST", privacyDeletePath(id), fx.Tokens[role], map[string]any{"reason": "x"})
	}
	office := fx.Tokens["office"]
	for _, unknown := range []string{foreign, uuid.NewString(), "x"} {
		e.expect(t, 404, "POST", privacyDeletePath(unknown), office, map[string]any{"reason": "x"})
	}
}

// Story: chat: Modul ausgeschaltet
func TestPrivacySearchWorksWithTheChatOff(t *testing.T) {
	for name, operator := range map[string]bool{"by the tenant": false, "by the operator": true} {
		e := newEnvWith(t, func(c *config.Config) { c.ChatDisabled = operator })
		fx := e.newTenant(t)
		office := fx.Tokens["office"]
		room := e.generalRoom(t, fx)
		id := uuid.NewString()
		e.exec(t, `INSERT INTO chat_messages (id, tenant_id, room_id, author_id, body) VALUES ($1,$2,$3,$4,'Frau Meier')`,
			id, fx.ID, room, e.chatUser(t, fx, "field"))
		if !operator {
			e.expect(t, 200, "PUT", "/api/v1/modules/chat", office, map[string]any{"enabled": false})
		}
		var found []string
		for _, hit := range items(t, e.privacySearch(t, office, "meier")) {
			found = append(found, hit["id"].(string))
		}
		if !slices.Equal(found, []string{id}) {
			t.Errorf("%s: hits %v", name, found)
		}
		e.expect(t, 200, "POST", privacyDeletePath(id), office, map[string]any{"reason": "x"})
	}
}

func TestPrivacySearchShowsTheNewestHits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `INSERT INTO chat_messages (tenant_id, room_id, body, created_at)
		SELECT $1, $2, 'Meier ' || n, now() - make_interval(secs => 1000 - n) FROM generate_series(1, 202) n`,
		fx.ID, e.generalRoom(t, fx))
	got := e.privacySearch(t, fx.Tokens["office"], "meier")
	hits := items(t, got)
	if got["total"] != float64(202) || len(hits) != 200 || hits[0]["text"] != "Meier 202" {
		t.Errorf("total %v, %d hits", got["total"], len(hits))
	}
}

// A request is not answered by the term and the reason that names nobody.
func TestPrivacySearchAcceptsAReasonWithTheFormOfAddress(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "POST", privacySearchPath, fx.Tokens["office"],
		map[string]any{"query": "Frau Meier", "reason": "Anfrage einer Frau vom 3. Mai"})
}

func TestPrivacySearchReadsSpellingsAndSpacesAlike(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	room := e.generalRoom(t, fx)
	field := fx.Tokens["field"]
	decomposed := e.say(t, field, room, "Frau Mu\u0308ller ruft an")
	spaced := e.say(t, field, room, "Frau \n Müller war da")
	for _, query := range []string{"frau müller", "Frau   Mu\u0308ller"} {
		var found []string
		for _, hit := range items(t, e.privacySearch(t, fx.Tokens["office"], query)) {
			found = append(found, hit["id"].(string))
		}
		if !slices.Equal(found, []string{spaced, decomposed}) {
			t.Errorf("%q: hits %v", query, found)
		}
	}
}
