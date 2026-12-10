//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

// The journey of the deploy milestone of the change kunden-erstgespraech:
// Matthias holds the Erstgespräch with a new client (the first row of his
// sample data, testdata/matthias) and writes the checklist into Nahbar. The
// steps follow the scenarios of the capability erstgespraech.

// intakeKeys are the fields of the Erstgespräch in the API.
var intakeKeys = []string{
	"billingEmail", "directions", "homeCareService", "homeCareServiceName", "gpName", "gpPhone",
	"tasks", "tasksNote", "agreements", "healthNotes", "healthNote", "referral", "referralNote", "insuranceKind",
}

// intakeOf cuts the Erstgespräch out of a client.
func intakeOf(client map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range intakeKeys {
		out[key] = client[key]
	}
	return out
}

// firstSampleClient is the first client of Matthias' sample data as the form
// sends it, under an E2E name so the journey can be told from the demo data.
func firstSampleClient(t *testing.T) map[string]any {
	t.Helper()
	row := sampleRows(t, "kunden-windows1252.csv")[0]
	client := newStoryClient()
	client["lastName"] = "Erstgespräch " + rand.Text()[:8]
	client["birthDate"] = isoDay(row["Geburtsdatum"])
	client["street"], client["zip"], client["city"] = row["Straße / Hausnummer"], row["PLZ"], row["Ort"]
	// Not the insurance number: the sample import would refuse the client as a duplicate.
	client["phone"] = row["Telefon Kunde"]
	client["careLevel"] = 3
	return client
}

func TestJourneyErstgespraech(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	body := firstSampleClient(t)
	client := createStoryClient(t, office, body)
	clientID := client["id"].(string)
	path := "/api/v1/clients/" + clientID

	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	// save sends the client with the given Erstgespräch fields on top of the sample data.
	save := func(t *testing.T, want int, fields map[string]any) response {
		t.Helper()
		next := map[string]any{}
		for key, value := range body {
			next[key] = value
		}
		for key, value := range fields {
			next[key] = value
		}
		return office.must(t, want, "PUT", path, next)
	}

	// Story: erstgespraech: Erstgespräch erfassen
	step("Erstgespräch erfassen", func(t *testing.T) {
		want := map[string]any{
			"billingEmail": "", "directions": "", "homeCareService": "yes", "homeCareServiceName": "Pflegedienst Sonnenschein",
			"gpName": "", "gpPhone": "", "tasks": []any{"Saugen", "Bad"}, "tasksNote": "Blumen gießen",
			"agreements": "", "healthNotes": []any{"insulinpflichtig / Unterzuckerung möglich"}, "healthNote": "",
			"referral": "Pflegeberatung", "referralNote": "", "insuranceKind": "",
		}
		if before := intakeOf(office.must(t, http.StatusOK, "GET", path, nil).object(t)); before["homeCareService"] != "unknown" ||
			len(before["tasks"].([]any)) != 0 || before["referral"] != "" {
			t.Fatalf("ein neuer Kunde zeigt ein leeres Erstgespräch (unknown, keine Aufgaben), nicht: %v", before)
		}
		saved := save(t, http.StatusOK, want).object(t)
		if got := intakeOf(saved); !reflect.DeepEqual(got, want) {
			t.Fatalf("Antwort des Speicherns:\n got %v\nwant %v", got, want)
		}
		if got := intakeOf(office.must(t, http.StatusOK, "GET", path, nil).object(t)); !reflect.DeepEqual(got, want) {
			t.Fatalf("Kundenseite:\n got %v\nwant %v", got, want)
		}
		for _, item := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?query="+url.QueryEscape(body["lastName"].(string)), nil).items(t) {
			if item["id"] == clientID && !reflect.DeepEqual(intakeOf(item), want) {
				t.Fatalf("Kundenliste:\n got %v\nwant %v", intakeOf(item), want)
			}
		}
		if got := office.must(t, http.StatusOK, "GET", path, nil).object(t); got["firstName"] != body["firstName"] || got["street"] != body["street"] {
			t.Fatalf("das Erstgespräch hat die Stammdaten verändert: %v", got)
		}
	})

	// Story: erstgespraech: Ambulanter Dienst ohne Namen
	step("Ambulanter Dienst ohne Namen", func(t *testing.T) {
		answer := save(t, http.StatusUnprocessableEntity, map[string]any{
			"homeCareService": "no", "homeCareServiceName": "Pflegedienst Sonnenschein",
		}).object(t)
		if fields, _ := answer["fields"].(map[string]any); fields["homeCareServiceName"] == nil {
			t.Fatalf("422 ohne Fehler am Feld „Name des Dienstes“: %v", answer)
		}
		if got := office.must(t, http.StatusOK, "GET", path, nil).object(t); got["homeCareService"] != "yes" || got["homeCareServiceName"] != "Pflegedienst Sonnenschein" {
			t.Fatalf("die abgelehnte Eingabe hat den Kunden verändert: %v", intakeOf(got))
		}
		// "nein" ohne Namen ist gültig und leert den gespeicherten Namen.
		save(t, http.StatusOK, map[string]any{"homeCareService": "no"})
		if got := office.must(t, http.StatusOK, "GET", path, nil).object(t); got["homeCareService"] != "no" || got["homeCareServiceName"] != "" {
			t.Fatalf("nach „nein“: %v", intakeOf(got))
		}
	})

	// Story: erstgespraech: Ungültige Rechnungs-E-Mail
	step("Ungültige Rechnungs-E-Mail", func(t *testing.T) {
		answer := save(t, http.StatusUnprocessableEntity, map[string]any{"billingEmail": "rechnung-at-beispiel.de"}).object(t)
		if messages, _ := answer["messages"].(map[string]any); messages["billingEmail"] == nil {
			t.Fatalf("422 ohne deutsche Meldung am Feld „E-Mail für Rechnungen“: %v", answer)
		}
		save(t, http.StatusOK, map[string]any{"billingEmail": "rechnung@beispiel.de"})
	})
}
