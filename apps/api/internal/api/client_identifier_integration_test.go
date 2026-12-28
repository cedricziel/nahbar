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

// Story: csv-import: Kennung importieren
// Story: csv-import: Kennung im Import zu lang
func TestCsvImportTakesTheIdentifier(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	file := func(identifier string) map[string]any {
		return importPayload("kunden.csv", "Nachname;Vorname;Geburtsdatum;Kundenkennung\n"+
			"Kennt;Karla;01.02.1940;"+identifier+"\nOhne;Otto;02.02.1940;\n", nil, "")
	}

	refused := e.expect(t, 200, "POST", "/api/v1/import/clients/preview", office, file(strings.Repeat("ü", 101)))
	issues := importErrors(t, refused)
	if len(issues) != 1 || issues[0]["column"] != "Kundenkennung" || issues[0]["reason"] != identifierLengthMessage {
		t.Fatalf("issues = %v", issues)
	}

	e.expect(t, 200, "POST", "/api/v1/import/clients", office, file("K-0017"))
	if got := e.scalar(t, `SELECT string_agg(last_name || '=' || identifier, ',' ORDER BY last_name) FROM clients
		WHERE tenant_id=$1 AND last_name IN ('Kennt','Ohne')`, fx.ID); got != "Kennt=K-0017,Ohne=" {
		t.Errorf("imported identifiers = %s", got)
	}
}
