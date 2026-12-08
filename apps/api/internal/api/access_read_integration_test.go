package api

import (
	"context"
	"net/url"
	"slices"
	"testing"
)

// opened is how the tests make the access log hold a view of the client.
func (e *itEnv) opened(t *testing.T, fx tenantFx, role string) {
	t.Helper()
	e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens[role], nil)
}

func (e *itEnv) accessFeed(t *testing.T, token, query string) map[string]any {
	t.Helper()
	// Entries are written in the background; make them visible before reading.
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	return e.expect(t, 200, "GET", "/api/v1/access"+query, token, nil)
}

func TestOfficeAndPdlReadTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.opened(t, fx, "pdl")
	for _, role := range []string{"office", "pdl"} {
		feed := e.accessFeed(t, fx.Tokens[role], "?entityId="+fx.ClientID)
		items := feed["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("%s sees %d entries for the client, want 1: %v", role, len(items), items)
		}
		item := items[0].(map[string]any)
		if item["userName"] != "pdl" || item["route"] != "/api/v1/clients/{id}" || item["status"] != float64(200) ||
			item["clientIp"] != "192.0.2.1" || item["channel"] != "app" || item["method"] != "GET" {
			t.Fatalf("%s sees %v", role, item)
		}
	}
}

func TestOtherRolesCannotReadTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"teamlead", "field", "client"} {
		e.expect(t, 403, "GET", "/api/v1/access", fx.Tokens[role], nil)
		if text, isErr := e.mcpTool(t, fx.Tokens[role], "list_access", map[string]any{}); !isErr {
			t.Errorf("%s ran list_access: %s", role, text)
		}
	}
}

func TestAccessLogFiltersAndPages(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.opened(t, fx, "office")
	e.opened(t, fx, "pdl")
	e.opened(t, fx, "pdl")
	e.expect(t, 403, "GET", "/api/v1/history/client/"+fx.ClientID, fx.Tokens["field"], nil)
	pdl := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='pdl'`, fx.ID)
	office := fx.Tokens["office"]

	byPerson := e.accessFeed(t, office, "?"+url.Values{"userId": {pdl}, "route": {"/api/v1/clients/{id}"}}.Encode())["items"].([]any)
	if len(byPerson) != 2 {
		t.Fatalf("%d entries of the pdl user on the client route, want 2", len(byPerson))
	}
	refused := e.accessFeed(t, office, "?status=403&entityId="+fx.ClientID)["items"].([]any)
	if len(refused) != 1 || refused[0].(map[string]any)["route"] != "/api/v1/history/{entity}/{id}" {
		t.Fatalf("refused entries %v", refused)
	}

	first := e.accessFeed(t, office, "?entityId="+fx.ClientID+"&limit=2")
	page := first["items"].([]any)
	next, _ := first["nextCursor"].(string)
	if len(page) != 2 || next == "" {
		t.Fatalf("first page %d entries, cursor %q", len(page), next)
	}
	second := e.accessFeed(t, office, "?entityId="+fx.ClientID+"&limit=2&cursor="+url.QueryEscape(next))["items"].([]any)
	seen := map[string]bool{}
	for _, item := range append(page, second...) {
		id := item.(map[string]any)["id"].(string)
		if seen[id] {
			t.Fatalf("entry %s on two pages", id)
		}
		seen[id] = true
	}
	if len(second) == 0 {
		t.Fatal("the second page is empty")
	}

	for _, bad := range []string{"?userId=x", "?entityId=x", "?status=abc", "?from=yesterday", "?limit=0", "?cursor=zzz"} {
		e.expect(t, 400, "GET", "/api/v1/access"+bad, office, nil)
	}
}

func TestReadingTheAccessLogIsLogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.accessFeed(t, fx.Tokens["office"], "")
	e.mcpTool(t, fx.Tokens["pdl"], "list_access", map[string]any{})
	if got := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/access'`, fx.ID); len(got) != 1 || got[0].Status != 200 {
		t.Fatalf("entries for reading the access log: %+v", got)
	}
	if got := e.accessRows(t, `tenant_id = $1 AND tool = 'list_access'`, fx.ID); len(got) != 1 {
		t.Fatalf("entries for the tool: %+v", got)
	}
}

func TestAccessLogOfAnotherTenantStaysHidden(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.opened(t, a, "office")
	items := e.accessFeed(t, b.Tokens["office"], "?entityId="+a.ClientID)["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("tenant B sees %d entries of tenant A", len(items))
	}
}

func TestAccessLogShowsTheNameOfTheMoment(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.opened(t, fx, "pdl")
	// A deleted or anonymised login keeps its entries; the display resolves the
	// name when it is shown, so it shows the pseudonym and never the old name.
	e.exec(t, `UPDATE users SET name='Gelöscht' WHERE tenant_id=$1 AND role='pdl'`, fx.ID)
	item := e.accessFeed(t, fx.Tokens["office"], "?entityId="+fx.ClientID)["items"].([]any)[0].(map[string]any)
	if item["userName"] != "Gelöscht" {
		t.Fatalf("name %v, want the pseudonym", item["userName"])
	}
}

// Story: implizite-protokollierung: Wer hat die Kundin gesehen
func TestHistoryShowsWhoViewedTheRecord(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.opened(t, fx, "office")
	e.opened(t, fx, "office")
	e.opened(t, fx, "pdl")
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], map[string]any{"notes": "neu"}) // a write is no view
	e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["field"], nil)                             // refused is no view
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	for name, history := range map[string]map[string]any{
		"endpoint": e.expect(t, 200, "GET", "/api/v1/history/client/"+fx.ClientID, fx.Tokens["pdl"], nil),
		"tool":     firstOf(e.callTool(t, fx.Tokens["pdl"], "entity_history", map[string]any{"entity": "client", "entityId": fx.ClientID})),
	} {
		viewers := map[string]float64{}
		for _, v := range history["viewedBy"].([]any) {
			viewer := v.(map[string]any)
			if viewer["lastAt"] == nil || viewer["userId"] == nil {
				t.Fatalf("%s: viewer without id or time: %v", name, viewer)
			}
			viewers[viewer["name"].(string)] = viewer["count"].(float64)
		}
		// The history reads of pdl, the endpoint and the tool, are audit lookups and
		// no views: pdl opened the client once.
		if viewers["office"] != 2 || viewers["pdl"] != 1 || len(viewers) != 2 {
			t.Fatalf("%s: viewedBy %v, want office twice and pdl once", name, viewers)
		}
	}
}

func TestAuditLookupsAreNoViews(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.opened(t, fx, "office")
	id := fx.ClientID
	e.expect(t, 200, "GET", "/api/v1/history/client/"+id, fx.Tokens["pdl"], nil)
	e.expect(t, 200, "GET", "/api/v1/access?entityId="+id, fx.Tokens["pdl"], nil)
	e.expect(t, 200, "GET", "/api/v1/changes?entityId="+id, fx.Tokens["pdl"], nil)
	e.callTool(t, fx.Tokens["pdl"], "entity_history", map[string]any{"entity": "client", "entityId": id})
	e.callTool(t, fx.Tokens["pdl"], "list_access", map[string]any{"entityId": id})
	e.callTool(t, fx.Tokens["pdl"], "list_changes", map[string]any{"entityId": id})
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	history := e.expect(t, 200, "GET", "/api/v1/history/client/"+id, fx.Tokens["office"], nil)
	for _, v := range history["viewedBy"].([]any) {
		if name := v.(map[string]any)["name"]; name != "office" {
			t.Fatalf("viewedBy names %v, but only office opened the record: %v", name, history["viewedBy"])
		}
	}
	for _, tool := range readToolNames() {
		if slices.Contains([]string{"list_access", "list_changes", "entity_history", "entity_version"}, tool) {
			t.Fatalf("%s counts as a view", tool)
		}
	}
}

func firstOf(m map[string]any, _ bool) map[string]any { return m }
