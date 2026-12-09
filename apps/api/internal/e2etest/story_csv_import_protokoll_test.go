//go:build e2e

package e2etest

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// feedEvents lists the business events of the tenant-wide change log for one
// entity, newest first.
func feedEvents(t *testing.T, s *session, entity string) []map[string]any {
	t.Helper()
	var events []map[string]any
	for _, item := range s.must(t, http.StatusOK, "GET", "/api/v1/changes?entity="+entity+"&limit=100", nil).items(t) {
		if item["kind"] == "event" {
			events = append(events, item)
		}
	}
	return events
}

func TestStoriesImportProtokoll(t *testing.T) {
	// Story: csv-import: Import im Änderungsprotokoll
	t.Run("Import im Änderungsprotokoll", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		run := "E2E Protokoll " + rand.Text()[:6]
		seed := time.Now().UnixNano() % 900000000
		var rows [][]string
		for i := 1; i <= 40; i++ {
			rows = append(rows, []string{fmt.Sprintf("%s %d", run, i), "Kunde", "01.02.1940", fmt.Sprintf("a%09d", seed+int64(i))})
		}
		const file = "kunden-altsystem.csv"
		started := time.Now().Add(-time.Second)
		importRun(t, office, "clients", file,
			csvFile("Nachname;Vorname;Geb.-Datum;Versichertennummer", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum", "insuranceNumber": "Versichertennummer"}, "",
		).expectStatus(t, http.StatusOK)
		t.Cleanup(func() {
			for _, client := range clientsNamed(t, office, run) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+client["id"].(string), map[string]any{"status": "ended"})
			}
		})

		var event map[string]any
		for _, e := range feedEvents(t, office, "client") {
			if e["action"] == "import" && parseTime(t, e["at"]).After(started) {
				event = e
				break
			}
		}
		if event == nil {
			t.Fatal("the change log shows no import event for clients")
		}
		after := event["after"].(map[string]any)
		if event["actorUserId"] != me["id"] || after["fileName"] != file || after["rows"] != float64(40) {
			t.Fatalf("import event = actor %v, after %v, want %v, %s and 40 rows", event["actorUserId"], after, me["id"], file)
		}
		raw, _ := json.Marshal(event)
		// The import stores the insurance number upper-cased, so both spellings count.
		insurance := fmt.Sprintf("a%09d", seed+1)
		for _, personal := range []string{run, insurance, strings.ToUpper(insurance)} {
			if strings.Contains(string(raw), personal) {
				t.Fatalf("the import event repeats %q: %s", personal, raw)
			}
		}
	})
}
