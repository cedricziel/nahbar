//go:build e2e

package e2etest

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change mitarbeiter-dokumente
// (task 1.6), walked as one story through the public API: Matthias files the
// driving licence and the police certificate of Andrea Schulte from his
// workbook as PDF files; a police certificate without a file is refused. Nothing is due yet. He shortens the
// review interval of the licence to twelve months, the licence comes up in a few
// weeks, and the employee shows in the filter "Wiedervorlage fällig". Nicole,
// the team lead, sees the warning but neither the list of documents nor a file.
// It carries no "Story:" tag: the scenarios it touches are tagged on the finer
// tests of employee_documents_integration_test.go.
func TestJourneyMitarbeiterDokumente(t *testing.T) {
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{'x'}, 64)...)

	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)

	var sample map[string]string
	for _, row := range sampleRows(t, "mitarbeiterinnen-windows1252.csv") {
		if row["Nachname"] == "Schulte" {
			sample = row
		}
	}
	if sample == nil {
		t.Fatal("the sample workbook has no row for Schulte")
	}
	id, _ := createStoryEmployee(t, office)
	documents := "/api/v1/employees/" + id + "/documents"
	t.Cleanup(func() {
		office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/document-intervals", map[string]any{"kind": "fuehrerschein", "reset": true})
	})

	// The licence was checked eleven months ago and stays valid for two years by default.
	checked := localToday().AddDate(-1, 0, 20)
	filename := "Führerschein " + sample["Nachname"] + ".pdf"
	licence := uploadDocument(t, office, id, map[string]string{"kind": "fuehrerschein", "checkedOn": day(checked)}, filename, pdf)
	if licence.status != http.StatusCreated {
		t.Fatalf("filing the licence: %d %s", licence.status, licence.body)
	}
	licenceID := licence.object(t)["id"].(string)
	office.mustDocument(t, documents+"/"+licenceID, "application/pdf", "%PDF")

	// A police certificate without a file is refused; with a file it is stored.
	office.must(t, http.StatusUnprocessableEntity, "POST", documents, map[string]any{"kind": "fuehrungszeugnis", "checkedOn": day(localToday())})
	certificate := uploadDocument(t, office, id, map[string]string{"kind": "fuehrungszeugnis", "checkedOn": day(localToday())}, "Führungszeugnis "+sample["Nachname"]+".pdf", pdf)
	if certificate.status != http.StatusCreated || certificate.object(t)["hasFile"] != true {
		t.Fatalf("filing the police certificate: %d %s", certificate.status, certificate.body)
	}
	office.mustDocument(t, documents+"/"+certificate.object(t)["id"].(string), "application/pdf", "%PDF")

	listed := office.must(t, http.StatusOK, "GET", documents, nil).items(t)
	if len(listed) != 2 {
		t.Fatalf("documents listed: %v", listed)
	}
	for _, d := range listed {
		if d["kind"] == "fuehrerschein" && d["dueOn"] != day(checked.AddDate(2, 0, 0)) {
			t.Errorf("the licence comes up on %v, want the check date plus 24 months", d["dueOn"])
		}
	}
	if reminders(t, office, id) != nil || inFilter(t, office, id) {
		t.Error("nothing is due yet, but the employee carries a reminder")
	}

	// Matthias shortens the interval of the licence to twelve months.
	office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/document-intervals", map[string]any{"kind": "fuehrerschein", "months": 12})
	due := reminders(t, office, id)
	if len(due) != 1 || due[0]["kind"] != "fuehrerschein" || due[0]["overdue"] != false {
		t.Fatalf("reminders after the new interval = %v", due)
	}
	if left, _ := due[0]["daysLeft"].(float64); left < 19 || left > 21 {
		t.Errorf("the licence comes up in %v days, want about 20", due[0]["daysLeft"])
	}
	if !inFilter(t, office, id) {
		t.Error("the employee is missing in the filter \"Wiedervorlage fällig\"")
	}

	// An interval of 0 months is refused and the setting stays.
	office.must(t, http.StatusUnprocessableEntity, "PUT", "/api/v1/tenant/document-intervals", map[string]any{"kind": "fuehrerschein", "months": 0})
	if again := reminders(t, office, id); len(again) != 1 {
		t.Errorf("the refused interval changed the reminders: %v", again)
	}

	// Nicole sees the warning, no list, no file, and the employee carries no note or file name.
	seenByNicole := nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil)
	if got := reminders(t, nicole, id); len(got) != 1 || got[0]["kind"] != "fuehrerschein" {
		t.Errorf("Nicole's reminders = %v", got)
	}
	if strings.Contains(string(seenByNicole.body), "Schulte.pdf") {
		t.Error("the file name reaches the team lead")
	}
	nicole.must(t, http.StatusForbidden, "GET", documents, nil)
	nicole.must(t, http.StatusForbidden, "GET", documents+"/"+licenceID, nil)
	nicole.must(t, http.StatusForbidden, "DELETE", documents+"/"+licenceID, nil)

	// The history of the documents is for those who may read them.
	office.must(t, http.StatusOK, "GET", "/api/v1/history/employee_document/"+licenceID, nil)
	nicole.must(t, http.StatusForbidden, "GET", "/api/v1/history/employee_document/"+licenceID, nil)

	// Deleting the licence takes the warning with it.
	office.must(t, http.StatusNoContent, "DELETE", documents+"/"+licenceID, nil)
	if reminders(t, office, id) != nil || inFilter(t, office, id) {
		t.Error("the employee still carries a reminder after the licence was deleted")
	}
}

func reminders(t *testing.T, s *session, id string) []map[string]any {
	t.Helper()
	raw, _ := s.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["documentReminders"].([]any)
	var out []map[string]any
	for _, r := range raw {
		out = append(out, r.(map[string]any))
	}
	return out
}

func inFilter(t *testing.T, s *session, id string) bool {
	t.Helper()
	for _, e := range s.must(t, http.StatusOK, "GET", "/api/v1/employees?reminders=due", nil).items(t) {
		if e["id"] == id {
			return true
		}
	}
	return false
}

// uploadDocument files a document as the multipart form of the app does.
func uploadDocument(t *testing.T, s *session, employeeID string, fields map[string]string, filename string, data []byte) response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
	part, err := form.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest("POST", s.base+"/api/v1/employees/"+employeeID+"/documents", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+s.token)
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: res.StatusCode, header: res.Header, body: raw}
}
