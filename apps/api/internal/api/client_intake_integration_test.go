package api

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// intakeKeys are the JSON fields of the Erstgespräch at a client.
var intakeKeys = []string{
	"billingEmail", "directions", "homeCareService", "homeCareServiceName", "gpName", "gpPhone",
	"tasks", "tasksNote", "agreements", "healthNotes", "healthNote", "referral", "referralNote", "insuranceKind",
	"advanceDirective", "advanceDirectivePlace",
}

// intakeBody is a complete Erstgespräch as Matthias saves it for Frau Meier.
func intakeBody() map[string]any {
	return map[string]any{
		"billingEmail": "rechnung@beispiel.de", "directions": "Hinterhaus, zweite Klingel von oben",
		"homeCareService": "yes", "homeCareServiceName": "Pflegedienst Sonnenschein",
		"gpName": "Dr. Weber", "gpPhone": "02353 123456",
		"tasks": []string{"Saugen", "Bad"}, "tasksNote": "Blumen gießen",
		"agreements": "Schlüssel beim Nachbarn", "healthNotes": []string{"insulinpflichtig / Unterzuckerung möglich"},
		"healthNote": "Frühstück vor der Spritze", "referral": "Pflegeberatung", "referralNote": "", "insuranceKind": "statutory",
		"advanceDirective": "yes", "advanceDirectivePlace": "beim Sohn",
	}
}

// clientWith is the client payload with the Erstgespräch merged in.
func clientWith(extra map[string]any) map[string]any {
	body := clientBody()
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func TestClientIntakeIsSavedAndReadBack(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	fresh := e.expect(t, http.StatusOK, "GET", path, office, nil)
	want := map[string]any{
		"billingEmail": "", "directions": "", "homeCareService": "unknown", "homeCareServiceName": "",
		"gpName": "", "gpPhone": "", "tasks": []any{}, "tasksNote": "", "agreements": "", "healthNotes": []any{},
		"healthNote": "", "referral": "", "referralNote": "", "insuranceKind": "",
		"advanceDirective": "unknown", "advanceDirectivePlace": "",
	}
	for _, key := range intakeKeys {
		if !reflect.DeepEqual(fresh[key], want[key]) {
			t.Errorf("frischer Kunde, %s = %#v, erwartet %#v", key, fresh[key], want[key])
		}
	}

	body := clientWith(intakeBody())
	saved := e.expect(t, http.StatusOK, "PUT", path, office, body)
	for key, value := range intakeBody() {
		got := saved[key]
		if list, ok := value.([]string); ok {
			value = toAny(list)
		}
		if !reflect.DeepEqual(got, value) {
			t.Errorf("nach dem Speichern, %s = %#v, erwartet %#v", key, got, value)
		}
	}

	// A save that only knows other fields keeps the Erstgespräch.
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"notes": "Büronotiz"})
	again := e.expect(t, http.StatusOK, "GET", path, office, nil)
	if again["agreements"] != "Schlüssel beim Nachbarn" || again["homeCareServiceName"] != "Pflegedienst Sonnenschein" {
		t.Errorf("Teiländerung hat das Erstgespräch verändert: %v", again)
	}

	// A new client takes the Erstgespräch with it.
	created := e.expect(t, http.StatusCreated, "POST", "/api/v1/clients", office, clientWith(intakeBody()))
	if created["directions"] != "Hinterhaus, zweite Klingel von oben" || created["insuranceKind"] != "statutory" {
		t.Errorf("neuer Kunde ohne Erstgespräch: %v", created)
	}

	// The list carries it for the office too, and the team lead may read it.
	listed := e.expect(t, http.StatusOK, "GET", "/api/v1/clients", fx.Tokens["teamlead"], nil)["items"].([]any)
	found := false
	for _, item := range listed {
		if c := item.(map[string]any); c["id"] == fx.ClientID {
			found = c["directions"] == "Hinterhaus, zweite Klingel von oben"
		}
	}
	if !found {
		t.Errorf("die Teamleitung sieht das Erstgespräch in der Kundenliste nicht")
	}
}

func toAny(list []string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}

func TestAdvanceDirectivePlaceNeedsYes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	for _, state := range []string{"no", "unknown"} {
		answer := e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, map[string]any{"advanceDirective": state, "advanceDirectivePlace": "beim Sohn"})
		if fields, _ := answer["fields"].(map[string]any); fields["advanceDirectivePlace"] == nil {
			t.Fatalf("%s mit Ort: %v, erwartet einen Fehler am Feld advanceDirectivePlace", state, answer)
		}
	}
	e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, map[string]any{"advanceDirective": "vielleicht"})
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"advanceDirective": "yes", "advanceDirectivePlace": "beim Sohn"})
	if got := e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"advanceDirective": "yes"}); got["advanceDirectivePlace"] != "beim Sohn" {
		t.Errorf("ein „ja“ ohne Ort hat ihn verloren: %v", got["advanceDirectivePlace"])
	}
	if got := e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"advanceDirective": "no"}); got["advanceDirectivePlace"] != "" {
		t.Errorf("bei „nein“ bleibt der Ort stehen: %v", got["advanceDirectivePlace"])
	}
}

// Story: erstgespraech: Ambulanter Dienst ohne Namen
func TestHomeCareServiceNameNeedsYes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	for _, state := range []string{"no", "unknown"} {
		answer := e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office,
			clientWith(map[string]any{"homeCareService": state, "homeCareServiceName": "Pflegedienst Sonnenschein"}))
		if fields, _ := answer["fields"].(map[string]any); fields["homeCareServiceName"] == nil {
			t.Fatalf("%s mit Namen: %v, erwartet einen Fehler am Feld homeCareServiceName", state, answer)
		}
		if messages, _ := answer["messages"].(map[string]any); messages["homeCareServiceName"] != "Den Namen des Dienstes gibt es nur bei „ja“." {
			t.Fatalf("%s mit Namen: Meldung %v", state, messages["homeCareServiceName"])
		}
	}
	if got := e.scalar(t, `SELECT home_care_service || '/' || home_care_service_name FROM clients WHERE id=$1`, fx.ClientID); got != "unknown/" {
		t.Fatalf("die abgelehnte Eingabe wurde gespeichert: %q", got)
	}
	e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/clients", office,
		clientWith(map[string]any{"homeCareService": "no", "homeCareServiceName": "X"}))

	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"homeCareService": "yes", "homeCareServiceName": "Pflegedienst Sonnenschein"})
	// Choosing "nein" and still sending the stored name is refused; only the
	// request that leaves the name out empties it.
	e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, map[string]any{"homeCareService": "no", "homeCareServiceName": "Pflegedienst Sonnenschein"})
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"homeCareService": "no"})
	if got := e.scalar(t, `SELECT home_care_service || '/' || home_care_service_name FROM clients WHERE id=$1`, fx.ClientID); got != "no/" {
		t.Fatalf("nach dem Wechsel auf nein: %q, erwartet no/", got)
	}
	e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, map[string]any{"homeCareService": "vielleicht"})
}

// Story: erstgespraech: Ungültige Rechnungs-E-Mail
func TestInvalidBillingEmailIsRefusedInGerman(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	for _, call := range []struct{ method, path string }{{"PUT", path}, {"POST", "/api/v1/clients"}} {
		answer := e.expect(t, http.StatusUnprocessableEntity, call.method, call.path, office,
			clientWith(map[string]any{"billingEmail": "rechnung-at-beispiel.de"}))
		if fields, _ := answer["fields"].(map[string]any); fields["billingEmail"] != "invalid" {
			t.Fatalf("%s: %v, erwartet billingEmail invalid", call.method, answer)
		}
		messages, _ := answer["messages"].(map[string]any)
		if messages["billingEmail"] != "Bitte eine gültige E-Mail-Adresse für Rechnungen eingeben." {
			t.Fatalf("%s: Meldung %v", call.method, messages["billingEmail"])
		}
	}
	if got := e.scalar(t, `SELECT billing_email FROM clients WHERE id=$1`, fx.ClientID); got != "" {
		t.Fatalf("die abgelehnte Adresse wurde gespeichert: %q", got)
	}
	e.expect(t, http.StatusOK, "PUT", path, office, clientWith(map[string]any{"billingEmail": "rechnung@beispiel.de"}))
	e.expect(t, http.StatusOK, "PUT", path, office, clientWith(map[string]any{"billingEmail": ""}))
}

func TestClientIntakeLimits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID
	many := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = "Eintrag " + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + string(rune('A'+i/26))
		}
		return out
	}
	long := func(n int) string { return strings.Repeat("ä", n) }

	refused := map[string]map[string]any{
		"directions":            {"directions": long(1001)},
		"tasksNote":             {"tasksNote": long(1001)},
		"agreements":            {"agreements": long(2001)},
		"healthNote":            {"healthNote": long(2001)},
		"gpName":                {"gpName": long(201)},
		"gpPhone":               {"gpPhone": long(51)},
		"referral":              {"referral": long(201)},
		"referralNote":          {"referral": "Sonstiges", "referralNote": long(201)},
		"insuranceKind":         {"insuranceKind": "beihilfe"},
		"tasks":                 {"tasks": many(31)},
		"healthNotes":           {"healthNotes": many(31)},
		"advanceDirectivePlace": {"advanceDirective": "yes", "advanceDirectivePlace": long(201)},
		"tasks entry":           {"tasks": []string{long(201)}},
		"tasks blank":           {"tasks": []string{"Saugen", "  "}},
		"tasks twice":           {"tasks": []string{"Saugen", "saugen"}},
	}
	for name, change := range refused {
		answer := e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, change)
		field := strings.Fields(name)[0]
		if fields, _ := answer["fields"].(map[string]any); fields[field] == nil {
			t.Errorf("%s: %v, erwartet einen Fehler am Feld %s", name, answer, field)
		}
	}
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{
		"directions": long(1000), "tasksNote": long(1000), "agreements": long(2000), "healthNote": long(2000),
		"gpName": long(200), "gpPhone": long(50), "referral": long(200), "tasks": many(30), "healthNotes": many(30),
	})

	// The note of "Sonstiges" only exists with "Sonstiges".
	e.expect(t, http.StatusUnprocessableEntity, "PUT", path, office, map[string]any{"referral": "Zeitung", "referralNote": "Anzeige"})
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"referral": "Sonstiges", "referralNote": "Nachbarin"})
	e.expect(t, http.StatusOK, "PUT", path, office, map[string]any{"referral": "Zeitung"})
	if got := e.scalar(t, `SELECT referral || '/' || referral_note FROM clients WHERE id=$1`, fx.ClientID); got != "Zeitung/" {
		t.Errorf("nach dem Wechsel von Sonstiges: %q, erwartet Zeitung/", got)
	}
}

// Story: erstgespraech: Kundin sieht das Erstgespräch nicht
func TestClientLoginGetsNoIntake(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, http.StatusOK, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], clientWith(intakeBody()))

	own := e.expect(t, http.StatusOK, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["client"], nil)
	if own["firstName"] != "Neu" {
		t.Fatalf("die Kundin sieht ihre Stammdaten nicht: %v", own)
	}
	listed := e.expect(t, http.StatusOK, "GET", "/api/v1/clients", fx.Tokens["client"], nil)["items"].([]any)
	if len(listed) != 1 {
		t.Fatalf("die Kundin sieht %d Kunden in der Liste, erwartet ihren", len(listed))
	}
	for name, answer := range map[string]map[string]any{"Kunde": own, "Liste": listed[0].(map[string]any)} {
		for _, key := range intakeKeys {
			if _, present := answer[key]; present {
				t.Errorf("%s der Kundin enthält %s", name, key)
			}
		}
	}
	// The wording of the answer is no hint either.
	e.expect(t, http.StatusForbidden, "GET", "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["client"], nil)
	e.expect(t, http.StatusForbidden, "GET", "/api/v1/clients", fx.Tokens["field"], nil)
}
