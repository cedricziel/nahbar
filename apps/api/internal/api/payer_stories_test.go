package api

import (
	"strings"
	"testing"
)

func payerBudgetsBody(payment string) map[string]any {
	out := map[string]any{}
	for _, budget := range payerBudgets {
		out[budget] = map[string]any{"payment": payment, "dispatch": "post"}
	}
	return out
}

func budgetOf(t *testing.T, payer map[string]any, budget string) map[string]any {
	t.Helper()
	budgets, _ := payer["budgets"].(map[string]any)
	choice, ok := budgets[budget].(map[string]any)
	if !ok {
		t.Fatalf("no budget %s in %v", budget, payer)
	}
	return choice
}

func TestStoriesKassenstammdaten(t *testing.T) {
	e := newMDEnv(t)

	// Story: kassenstammdaten: Kasse anlegen
	t.Run("Kasse anlegen", func(t *testing.T) {
		created := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{
			"name": " AOK Musterland ", "type": "pflegekasse", "ikNumber": "100000001",
			"street": "Kassenstraße 1", "zip": "58553", "city": "Halver", "phone": "02353 000010",
			"notes": "Rechnungen gesammelt schicken",
			"contacts": []any{
				map[string]any{"name": "Erika Beispiel", "phone": "02353 000012", "main": true},
				map[string]any{"name": "Max Beispiel", "responsibility": "Verhinderungspflege", "email": "max@kasse.example"},
			},
		}).want(t, 201).Body
		id := created["id"].(string)
		for _, budget := range payerBudgets {
			if got := budgetOf(t, created, budget); got["payment"] != "self" || got["dispatch"] != "post" {
				t.Fatalf("budget %s of a new Pflegekasse = %v, want it to pay itself by post", budget, got)
			}
		}
		listed := false
		for _, item := range e.do("GET", "/api/v1/payers", mdOffice, nil).want(t, 200).Body["items"].([]any) {
			payer := item.(map[string]any)
			if _, leaks := payer["contacts"]; leaks {
				t.Fatalf("the list everyone may read names contacts: %v", payer)
			}
			listed = listed || payer["id"] == id && payer["name"] == "AOK Musterland" && payer["active"] == true
		}
		if !listed {
			t.Fatal("the new payer is not in the list")
		}
		detail := e.do("GET", "/api/v1/payers/"+id, mdOffice, nil).want(t, 200).Body
		contacts := detail["contacts"].([]any)
		if len(contacts) != 2 || contacts[0].(map[string]any)["main"] != true || detail["notes"] != "Rechnungen gesammelt schicken" {
			t.Fatalf("detail = %v", detail)
		}
		client := mdClientPayload(id)
		e.do("POST", "/api/v1/clients", mdOffice, client).want(t, 201)
		if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity='payer' AND entity_id=$1 AND op='create'`, id); n != "1" {
			t.Fatalf("history entries of the new payer = %s, want 1", n)
		}
	})

	// Story: kassenstammdaten: Kasse mit Kunden löschen
	t.Run("Kasse mit Kunden löschen", func(t *testing.T) {
		id := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": "Kasse Mitte", "type": "pflegekasse"}).want(t, 201).Body["id"].(string)
		for i := range 3 {
			client := mdClientPayload(id)
			client["insuranceNumber"] = "B12345678" + itoa(i)
			e.do("POST", "/api/v1/clients", mdOffice, client).want(t, 201)
		}
		refused := e.do("DELETE", "/api/v1/payers/"+id, mdOffice, nil).want(t, 409).Body
		if refused["reason"] != "payer_in_use" || !strings.Contains(refused["message"].(string), "deaktivieren") {
			t.Fatalf("refusal = %v, want it to point to deactivating", refused)
		}
		if active := e.scalar(t, `SELECT active::text FROM payers WHERE id=$1`, id); active != "true" {
			t.Fatal("a refused delete deactivated the payer")
		}
		off := e.do("PUT", "/api/v1/payers/"+id, mdOffice, map[string]any{"name": "Kasse Mitte", "type": "pflegekasse", "active": false}).want(t, 200).Body
		if off["active"] != false {
			t.Fatalf("deactivated payer = %v", off)
		}
	})
}

func TestPayerDeleteRemovesOnlyUnusedPayers(t *testing.T) {
	e := newMDEnv(t)
	office := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": "Abrechnungsstelle Nord", "type": "other"}).want(t, 201).Body["id"].(string)
	budgets := payerBudgetsBody("none")
	budgets["verhinderung"] = map[string]any{"payment": "other", "recipientId": office, "dispatch": "post"}
	payer := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": "AOK Musterland", "type": "pflegekasse", "budgets": budgets}).want(t, 201).Body
	if got := budgetOf(t, payer, "verhinderung"); got["recipientId"] != office {
		t.Fatalf("verhinderung = %v", got)
	}
	e.do("DELETE", "/api/v1/payers/"+office, mdOffice, nil).want(t, 409)
	e.do("DELETE", "/api/v1/payers/"+payer["id"].(string), mdOffice, nil).want(t, 200)
	e.do("DELETE", "/api/v1/payers/"+office, mdOffice, nil).want(t, 200)
	e.do("DELETE", "/api/v1/payers/"+office, mdOffice, nil).want(t, 404)
}

func TestPayerBudgetsWaitForTheOffice(t *testing.T) {
	e := newMDEnv(t)
	body := map[string]any{"name": "Sozialamt Musterstadt", "type": "social_welfare"}
	created := e.do("POST", "/api/v1/payers", mdOffice, body).want(t, 201).Body
	if got := budgetOf(t, created, "entlastung"); got["payment"] != "" {
		t.Fatalf("a Sozialamt starts with %v, want no choice", got)
	}
	path := "/api/v1/payers/" + created["id"].(string)
	body["budgets"] = map[string]any{"entlastung": map[string]any{"payment": ""}}
	e.do("PUT", path, mdOffice, body).want(t, 422).field(t, "budgets.entlastung.payment")
	body["budgets"] = payerBudgetsBody("none")
	e.do("PUT", path, mdOffice, body).want(t, 200)
	delete(body, "budgets")
	kept := e.do("PUT", path, mdOffice, body).want(t, 200).Body
	if got := budgetOf(t, kept, "umwandlung"); got["payment"] != "none" {
		t.Fatalf("an update without budgets changed them: %v", got)
	}
}

func TestPayerUpdateWithoutDetailsKeepsThem(t *testing.T) {
	e := newMDEnv(t)
	body := map[string]any{"name": "AOK Musterland", "type": "pflegekasse", "notes": "Notiz",
		"contacts": []any{map[string]any{"name": "Erika Beispiel"}}}
	path := "/api/v1/payers/" + e.do("POST", "/api/v1/payers", mdOffice, body).want(t, 201).Body["id"].(string)
	kept := e.do("PUT", path, mdOffice, map[string]any{"name": "AOK Musterland", "type": "pflegekasse", "phone": "1"}).want(t, 200).Body
	if kept["notes"] != "Notiz" || len(kept["contacts"].([]any)) != 1 || kept["phone"] != "1" {
		t.Fatalf("payer after an update by an older app = %v", kept)
	}
	cleared := e.do("PUT", path, mdOffice, map[string]any{"name": "AOK Musterland", "type": "pflegekasse", "notes": "", "contacts": []any{}}).want(t, 200).Body
	if cleared["notes"] != "" || len(cleared["contacts"].([]any)) != 0 {
		t.Fatalf("cleared payer = %v", cleared)
	}
}

func TestPayerRules(t *testing.T) {
	e := newMDEnv(t)
	stelle := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": "Stelle", "type": "other"}).want(t, 201).Body["id"].(string)
	off := e.do("POST", "/api/v1/payers", mdOffice, map[string]any{"name": "Alt", "type": "other", "active": false}).want(t, 201).Body["id"].(string)
	verhinderung := func(choice map[string]any) map[string]any {
		return map[string]any{"budgets": map[string]any{"verhinderung": choice}}
	}
	other := func(id any, dispatch string) map[string]any {
		return verhinderung(map[string]any{"payment": "other", "recipientId": id, "dispatch": dispatch})
	}
	for name, c := range map[string]struct {
		body  map[string]any
		field string
	}{
		"unknown payment":           {verhinderung(map[string]any{"payment": "maybe"}), "budgets.verhinderung.payment"},
		"unknown dispatch":          {verhinderung(map[string]any{"payment": "self", "dispatch": "fax"}), "budgets.verhinderung.dispatch"},
		"unknown budget":            {map[string]any{"budgets": map[string]any{"tagespflege": map[string]any{"payment": "self"}}}, "budgets.tagespflege"},
		"other without recipient":   {other(nil, "post"), "budgets.verhinderung.recipientId"},
		"recipient of a stranger":   {other(e.other.PayerID, "post"), "budgets.verhinderung.recipientId"},
		"inactive recipient":        {other(off, "post"), "budgets.verhinderung.recipientId"},
		"recipient without address": {other(stelle, "email"), "budgets.verhinderung.dispatch"},
		"own e-mail missing":        {verhinderung(map[string]any{"payment": "self", "dispatch": "email"}), "email"},
		"contact without name":      {map[string]any{"contacts": []any{map[string]any{"phone": "1"}}}, "contacts[0].name"},
		"contact with bad e-mail":   {map[string]any{"contacts": []any{map[string]any{"name": "A", "email": "x"}}}, "contacts[0].email"},
		"two main contacts":         {map[string]any{"contacts": []any{map[string]any{"name": "A", "main": true}, map[string]any{"name": "B", "main": true}}}, "contacts"},
	} {
		t.Run(name, func(t *testing.T) {
			c.body["name"], c.body["type"] = "Kasse", "pflegekasse"
			e.do("POST", "/api/v1/payers", mdOffice, c.body).want(t, 422).field(t, c.field)
		})
	}

	t.Run("an address in use by e-mail stays", func(t *testing.T) {
		path := "/api/v1/payers/" + stelle
		stored := map[string]any{"name": "Stelle", "type": "other", "email": "stelle@kasse.example"}
		e.do("PUT", path, mdOffice, stored).want(t, 200)
		body := other(stelle, "email")
		body["name"], body["type"] = "Kasse", "pflegekasse"
		id := e.do("POST", "/api/v1/payers", mdOffice, body).want(t, 201).Body["id"].(string)
		e.do("PUT", path, mdOffice, map[string]any{"name": "Stelle", "type": "other"}).want(t, 422).field(t, "email")
		self := other(id, "post")
		self["name"], self["type"] = "Kasse", "pflegekasse"
		e.do("PUT", "/api/v1/payers/"+id, mdOffice, self).want(t, 422).field(t, "budgets.verhinderung.recipientId")
	})
}

func TestPayerContactsStayInTheOfficeAndTheTenant(t *testing.T) {
	e := newMDEnv(t)
	path := "/api/v1/payers/" + e.fx.PayerID
	for _, role := range []string{mdOffice, mdPDL, "teamlead"} {
		e.do("GET", path, role, nil).want(t, 200)
	}
	for _, role := range []string{mdField, "client"} {
		e.do("GET", path, role, nil).want(t, 403)
	}
	e.do("GET", path, mdOtherTeam, nil).want(t, 404)
	body := map[string]any{"name": "Fremd", "type": "other"}
	e.do("PUT", path, mdOtherTeam, body).want(t, 404)
	e.do("DELETE", path, mdOtherTeam, nil).want(t, 404)
	for _, role := range []string{"teamlead", mdField, "client"} {
		e.do("POST", "/api/v1/payers", role, body).want(t, 403)
		e.do("PUT", path, role, body).want(t, 403)
		e.do("DELETE", path, role, nil).want(t, 403)
	}
}
