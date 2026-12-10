package api

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const choicesPath = "/api/v1/settings/client-choices/"

// choiceLabels lists the labels of a list as the dialog gets them: the
// active entries only.
func choiceLabels(t *testing.T, e *itEnv, token, kind string) []string {
	t.Helper()
	return labelsOf(e.expect(t, http.StatusOK, "GET", choicesPath+kind+"?active=true", token, nil))
}

func labelsOf(answer map[string]any) []string {
	labels := []string{}
	for _, item := range answer["items"].([]any) {
		labels = append(labels, item.(map[string]any)["label"].(string))
	}
	return labels
}

// keepAll turns the items of a list answer into the body that saves it again.
func keepAll(answer map[string]any) []map[string]any {
	items := []map[string]any{}
	for _, item := range answer["items"].([]any) {
		entry := item.(map[string]any)
		items = append(items, map[string]any{"id": entry["id"], "label": entry["label"], "active": entry["active"]})
	}
	return items
}

// Story: erstgespraech: Vorgaben für neue Mandanten
func TestClientChoiceListsCarryTheDefaults(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for kind, want := range map[string][]string{
		"task":     {"Saugen", "Wischen", "Bad", "Fenster", "Küche"},
		"health":   {"insulinpflichtig / Unterzuckerung möglich", "immobil", "dement"},
		"referral": {"Pflegekasse", "Pflegeberatung", "Hausarzt", "Angehörige oder Bekannte", "Internet", "Zeitung", "Sonstiges"},
	} {
		if got := choiceLabels(t, e, fx.Tokens["office"], kind); !reflect.DeepEqual(got, want) {
			t.Errorf("Liste %s = %v, erwartet %v", kind, got, want)
		}
	}
	first := e.expect(t, http.StatusOK, "GET", choicesPath+"task", fx.Tokens["office"], nil)["items"].([]any)[0].(map[string]any)
	if first["id"] == nil || first["active"] != true || first["position"] != float64(1) {
		t.Errorf("Eintrag %v trägt keine Kennung, Aktiv-Kennzeichen und Reihenfolge", first)
	}
	e.expect(t, http.StatusNotFound, "GET", choicesPath+"unknown", fx.Tokens["office"], nil)
	e.expect(t, http.StatusNotFound, "PUT", choicesPath+"unknown", fx.Tokens["office"], map[string]any{"items": []any{}})
}

// Story: erstgespraech: Aufgabenliste erweitern
func TestTaskListGrowsAndRefusesADuplicate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	list := func() map[string]any { return e.expect(t, http.StatusOK, "GET", choicesPath+"task", office, nil) }

	items := append(keepAll(list()), map[string]any{"label": "Einkaufen"})
	saved := e.expect(t, http.StatusOK, "PUT", choicesPath+"task", office, map[string]any{"items": items})
	want := []string{"Saugen", "Wischen", "Bad", "Fenster", "Küche", "Einkaufen"}
	if got := labelsOf(saved); !reflect.DeepEqual(got, want) {
		t.Fatalf("Antwort des Speicherns %v, erwartet %v", got, want)
	}
	if got := choiceLabels(t, e, office, "task"); !reflect.DeepEqual(got, want) {
		t.Fatalf("der Kundendialog bietet %v an, erwartet %v", got, want)
	}

	// A second entry that differs in case only is refused, as a new one and as a rename.
	for name, body := range map[string][]map[string]any{
		"neu":          append(keepAll(list()), map[string]any{"label": "einkaufen"}),
		"umbenannt":    renamed(keepAll(list()), "Bad", "EINKAUFEN"),
		"mit Rand":     append(keepAll(list()), map[string]any{"label": "  Einkaufen "}),
		"in der Bitte": append(keepAll(list()), map[string]any{"label": "Neu"}, map[string]any{"label": "neu"}),
	} {
		answer := e.expect(t, http.StatusUnprocessableEntity, "PUT", choicesPath+"task", office, map[string]any{"items": body})
		messages, _ := answer["messages"].(map[string]any)
		duplicate := false
		for field, message := range messages {
			if strings.HasPrefix(field, "items[") && strings.HasSuffix(field, "].label") && message == "Diesen Eintrag gibt es schon." {
				duplicate = true
			}
		}
		if !duplicate {
			t.Errorf("%s: Antwort %v, erwartet die Meldung „Diesen Eintrag gibt es schon.“ an einem Eintrag", name, answer)
		}
	}
	if got := choiceLabels(t, e, office, "task"); !reflect.DeepEqual(got, want) {
		t.Fatalf("eine abgelehnte Eingabe hat die Liste verändert: %v", got)
	}

	// The same text may stand in another list.
	e.expect(t, http.StatusOK, "PUT", choicesPath+"health", office, map[string]any{
		"items": append(keepAll(e.expect(t, http.StatusOK, "GET", choicesPath+"health", office, nil)), map[string]any{"label": "Einkaufen"})})
}

func renamed(items []map[string]any, from, to string) []map[string]any {
	for _, item := range items {
		if item["label"] == from {
			item["label"] = to
		}
	}
	return items
}

func TestChoiceListEntriesAreRenamedSortedAndRemoved(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	items := keepAll(e.expect(t, http.StatusOK, "GET", choicesPath+"referral", office, nil))

	// Zeitung moves to the front, Internet is renamed, Hausarzt is removed.
	var next []map[string]any
	for _, item := range items {
		switch item["label"] {
		case "Zeitung":
			next = append([]map[string]any{item}, next...)
		case "Hausarzt":
		case "Internet":
			item["label"] = "Internet und soziale Medien"
			next = append(next, item)
		default:
			next = append(next, item)
		}
	}
	e.expect(t, http.StatusOK, "PUT", choicesPath+"referral", office, map[string]any{"items": next})
	want := []string{"Zeitung", "Pflegekasse", "Pflegeberatung", "Angehörige oder Bekannte", "Internet und soziale Medien", "Sonstiges"}
	if got := choiceLabels(t, e, office, "referral"); !reflect.DeepEqual(got, want) {
		t.Fatalf("Herkunft = %v, erwartet %v", got, want)
	}
	for _, bad := range []map[string]any{{"label": ""}, {"label": "   "}, {"label": strings.Repeat("ä", 201)}, {"id": "nicht-vorhanden", "label": "X"},
		{"id": "00000000-0000-0000-0000-000000000000", "label": "X"}} {
		e.expect(t, http.StatusUnprocessableEntity, "PUT", choicesPath+"referral", office, map[string]any{"items": []any{bad}})
	}
}

// Story: erstgespraech: Eintrag deaktivieren
func TestDeactivatedEntryStaysAtTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	client := "/api/v1/clients/" + fx.ClientID
	e.expect(t, http.StatusOK, "PUT", client, office, map[string]any{"tasks": []string{"Saugen", "Fenster"}, "healthNotes": []string{"immobil"}})

	items := keepAll(e.expect(t, http.StatusOK, "GET", choicesPath+"task", office, nil))
	for _, item := range items {
		if item["label"] == "Fenster" {
			item["active"] = false
		}
	}
	e.expect(t, http.StatusOK, "PUT", choicesPath+"task", office, map[string]any{"items": items})

	if got := choiceLabels(t, e, office, "task"); !reflect.DeepEqual(got, []string{"Saugen", "Wischen", "Bad", "Küche"}) {
		t.Fatalf("der Kundendialog bietet %v an, „Fenster“ darf nicht mehr dabei sein", got)
	}
	all := e.expect(t, http.StatusOK, "GET", choicesPath+"task", office, nil)
	var window map[string]any
	for _, item := range all["items"].([]any) {
		if entry := item.(map[string]any); entry["label"] == "Fenster" {
			window = entry
		}
	}
	if window == nil || window["active"] != false {
		t.Fatalf("die Einstellungen zeigen „Fenster“ nicht als deaktiviert: %v", window)
	}
	if got := e.expect(t, http.StatusOK, "GET", client, office, nil)["tasks"]; !reflect.DeepEqual(got, []any{"Saugen", "Fenster"}) {
		t.Fatalf("bei der Kundin stehen die Aufgaben %v, erwartet Saugen und Fenster", got)
	}

	// Renaming and removing leave the stored choice as well.
	items = keepAll(all)
	var kept []map[string]any
	for _, item := range items {
		if item["label"] == "Saugen" {
			item["label"] = "Staubsaugen"
		}
		if item["label"] != "Fenster" {
			kept = append(kept, item)
		}
	}
	e.expect(t, http.StatusOK, "PUT", choicesPath+"task", office, map[string]any{"items": kept})
	if got := e.expect(t, http.StatusOK, "GET", client, office, nil)["tasks"]; !reflect.DeepEqual(got, []any{"Saugen", "Fenster"}) {
		t.Fatalf("nach Umbenennen und Entfernen stehen bei der Kundin %v", got)
	}
	// A client who has a deactivated entry can be saved with it.
	e.expect(t, http.StatusOK, "PUT", client, office, map[string]any{"tasks": []string{"Saugen", "Fenster"}, "notes": "Büro"})
}

func TestChoiceListNamesCanBeSwapped(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	items := keepAll(e.expect(t, http.StatusOK, "GET", choicesPath+"task", office, nil))
	// Saugen and Wischen swap their texts, "Bad" gives its name to a new entry.
	for _, item := range items {
		switch item["label"] {
		case "Saugen":
			item["label"] = "Wischen"
		case "Wischen":
			item["label"] = "Saugen"
		case "Bad":
			item["label"] = "Badezimmer"
		}
	}
	items = append(items, map[string]any{"label": "bad"})
	e.expect(t, http.StatusOK, "PUT", choicesPath+"task", office, map[string]any{"items": items})
	want := []string{"Wischen", "Saugen", "Badezimmer", "Fenster", "Küche", "bad"}
	if got := choiceLabels(t, e, office, "task"); !reflect.DeepEqual(got, want) {
		t.Fatalf("nach dem Tausch %v, erwartet %v", got, want)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM client_choice_lists WHERE tenant_id=$1 AND label LIKE '~%'`, fx.ID); got != "0" {
		t.Fatalf("%s Einträge blieben geparkt", got)
	}
}

func TestClientChoiceListsAreForStaffOnly(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	body := map[string]any{"items": []map[string]any{{"label": "Nur bei A"}}}

	for role, write := range map[string]int{"office": http.StatusOK, "pdl": http.StatusOK, "teamlead": http.StatusForbidden, "field": http.StatusForbidden, "client": http.StatusForbidden} {
		e.expect(t, map[bool]int{true: http.StatusOK, false: http.StatusForbidden}[role != "field" && role != "client"], "GET", choicesPath+"task", a.Tokens[role], nil)
		e.expect(t, write, "PUT", choicesPath+"task", a.Tokens[role], body)
	}
	if got := choiceLabels(t, e, b.Tokens["office"], "task"); !reflect.DeepEqual(got, []string{"Saugen", "Wischen", "Bad", "Fenster", "Küche"}) {
		t.Fatalf("die Liste des anderen Mandanten wurde verändert: %v", got)
	}
	idOfB := e.expect(t, http.StatusOK, "GET", choicesPath+"task", b.Tokens["office"], nil)["items"].([]any)[0].(map[string]any)["id"]
	e.expect(t, http.StatusUnprocessableEntity, "PUT", choicesPath+"task", a.Tokens["office"],
		map[string]any{"items": []map[string]any{{"id": idOfB, "label": "Übernommen"}}})
}
