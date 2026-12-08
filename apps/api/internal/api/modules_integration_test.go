package api

import (
	"slices"
	"testing"
)

// moduleStates maps each module of GET /modules to whether it is active.
func (e *itEnv) moduleStates(t *testing.T, token string) map[string]bool {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/modules", token, nil)
	states := map[string]bool{}
	for _, m := range out["items"].([]any) {
		m := m.(map[string]any)
		states[m["key"].(string)] = m["active"].(bool)
	}
	return states
}

// Story: module-und-berechtigungen: Katalog abrufen
func TestModuleCatalogListsEveryModule(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	out := e.expect(t, 200, "GET", "/api/v1/modules", fx.Tokens["field"], nil)
	items := out["items"].([]any)
	if len(items) != len(modules) {
		t.Fatalf("%d modules, want %d", len(items), len(modules))
	}
	for _, m := range items {
		m := m.(map[string]any)
		if m["active"] != true || m["enabled"] != true || m["name"] == "" || m["requires"] == nil {
			t.Errorf("module %v", m)
		}
		if m["key"] == "mahnwesen" && !slices.Equal(stringsOf(t, m, "requires"), []string{"abrechnung"}) {
			t.Errorf("mahnwesen requires %v", m["requires"])
		}
	}
}

// Story: module-und-berechtigungen: Kern ausschalten
// Story: module-und-berechtigungen: Voraussetzung abschalten
// Story: module-und-berechtigungen: Mahnwesen ausschalten
func TestSwitchingModules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, pdl, field := fx.Tokens["office"], fx.Tokens["pdl"], fx.Tokens["field"]
	off := map[string]any{"enabled": false}
	on := map[string]any{"enabled": true}

	e.expect(t, 403, "PUT", "/api/v1/modules/mahnwesen", pdl, off)
	e.expect(t, 404, "PUT", "/api/v1/modules/gibtsnicht", office, off)
	e.expect(t, 400, "PUT", "/api/v1/modules/mahnwesen", office, map[string]any{})
	if core := e.expect(t, 409, "PUT", "/api/v1/modules/kern", office, off); core["reason"] != "core_module" {
		t.Errorf("core conflict %v", core)
	}

	// A module that active modules require cannot be switched off; the answer names them.
	conflict := e.expect(t, 409, "PUT", "/api/v1/modules/abrechnung", office, off)
	if got := stringsOf(t, conflict, "modules"); conflict["reason"] != "module_in_use" || !slices.Equal(got, []string{"mahnwesen", "buchhaltungsexport"}) {
		t.Errorf("conflict names %v", got)
	}

	e.expect(t, 200, "GET", "/api/v1/dunning", office, nil)
	e.expect(t, 200, "PUT", "/api/v1/modules/mahnwesen", office, off)
	// An inactive module's routes do not exist, whatever the caller may do.
	e.expect(t, 404, "GET", "/api/v1/dunning", office, nil)
	e.expect(t, 404, "GET", "/api/v1/dunning", field, nil)
	for _, route := range [][2]string{
		{"PUT", "/api/v1/dunning/fees"}, {"GET", "/api/v1/invoices/" + fx.ClientID + "/dunning"},
		{"POST", "/api/v1/invoices/" + fx.ClientID + "/dunning"}, {"GET", "/api/v1/invoices/" + fx.ClientID + "/dunning/1/pdf"},
	} {
		e.expect(t, 404, route[0], route[1], office, nil)
	}
	_, mcpBody, _ := e.mcpRaw(office, toolsList)
	for _, tool := range allTools() {
		if tool.Module() == "mahnwesen" && slices.Contains(toolNamesIn(mcpBody), tool.Name) {
			t.Errorf("the tool list still offers %s of the switched-off dunning module", tool.Name)
		}
	}
	if states := e.moduleStates(t, field); states["mahnwesen"] || !states["abrechnung"] {
		t.Errorf("states %v", states)
	}
	if mods := stringsOf(t, e.expect(t, 200, "GET", "/api/v1/me", office, nil), "modules"); slices.Contains(mods, "mahnwesen") {
		t.Errorf("/me still lists mahnwesen: %v", mods)
	}

	e.expect(t, 200, "PUT", "/api/v1/modules/buchhaltungsexport", office, off)
	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, off)
	e.expect(t, 404, "GET", "/api/v1/invoices", office, nil)
	_, body, _ := e.mcpRaw(office, toolsList)
	if tools := toolNamesIn(body); slices.Contains(tools, "list_open_invoices") || !slices.Contains(tools, "list_clients") {
		t.Errorf("tools with abrechnung off: %v", tools)
	}
	chat := e.expect(t, 200, "GET", "/api/v1/assistant/capabilities", office, nil)
	for _, tool := range chat["tools"].([]any) {
		if tool.(map[string]any)["name"] == "list_open_invoices" {
			t.Error("the assistant still offers an invoice tool")
		}
	}

	// A prerequisite that is off blocks switching a module on.
	conflict = e.expect(t, 409, "PUT", "/api/v1/modules/mahnwesen", office, on)
	if got := stringsOf(t, conflict, "modules"); conflict["reason"] != "module_prerequisite_inactive" || !slices.Equal(got, []string{"abrechnung"}) {
		t.Errorf("conflict names %v", got)
	}
	e.expect(t, 200, "PUT", "/api/v1/modules/abrechnung", office, on)
	e.expect(t, 200, "PUT", "/api/v1/modules/mahnwesen", office, on)
	e.expect(t, 200, "GET", "/api/v1/dunning", office, nil)
	e.expect(t, 200, "GET", "/api/v1/invoices", office, nil)
	if got := e.scalar(t, `SELECT array_to_string(disabled_modules, ',') FROM tenants WHERE id=$1`, fx.ID); got != "buchhaltungsexport" {
		t.Errorf("disabled_modules %q", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='module'`, fx.ID); n != "5" {
		t.Errorf("%s module changes audited, want 5", n)
	}
}

func TestModuleOfAnotherTenantStaysOn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/modules/webhooks", fx.Tokens["office"], map[string]any{"enabled": false})
	e.expect(t, 404, "GET", "/api/v1/webhooks", fx.Tokens["office"], nil)
	e.expect(t, 200, "GET", "/api/v1/webhooks", other.Tokens["office"], nil)
}
