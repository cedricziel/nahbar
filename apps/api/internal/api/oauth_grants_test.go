package api

import "testing"

func grantIDs(items []map[string]any) map[string]bool {
	ids := map[string]bool{}
	for _, item := range items {
		ids[item["id"].(string)] = true
	}
	return ids
}

func (e *itEnv) grantItems(t *testing.T, token, query string) []map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/oauth/grants"+query, token, nil)
	var items []map[string]any
	for _, raw := range out["items"].([]any) {
		items = append(items, raw.(map[string]any))
	}
	return items
}

// Story: mcp-schnittstelle: Büro sieht alle Freigaben
func TestGrantsListIsPerUserWithATenantViewForOfficeAndPDL(t *testing.T) {
	e := oauthEnv(t, nil)
	a, b := e.newTenant(t), e.newTenant(t)
	e.connect(t, a, "office")
	e.connect(t, a, "field")
	e.connect(t, b, "office")
	field := e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1 AND user_id=(SELECT id FROM users WHERE tenant_id=$1 AND role='field')`, a.ID)

	own := e.grantItems(t, a.Tokens["field"], "")
	if len(own) != 1 || !grantIDs(own)[field] {
		t.Fatalf("a field user must see exactly their own grant: %v", own)
	}
	item := own[0]
	if item["clientName"] != "Mein Assistent" || item["redirectHost"] != "client.example" || item["userRole"] != "field" || item["expiresAt"] == nil || item["connectedAt"] == nil {
		t.Fatalf("item %v", item)
	}
	if got := e.grantItems(t, a.Tokens["field"], "?scope=mine"); len(got) != 1 {
		t.Fatalf("scope=mine: %v", got)
	}

	for _, role := range []string{"office", "pdl"} {
		if all := e.grantItems(t, a.Tokens[role], "?scope=tenant"); len(all) != 2 {
			t.Fatalf("%s must see both grants of the tenant, got %d", role, len(all))
		}
	}
	if got := e.grantItems(t, a.Tokens["office"], ""); len(got) != 1 {
		t.Fatalf("without scope even office sees only its own: %d", len(got))
	}
	if got := e.grantItems(t, b.Tokens["pdl"], "?scope=tenant"); len(got) != 1 {
		t.Fatalf("tenant B sees %d grants", len(got))
	}
	for _, role := range []string{"teamlead", "field", "client"} {
		e.expect(t, 403, "GET", "/api/v1/oauth/grants?scope=tenant", a.Tokens[role], nil)
	}
	e.expect(t, 401, "GET", "/api/v1/oauth/grants", "", nil)
}

// Story: mcp-schnittstelle: Fremde Freigabe
func TestGrantsAreRevokedByTheirOwnerOrByOfficeAndPDL(t *testing.T) {
	e := oauthEnv(t, nil)
	a, b := e.newTenant(t), e.newTenant(t)
	_, field := e.connect(t, a, "field")
	_, office := e.connect(t, a, "office")
	_, foreign := e.connect(t, b, "office")
	grantOf := func(role string, fx tenantFx) string {
		return e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1 AND user_id=(SELECT id FROM users WHERE tenant_id=$1 AND role=$2)`, fx.ID, role)
	}
	fieldGrant, officeGrant, foreignGrant := grantOf("field", a), grantOf("office", a), grantOf("office", b)

	e.expect(t, 404, "DELETE", "/api/v1/oauth/grants/"+officeGrant, a.Tokens["field"], nil)
	e.expect(t, 404, "DELETE", "/api/v1/oauth/grants/"+officeGrant, a.Tokens["teamlead"], nil)
	e.expect(t, 404, "DELETE", "/api/v1/oauth/grants/"+foreignGrant, a.Tokens["office"], nil)
	e.expect(t, 404, "DELETE", "/api/v1/oauth/grants/not-a-uuid", a.Tokens["office"], nil)
	if !e.accessValid(t, office["access_token"].(string)) || !e.accessValid(t, foreign["access_token"].(string)) {
		t.Fatal("a refused revocation must not touch the grant")
	}

	e.expect(t, 204, "DELETE", "/api/v1/oauth/grants/"+fieldGrant, a.Tokens["field"], nil)
	if e.accessValid(t, field["access_token"].(string)) {
		t.Fatal("the owner's revocation left the access token valid")
	}
	e.expect(t, 404, "DELETE", "/api/v1/oauth/grants/"+fieldGrant, a.Tokens["field"], nil)

	e.expect(t, 204, "DELETE", "/api/v1/oauth/grants/"+officeGrant, a.Tokens["pdl"], nil)
	if e.accessValid(t, office["access_token"].(string)) {
		t.Fatal("pdl's revocation left the access token valid")
	}
	if got := e.grantItems(t, a.Tokens["office"], "?scope=tenant"); len(got) != 0 {
		t.Fatalf("revoked grants must disappear from the list: %v", got)
	}
	if got := e.scalar(t, `SELECT string_agg(after->>'reason', ',' ORDER BY created_at) FROM audit_log WHERE tenant_id=$1 AND action='oauth.revoke'`, a.ID); got != "revoked_by_user,revoked_by_admin" {
		t.Fatalf("audit reasons %q", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM oauth_tokens WHERE tenant_id=$1`, a.ID); got != "0" {
		t.Fatalf("revoked grants kept %s tokens", got)
	}
}

// Story: mcp-schnittstelle: Höchstdauer einer Freigabe
func TestGrantsPastTheirLifetimeAreNotListedAsConnected(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	e.connect(t, fx, "office")
	e.exec(t, `UPDATE oauth_grants SET created_at = now() - interval '91 days' WHERE tenant_id=$1`, fx.ID)
	if got := e.grantItems(t, fx.Tokens["office"], ""); len(got) != 0 {
		t.Fatalf("an over-age grant is still listed: %v", got)
	}
}
