//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"reflect"
	"strings"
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

	// Story: erstgespraech: Änderungsverlauf
	step("Änderungsverlauf", func(t *testing.T) {
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		save(t, http.StatusOK, map[string]any{"agreements": "Schlüssel beim Nachbarn"})
		save(t, http.StatusOK, map[string]any{"agreements": "Schlüsselkasten am Eingang"})

		versions, _ := historyOf(t, office, "client", clientID)
		newest := versions[0]
		if newest["op"] != "update" || newest["actorUserId"] != me["id"] || !reflect.DeepEqual(fieldsOf(newest), []string{"agreements"}) {
			t.Fatalf("neueste Version = %v, erwartet eine Änderung von Matthias, die nur die Absprachen betrifft", newest)
		}
		if name, _ := newest["actorName"].(string); name == "" {
			t.Fatalf("der Änderungsverlauf nennt Matthias nicht: %v", newest)
		}
		detail := versionOf(t, office, "client", clientID, int(newest["version"].(float64)))
		if old, now := detail["previousState"].(map[string]any)["agreements"], detail["state"].(map[string]any)["agreements"]; old != "Schlüssel beim Nachbarn" || now != "Schlüsselkasten am Eingang" {
			t.Fatalf("alter und neuer Wert = %v / %v", old, now)
		}
	})
}

// fieldKeys are the fields of the Erstgespräch the field app gets with a visit;
// officeKeys stay in the office.
var (
	fieldKeys  = []string{"directions", "tasks", "tasksNote", "agreements", "healthNotes", "healthNote"}
	officeKeys = []string{"billingEmail", "homeCareService", "homeCareServiceName", "gpName", "gpPhone", "referral", "referralNote", "insuranceKind"}
)

// The visit side of the journey: what Petra sees of the Erstgespräch at her
// published visit, and nothing of a colleague's.
func TestJourneyErstgespraechImEinsatz(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	body := firstSampleClient(t)
	client := createStoryClient(t, office, body)
	clientID := client["id"].(string)
	directions, task := "Hinterhaus, zweite Klingel von oben", "Saugen"
	save := func(id string, fields map[string]any, base map[string]any) {
		t.Helper()
		next := map[string]any{}
		for key, value := range base {
			next[key] = value
		}
		for key, value := range fields {
			next[key] = value
		}
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, next)
	}
	save(clientID, map[string]any{
		"directions": directions, "tasks": []string{task, "Bad"}, "agreements": "Schlüssel beim Nachbarn",
		"healthNotes": []string{"insulinpflichtig / Unterzuckerung möglich"}, "careHints": "Hund im Haus",
		"homeCareService": "yes", "homeCareServiceName": "Pflegedienst Sonnenschein", "gpName": "Dr. Weber", "gpPhone": "02353 123456",
		"referral": "Pflegeberatung", "insuranceKind": "statutory", "billingEmail": "rechnung@beispiel.de",
	}, body)

	visitID := w.plan(t, clientID, w.petra.employeeID, "04:00", "04:30")["id"].(string)
	// A colleague's visit at another client, with an Erstgespräch of its own.
	otherBody := firstSampleClient(t)
	otherClient := createStoryClient(t, office, otherBody)["id"].(string)
	save(otherClient, map[string]any{"directions": "Zweiter Hof links", "tasks": []string{"Küche"}, "gpName": "Dr. Fremd"}, otherBody)
	foreign := w.plan(t, otherClient, w.employee(t, "Fremdes Team"), "04:00", "04:30")["id"].(string)
	w.publish(t, w.nicole)

	// Story: erstgespraech: Petra sieht das Erstgespräch im Einsatz
	t.Run("Petra sieht das Erstgespräch im Einsatz", func(t *testing.T) {
		check := func(name string, visit map[string]any) {
			t.Helper()
			if visit["directions"] != directions || visit["agreements"] != "Schlüssel beim Nachbarn" || visit["careHints"] != "Hund im Haus" ||
				!reflect.DeepEqual(visit["tasks"], []any{task, "Bad"}) ||
				!reflect.DeepEqual(visit["healthNotes"], []any{"insulinpflichtig / Unterzuckerung möglich"}) {
				t.Fatalf("%s: Erstgespräch fehlt: %v", name, visit)
			}
			for _, key := range officeKeys {
				if _, present := visit[key]; present {
					t.Fatalf("%s: %s ging an die Feld-App", name, key)
				}
			}
		}
		check("Einsatz", w.petra.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visitID, nil).object(t))
		check("Tagesplan", planFind(w.visits(t, w.petra), visitID))
		raw := string(w.petra.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visitID, nil).body)
		for _, secret := range []string{"Dr. Weber", "02353 123456", "Pflegeberatung", "Sonnenschein", "rechnung@beispiel.de"} {
			if strings.Contains(raw, secret) {
				t.Fatalf("die Feld-App bekommt %q", secret)
			}
		}
	})

	// Story: erstgespraech: Kein Erstgespräch für Fremde
	t.Run("Kein Erstgespräch für Fremde", func(t *testing.T) {
		res := w.petra.send(t, "GET", "/api/v1/visits/"+foreign, nil, nil)
		if res.status != http.StatusForbidden {
			t.Fatalf("fremder Einsatz: Status %d, erwartet 403: %s", res.status, res.body)
		}
		for _, leak := range []string{"Zweiter Hof links", "Küche", "Dr. Fremd", "directions", "tasks"} {
			if strings.Contains(string(res.body), leak) {
				t.Fatalf("die 403-Antwort enthält %q: %s", leak, res.body)
			}
		}
		if planFind(w.visits(t, w.petra), foreign) != nil {
			t.Fatal("der fremde Einsatz steht im Tagesplan")
		}
		w.petra.must(t, http.StatusForbidden, "GET", "/api/v1/clients/"+otherClient, nil)
	})
}
