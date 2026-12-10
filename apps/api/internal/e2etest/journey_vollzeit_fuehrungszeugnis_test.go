//go:build e2e

package e2etest

import (
	"bytes"
	"net/http"
	"testing"
)

// The journey of the deploy milestone of the change
// vollzeit-und-fuehrungszeugnis, walked as one story through the public API:
// Matthias' tenant counts full time from 39.5 hours. He takes Sandra
// Hoffmeister from his workbook, who works 26 hours and is part time, and
// raises her to 39.5 hours: full time. He files her police certificate as a PDF
// and fails to file it without a file. The certificate comes up in a few weeks
// and the employee shows in the filter "Wiedervorlage fällig"; Nicole, the team
// lead, sees the warning but no file.
// It carries no "Story:" tag: the scenarios it touches are tagged on
// TestStoriesVollzeitUndFuehrungszeugnis and the finer tests of internal/api.
func TestJourneyVollzeitUndFuehrungszeugnis(t *testing.T) {
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{'x'}, 64)...)

	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)

	var sample map[string]string
	for _, row := range sampleRows(t, "mitarbeiterinnen-windows1252.csv") {
		if row["Nachname"] == "Hoffmeister" {
			sample = row
		}
	}
	if sample == nil {
		t.Fatal("the sample workbook has no row for Hoffmeister")
	}
	if sample["Wochenstunden"] != "26" {
		t.Fatalf("Sandra works %s hours in the sample workbook, the journey expects 26", sample["Wochenstunden"])
	}

	if got := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)["fullTimeWeeklyHours"]; got != 39.5 {
		t.Fatalf("the tenant counts full time from %v hours, want 39.5", got)
	}

	id, employee := createStoryEmployee(t, office)
	employee["weeklyHours"] = 26
	if got := office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee).object(t)["employmentType"]; got != "part_time" {
		t.Fatalf("26 hours are %v, want part_time", got)
	}
	employee["weeklyHours"] = 39.5
	if got := office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee).object(t)["employmentType"]; got != "full_time" {
		t.Fatalf("39.5 hours are %v, want full_time", got)
	}
	employee["weeklyHours"] = 39
	if got := office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee).object(t)["employmentType"]; got != "part_time" {
		t.Fatalf("39 hours are %v, want part_time", got)
	}

	// Without a file the certificate is refused and nothing is stored.
	documents := "/api/v1/employees/" + id + "/documents"
	checked := localToday().AddDate(-2, 0, 20)
	refused := office.must(t, http.StatusUnprocessableEntity, "POST", documents, map[string]any{"kind": "fuehrungszeugnis", "checkedOn": day(checked)}).object(t)
	if refused["fields"].(map[string]any)["file"] != "required" {
		t.Errorf("the refusal = %v, want a field error at the file", refused)
	}
	if n := len(office.must(t, http.StatusOK, "GET", documents, nil).items(t)); n != 0 {
		t.Fatalf("%d documents stored after the refusal", n)
	}

	// With a file it is stored, and its resubmission comes up in about 20 days.
	filed := uploadDocument(t, office, id, map[string]string{"kind": "fuehrungszeugnis", "checkedOn": day(checked)},
		"Führungszeugnis "+sample["Nachname"]+".pdf", pdf)
	if filed.status != http.StatusCreated {
		t.Fatalf("filing the certificate: %d %s", filed.status, filed.body)
	}
	certificate := filed.object(t)
	if certificate["hasFile"] != true || certificate["seenOnly"] != false {
		t.Errorf("the certificate = %v, want a file", certificate)
	}
	office.mustDocument(t, documents+"/"+certificate["id"].(string), "application/pdf", "%PDF")
	due := reminders(t, office, id)
	if len(due) != 1 || due[0]["kind"] != "fuehrungszeugnis" || due[0]["dueOn"] != day(checked.AddDate(2, 0, 0)) {
		t.Fatalf("reminders = %v, want the certificate on %s", due, day(checked.AddDate(2, 0, 0)))
	}
	if left, _ := due[0]["daysLeft"].(float64); left < 19 || left > 21 {
		t.Errorf("the certificate comes up in %v days, want about 20", due[0]["daysLeft"])
	}
	if !inFilter(t, office, id) {
		t.Error("the employee is missing in the filter \"Wiedervorlage fällig\"")
	}

	// Nicole sees the warning, but neither the list nor the file.
	if got := reminders(t, nicole, id); len(got) != 1 || got[0]["kind"] != "fuehrungszeugnis" {
		t.Errorf("Nicole's reminders = %v", got)
	}
	nicole.must(t, http.StatusForbidden, "GET", documents, nil)
	nicole.must(t, http.StatusForbidden, "GET", documents+"/"+certificate["id"].(string), nil)
}
