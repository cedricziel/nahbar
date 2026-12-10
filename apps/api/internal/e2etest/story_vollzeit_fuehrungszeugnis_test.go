//go:build e2e

package e2etest

import (
	"bytes"
	"net/http"
	"testing"
)

// Scenarios of openspec/changes/vollzeit-und-fuehrungszeugnis: full time at 39.5 hours and the police certificate as a file.
// "Frühere Vorgabe 40 wird 39,5" is a migration test (internal/db) and "Frühere Einsicht bleibt sichtbar"
// needs a row only the table owner can write, so it is an integration test (internal/api).
func TestStoriesVollzeitUndFuehrungszeugnis(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{'x'}, 64)...)

	// Story: mitarbeiter-erfassung: Vollzeit ab 39,5 Stunden
	t.Run("Vollzeit ab 39,5 Stunden", func(t *testing.T) {
		tenant := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
		if tenant["fullTimeWeeklyHours"] != 39.5 {
			t.Fatalf("the tenant shows %v full-time hours, want 39.5", tenant["fullTimeWeeklyHours"])
		}
		for hours, want := range map[float64]string{39.5: "full_time", 39: "part_time"} {
			id, employee := createStoryEmployee(t, office)
			employee["weeklyHours"] = hours
			got := office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee).object(t)
			if got["employmentType"] != want {
				t.Errorf("%v h is %v, want %s", hours, got["employmentType"], want)
			}
		}
	})

	// Story: mitarbeiter-dokumente: Führungszeugnis als Datei ablegen
	t.Run("Führungszeugnis als Datei ablegen", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		res := uploadDocument(t, office, id, map[string]string{"kind": "fuehrungszeugnis", "checkedOn": "2026-01-10"}, "Führungszeugnis.pdf", pdf)
		if res.status != http.StatusCreated {
			t.Fatalf("upload: %d %s", res.status, res.body)
		}
		items := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id+"/documents", nil).items(t)
		if len(items) != 1 || items[0]["hasFile"] != true || items[0]["seenOnly"] != false || items[0]["dueOn"] != "2028-01-10" {
			t.Fatalf("documents = %v, want one certificate with file and resubmission on 2028-01-10", items)
		}
		office.mustDocument(t, "/api/v1/employees/"+id+"/documents/"+items[0]["id"].(string), "application/pdf", "%PDF")
	})

	// Story: mitarbeiter-dokumente: Führungszeugnis ohne Datei
	t.Run("Führungszeugnis ohne Datei", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		res := office.must(t, http.StatusUnprocessableEntity, "POST", "/api/v1/employees/"+id+"/documents",
			map[string]any{"kind": "fuehrungszeugnis", "checkedOn": "2026-01-10"}).object(t)
		if res["fields"].(map[string]any)["file"] != "required" {
			t.Errorf("answer = %v, want a field error at the file", res)
		}
		if n := len(office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id+"/documents", nil).items(t)); n != 0 {
			t.Errorf("%d documents stored", n)
		}
	})

	// Story: mitarbeiter-dokumente: Ohne Datei bei anderer Art
	t.Run("Ohne Datei bei anderer Art", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		res := office.must(t, http.StatusUnprocessableEntity, "POST", "/api/v1/employees/"+id+"/documents",
			map[string]any{"kind": "erste_hilfe", "checkedOn": "2026-01-10"}).object(t)
		if res["fields"].(map[string]any)["file"] != "required" {
			t.Errorf("answer = %v, want a field error at the file", res)
		}
	})
}
