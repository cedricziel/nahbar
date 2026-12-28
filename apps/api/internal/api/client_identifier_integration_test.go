package api

import (
	"strings"
	"testing"
)

// Story: kundenliste: Kennung erfassen
// Story: kundenliste: Kennung zu lang
// Story: kundenliste: Kennung bleibt im Büro
func TestClientIdentifier(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	body := clientBody()
	body["identifier"] = " Süd-17 "
	created := e.expect(t, 201, "POST", "/api/v1/clients", office, body)
	if created["identifier"] != "Süd-17" {
		t.Errorf("created identifier = %v", created["identifier"])
	}

	path := "/api/v1/clients/" + fx.ClientID
	longest := strings.Repeat("ü", 100)
	e.expect(t, 200, "PUT", path, office, map[string]any{"identifier": longest})
	e.expect(t, 200, "PUT", path, office, map[string]any{"notes": "Büronotiz"})
	if got := e.expect(t, 200, "GET", path, office, nil); got["identifier"] != longest || got["notes"] != "Büronotiz" {
		t.Errorf("after a partial update: identifier %v, notes %v", got["identifier"], got["notes"])
	}

	refused := e.expect(t, 422, "PUT", path, office, map[string]any{"identifier": longest + "ü"})
	messages, _ := refused["messages"].(map[string]any)
	if messages["identifier"] != "Die Kennung darf höchstens 100 Zeichen lang sein" {
		t.Errorf("422 = %v", refused)
	}

	if got := e.expect(t, 200, "GET", path, fx.Tokens["client"], nil); got["identifier"] != "" {
		t.Errorf("the client's own login sees the Kennung %v", got["identifier"])
	}
}
