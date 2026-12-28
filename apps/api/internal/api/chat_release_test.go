package api

import (
	"slices"
	"testing"

	"matthias/api/internal/config"
)

// offered reports how the module settings, the session and the role catalog
// show the chat to token.
func (e *itEnv) offered(t *testing.T, token string) (listed, inSession, inCatalog bool) {
	t.Helper()
	_, listed = e.moduleStates(t, token)["chat"]
	inSession = slices.Contains(stringsOf(t, e.expect(t, 200, "GET", "/api/v1/me", token, nil), "modules"), "chat")
	for _, m := range items(t, e.expect(t, 200, "GET", "/api/v1/permissions", token, nil)) {
		inCatalog = inCatalog || m["key"] == "chat"
	}
	return listed, inSession, inCatalog
}

func TestChatIsOnByDefaultAndTenantsMaySwitchItOff(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	if listed, inSession, inCatalog := e.offered(t, office); !listed || !inSession || !inCatalog {
		t.Errorf("chat listed=%v in session=%v in catalog=%v, want all", listed, inSession, inCatalog)
	}
	e.expect(t, 200, "PUT", "/api/v1/modules/chat", office, map[string]any{"enabled": false})
	if states := e.moduleStates(t, office); states["chat"] {
		t.Error("the tenant could not switch the chat off")
	}
}

func TestChatSwitchedOffByTheOperator(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.ChatDisabled = true })
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	if listed, inSession, inCatalog := e.offered(t, office); listed || inSession || inCatalog {
		t.Errorf("chat listed=%v in session=%v in catalog=%v, want nowhere", listed, inSession, inCatalog)
	}
	e.expect(t, 404, "PUT", "/api/v1/modules/chat", office, map[string]any{"enabled": true})

	// Another switch stores nothing about the chat, so releasing it is one step.
	e.expect(t, 200, "PUT", "/api/v1/modules/webhooks", office, map[string]any{"enabled": false})
	if got := e.scalar(t, `SELECT array_to_string(disabled_modules, ',') FROM tenants WHERE id=$1`, fx.ID); got != "webhooks" {
		t.Errorf("the tenant switched off %q, want webhooks only", got)
	}

	// The role editor does not offer the chat, so what it sends must neither
	// lose a role's chat permissions nor leave a new staff role without them.
	role := map[string]any{"key": "helfer", "name": "Helfer", "kind": "personal", "permissions": []string{"feiertage.lesen"}}
	created := e.expect(t, 201, "POST", "/api/v1/roles", office, role)
	if got := stringsOf(t, created, "permissions"); !slices.Equal(got, []string{"feiertage.lesen", "chat.nutzen"}) {
		t.Errorf("new staff role holds %v, want chat.nutzen as well", got)
	}
	e.exec(t, `UPDATE roles SET permissions='{feiertage.lesen,chat.nutzen,chatraeume.verwalten}' WHERE tenant_id=$1`, fx.ID)
	updated := e.expect(t, 200, "PUT", "/api/v1/roles/helfer", office, map[string]any{"name": "Helfer", "permissions": []string{"feiertage.lesen"}})
	if got := stringsOf(t, updated, "permissions"); !slices.Equal(got, []string{"feiertage.lesen", "chat.nutzen", "chatraeume.verwalten"}) {
		t.Errorf("saved role holds %v, want its chat permissions kept", got)
	}
	client := e.expect(t, 201, "POST", "/api/v1/roles", office,
		map[string]any{"key": "extern", "name": "Extern", "kind": "kunde", "permissions": []string{"klienten.lesen:eigene"}})
	if got := stringsOf(t, client, "permissions"); !slices.Equal(got, []string{"klienten.lesen:eigene"}) {
		t.Errorf("new client role holds %v, want no chat permission", got)
	}
}
