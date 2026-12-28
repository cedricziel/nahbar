package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// docxBytes starts like a Word file (a zip), which no document kind accepts.
var docxBytes = append([]byte("PK\x03\x04"), bytes.Repeat([]byte{'w'}, 64)...)

// uploadDocument posts a multipart form with the fields and, when data is not nil, a file.
func (e *itEnv) uploadDocument(t *testing.T, token, employeeID string, fields map[string]string, filename string, data []byte) (int, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, name := range []string{"kind", "checkedOn", "validUntil", "note"} {
		if v, ok := fields[name]; ok {
			_ = form.WriteField(name, v)
		}
	}
	if data != nil {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
		header.Set("Content-Type", "application/octet-stream")
		part, err := form.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(data)
	}
	_ = form.Close()
	req := httptest.NewRequest("POST", "/api/v1/employees/"+employeeID+"/documents", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (e *itEnv) documentsOf(t *testing.T, token, employeeID string) []any {
	t.Helper()
	return e.expect(t, 200, "GET", "/api/v1/employees/"+employeeID+"/documents", token, nil)["items"].([]any)
}

func dateText(d time.Time) string { return d.Format("2006-01-02") }

func daysFromNow(n int) time.Time { return truncateDay(time.Now()).AddDate(0, 0, n) }

// Story: mitarbeiter-dokumente: Führerschein ablegen
func TestOfficeFilesADocumentAndItsResubmissionFollowsTheInterval(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, base := fx.Tokens["office"], "/api/v1/employees/"+fx.EmployeeID+"/documents"

	status, doc := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "fuehrerschein", "checkedOn": "2026-03-01"}, "Führerschein Petra.pdf", pdfBytes)
	if status != 201 || doc["kind"] != "fuehrerschein" || doc["hasFile"] != true || doc["contentType"] != "application/pdf" || doc["filename"] != "Führerschein Petra.pdf" {
		t.Fatalf("upload: %d %v", status, doc)
	}
	items := e.documentsOf(t, office, fx.EmployeeID)
	if len(items) != 1 || items[0].(map[string]any)["checkedOn"] != "2026-03-01" || items[0].(map[string]any)["dueOn"] != "2028-03-01" {
		t.Fatalf("list: %v", items)
	}
	rec := e.getRaw(t, base+"/"+doc["id"].(string), office)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), pdfBytes) || rec.Header().Get("Content-Type") != "application/pdf" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("download: %d %v", rec.Code, rec.Header())
	}

	// Story: mitarbeiter-dokumente: Führerschein alle 18 Monate
	e.expect(t, 200, "PUT", "/api/v1/tenant/document-intervals", office, map[string]any{"kind": "fuehrerschein", "months": 18})
	if got := e.documentsOf(t, office, fx.EmployeeID)[0].(map[string]any)["dueOn"]; got != "2027-09-01" {
		t.Errorf("due after 18 months = %v, want 2027-09-01", got)
	}
}

// Story: mitarbeiter-dokumente: Falscher Dateityp
func TestADocumentOfAnotherFileTypeIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	status, out := e.uploadDocument(t, fx.Tokens["office"], fx.EmployeeID, map[string]string{"kind": "erste_hilfe", "checkedOn": "2026-03-01"}, "nachweis.docx", docxBytes)
	if status != 415 || !strings.Contains(fmt.Sprint(out["message"]), "PDF, JPEG und PNG") {
		t.Fatalf("upload: %d %v", status, out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_documents WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Errorf("%s documents stored", n)
	}
}

// Story: mitarbeiter-dokumente: Führungszeugnis als Datei ablegen
func TestAPoliceCertificateIsFiledAsAFile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	status, doc := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "fuehrungszeugnis", "checkedOn": "2026-01-10"}, "Führungszeugnis Petra.pdf", pdfBytes)
	if status != 201 || doc["hasFile"] != true || doc["seenOnly"] != false {
		t.Fatalf("upload: %d %v", status, doc)
	}
	items := e.documentsOf(t, office, fx.EmployeeID)
	if len(items) != 1 {
		t.Fatalf("list: %v", items)
	}
	if got := items[0].(map[string]any); got["hasFile"] != true || got["dueOn"] != "2028-01-10" || got["filename"] != "Führungszeugnis Petra.pdf" {
		t.Errorf("the certificate is listed as %v, want a file and a resubmission on 2028-01-10", got)
	}
	rec := e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/documents/"+doc["id"].(string), office)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), pdfBytes) {
		t.Errorf("download: %d", rec.Code)
	}
}

// Story: mitarbeiter-dokumente: Führungszeugnis ohne Datei
// Story: mitarbeiter-dokumente: Ohne Datei bei anderer Art
func TestNoDocumentOfAnyKindIsStoredWithoutAFile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, base := fx.Tokens["office"], "/api/v1/employees/"+fx.EmployeeID+"/documents"

	for _, kind := range []string{"fuehrungszeugnis", "erste_hilfe"} {
		out := e.expect(t, 422, "POST", base, office, map[string]any{"kind": kind, "checkedOn": "2026-01-10"})
		if out["fields"].(map[string]any)["file"] != "required" {
			t.Errorf("%s as JSON without file answered %v", kind, out)
		}
		status, out := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": kind, "checkedOn": "2026-01-10"}, "", nil)
		if status != 422 || out["fields"].(map[string]any)["file"] != "required" {
			t.Errorf("%s as form without file: %d %v", kind, status, out)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_documents WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Errorf("%s documents stored, want none", n)
	}
}

// Story: mitarbeiter-dokumente: Frühere Einsicht bleibt sichtbar
func TestAnEarlierInspectionStaysVisibleUntilACertificateWithFileReplacesIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, base := fx.Tokens["office"], "/api/v1/employees/"+fx.EmployeeID+"/documents"
	// Stored before the change: the application can no longer write such a row, so the owner does.
	seen := e.scalar(t, `INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on, seen_only)
		VALUES ($1, $2, 'fuehrungszeugnis', '2026-01-10', true) RETURNING id::text`, fx.ID, fx.EmployeeID)

	items := e.documentsOf(t, office, fx.EmployeeID)
	if len(items) != 1 {
		t.Fatalf("list before: %v", items)
	}
	if got := items[0].(map[string]any); got["seenOnly"] != true || got["hasFile"] != false || got["checkedOn"] != "2026-01-10" || got["dueOn"] != "2028-01-10" || got["current"] != true {
		t.Errorf("the earlier inspection is listed as %v, want seenOnly with a resubmission on 2028-01-10", got)
	}
	e.expect(t, 404, "GET", base+"/"+seen, office, nil)

	status, fresh := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "fuehrungszeugnis", "checkedOn": "2026-12-01"}, "fz.pdf", pdfBytes)
	if status != 201 {
		t.Fatalf("upload: %d %v", status, fresh)
	}
	byID := map[string]map[string]any{}
	for _, item := range e.documentsOf(t, office, fx.EmployeeID) {
		byID[item.(map[string]any)["id"].(string)] = item.(map[string]any)
	}
	if len(byID) != 2 || byID[fresh["id"].(string)]["dueOn"] != "2028-12-01" || byID[fresh["id"].(string)]["current"] != true ||
		byID[seen]["current"] != false || byID[seen]["seenOnly"] != true {
		t.Errorf("after the upload: %v", byID)
	}
}

// Story: mitarbeiter-dokumente: Neuer Nachweis ersetzt den alten
// Story: mitarbeiter-dokumente: Personalausweis mit Ablaufdatum
// Story: mitarbeiter-dokumente: Dokument löschen
func TestTheLatestDocumentOfAKindDecidesTheResubmission(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, base := fx.Tokens["office"], "/api/v1/employees/"+fx.EmployeeID+"/documents"
	upload := func(kind, checked, until string) map[string]any {
		fields := map[string]string{"kind": kind, "checkedOn": checked}
		if until != "" {
			fields["validUntil"] = until
		}
		status, doc := e.uploadDocument(t, office, fx.EmployeeID, fields, kind+".pdf", pdfBytes)
		if status != 201 {
			t.Fatalf("upload %s: %d %v", kind, status, doc)
		}
		return doc
	}
	byID := func() map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, item := range e.documentsOf(t, office, fx.EmployeeID) {
			out[item.(map[string]any)["id"].(string)] = item.(map[string]any)
		}
		return out
	}

	old, fresh := upload("fuehrerschein", "2026-03-01", ""), upload("fuehrerschein", "2028-02-01", "")
	got := byID()
	if got[fresh["id"].(string)]["current"] != true || got[fresh["id"].(string)]["dueOn"] != "2030-02-01" || got[old["id"].(string)]["current"] != false {
		t.Errorf("after the second licence: %v", got)
	}

	// An identity card with a valid-until date comes up on that date, though it has no interval.
	card := upload("personalausweis", "2022-01-05", "2027-06-30")
	if got := byID()[card["id"].(string)]["dueOn"]; got != "2027-06-30" {
		t.Errorf("identity card due %v, want 2027-06-30", got)
	}
	plain := upload("krankenversicherungskarte", "2024-01-05", "")
	if got := byID()[plain["id"].(string)]["dueOn"]; got != nil {
		t.Errorf("a kind without interval or date is due %v", got)
	}

	// Deleting the newest licence returns the resubmission to the remaining one.
	e.expect(t, 204, "DELETE", base+"/"+fresh["id"].(string), office, nil)
	got = byID()
	if len(got) != 3 || got[old["id"].(string)]["current"] != true || got[old["id"].(string)]["dueOn"] != "2028-03-01" {
		t.Errorf("after deleting: %v", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_documents WHERE id=$1`, fresh["id"]); n != "0" {
		t.Errorf("the deleted document is still stored")
	}
	history := e.changes(t, fx.ID, "employee_document", fresh["id"].(string))
	if len(history) != 2 || history[0].Op != "create" || history[1].Op != "delete" {
		t.Errorf("the history of the deleted document = %+v, want create and delete", history)
	}
	// The history never holds the file.
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_document' AND (before::text LIKE '%PDF%' OR after::text LIKE '%PDF%' OR after::text LIKE '%"data"%')`, fx.ID); n != "0" {
		t.Errorf("the history holds file content")
	}
	e.expect(t, 404, "DELETE", base+"/"+fresh["id"].(string), office, nil)
}

// Story: mitarbeiter-dokumente: Unzulässiger Prüfabstand
func TestAReviewIntervalOutOfRangeIsRefusedAndKeepsTheOldOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, months := range []int{0, 121, -3} {
		out := e.expect(t, 422, "PUT", "/api/v1/tenant/document-intervals", office, map[string]any{"kind": "erste_hilfe", "months": months})
		if out["fields"].(map[string]any)["months"] != "out_of_range" {
			t.Errorf("%d months answered %v", months, out)
		}
	}
	e.expect(t, 422, "PUT", "/api/v1/tenant/document-intervals", office, map[string]any{"kind": "reisepass", "months": 12})
	interval := func(kind string) map[string]any {
		for _, item := range e.expect(t, 200, "GET", "/api/v1/tenant/document-intervals", office, nil)["items"].([]any) {
			if item.(map[string]any)["kind"] == kind {
				return item.(map[string]any)
			}
		}
		return nil
	}
	if got := interval("erste_hilfe"); got["months"] != 24.0 || got["custom"] != false {
		t.Errorf("first aid interval %v, want the default 24", got)
	}
	// An own setting, no interval at all, and the way back to the default.
	e.expect(t, 200, "PUT", "/api/v1/tenant/document-intervals", office, map[string]any{"kind": "fuehrerschein", "months": nil})
	if got := interval("fuehrerschein"); got["months"] != nil || got["custom"] != true || got["defaultMonths"] != 24.0 {
		t.Errorf("licence without interval %v", got)
	}
	e.expect(t, 200, "PUT", "/api/v1/tenant/document-intervals", office, map[string]any{"kind": "fuehrerschein", "reset": true})
	if got := interval("fuehrerschein"); got["months"] != 24.0 || got["custom"] != false {
		t.Errorf("licence after the reset %v", got)
	}
	e.expect(t, 403, "PUT", "/api/v1/tenant/document-intervals", fx.Tokens["pdl"], map[string]any{"kind": "erste_hilfe", "months": 12})
	e.expect(t, 403, "GET", "/api/v1/tenant/document-intervals", fx.Tokens["teamlead"], nil)
}

// Story: mitarbeiter-dokumente: Infektionsschutz nach zwei Jahren
func TestInfectionProtectionComesUpAfterTwoYearsByDefault(t *testing.T) {
	kind, ok := documentKindByKey("infektionsschutz")
	if !ok {
		t.Fatal("unknown kind")
	}
	checked := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	if got := resubmissionDate(checked, nil, kind.DefaultMonths); got == nil || dateText(*got) != "2028-03-01" {
		t.Errorf("resubmission %v, want 2028-03-01", got)
	}
}

func TestResubmissionDateAndMonthArithmetic(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse("2006-01-02", s); return v }
	for _, c := range []struct {
		from  string
		n     int
		wantD string
	}{
		{"2026-03-01", 24, "2028-03-01"}, {"2026-03-01", 18, "2027-09-01"}, {"2026-01-31", 1, "2026-02-28"},
		{"2024-01-31", 1, "2024-02-29"}, {"2026-12-15", 1, "2027-01-15"}, {"2026-03-31", 120, "2036-03-31"},
	} {
		if got := dateText(addMonths(d(c.from), c.n)); got != c.wantD {
			t.Errorf("%s + %d months = %s, want %s", c.from, c.n, got, c.wantD)
		}
	}
	until := d("2027-06-30")
	if got := resubmissionDate(d("2022-01-05"), &until, months(24)); got == nil || dateText(*got) != "2027-06-30" {
		t.Errorf("a valid-until date wins over the interval, got %v", got)
	}
	if got := resubmissionDate(d("2022-01-05"), nil, nil); got != nil {
		t.Errorf("without date and interval got %v", got)
	}
}

// Story: mitarbeiter-dokumente: Wiedervorlage in 45 Tagen
// Story: mitarbeiter-dokumente: Überfällige Wiedervorlage
// Story: mitarbeiter-dokumente: Ausgeschiedene Kraft
func TestResubmissionsDueSoonOrOverdueWarnAndFilter(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, lead := fx.Tokens["office"], fx.Tokens["teamlead"]
	other := e.addEmployee(t, fx.ID, "Team A")
	add := func(employee, kind string, checked time.Time) {
		status, out := e.uploadDocument(t, office, employee, map[string]string{"kind": kind, "checkedOn": dateText(checked)}, kind+".pdf", pdfBytes)
		if status != 201 {
			t.Fatalf("upload %s: %d %v", kind, status, out)
		}
	}
	// Police certificate (24 months) comes up in 45 days; first aid (24 months) ran out ten days ago.
	add(fx.EmployeeID, "fuehrungszeugnis", daysFromNow(45).AddDate(-2, 0, 0))
	add(fx.EmployeeID, "erste_hilfe", daysFromNow(-10).AddDate(-2, 0, 0))
	// A licence 100 days from its date does not warn yet.
	add(fx.EmployeeID, "fuehrerschein", daysFromNow(100).AddDate(-2, 0, 0))

	reminders := func(token, id string) map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, r := range e.expect(t, 200, "GET", "/api/v1/employees/"+id, token, nil)["documentReminders"].([]any) {
			out[r.(map[string]any)["kind"].(string)] = r.(map[string]any)
		}
		return out
	}
	got := reminders(office, fx.EmployeeID)
	if len(got) != 2 || got["fuehrungszeugnis"]["daysLeft"] != 45.0 || got["fuehrungszeugnis"]["overdue"] != false ||
		got["erste_hilfe"]["daysLeft"] != -10.0 || got["erste_hilfe"]["overdue"] != true {
		t.Fatalf("reminders = %v", got)
	}
	// The team lead has no personalakte.lesen and still sees kind and date.
	if got := reminders(lead, fx.EmployeeID); len(got) != 2 || got["erste_hilfe"]["dueOn"] != dateText(daysFromNow(-10)) {
		t.Errorf("the team lead sees %v", got)
	}

	list := e.expect(t, 200, "GET", "/api/v1/employees?reminders=due", office, nil)["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != fx.EmployeeID {
		t.Errorf("filter reminders=due lists %d employees, want only the one with reminders", len(list))
	}
	if all := e.expect(t, 200, "GET", "/api/v1/employees", office, nil)["items"].([]any); len(all) < 2 {
		t.Errorf("the unfiltered list has %d employees", len(all))
	}

	// An employee who left yesterday carries no warning.
	add(other, "fuehrerschein", daysFromNow(-30).AddDate(-2, 0, 0))
	if got := reminders(office, other); len(got) != 1 {
		t.Fatalf("setup: %v", got)
	}
	e.exec(t, `UPDATE employees SET start_date=$2, exit_date=$3 WHERE id=$1`, other, daysFromNow(-400), daysFromNow(-1))
	if _, has := e.expect(t, 200, "GET", "/api/v1/employees/"+other, office, nil)["documentReminders"]; has {
		t.Error("an employee who left yesterday still carries a warning")
	}
	for _, item := range e.expect(t, 200, "GET", "/api/v1/employees?reminders=due&active=all", office, nil)["items"].([]any) {
		if item.(map[string]any)["id"] == other {
			t.Error("the filter lists an employee who left")
		}
	}
}

// Story: mitarbeiter-dokumente: Schwerbehinderung ohne Nachweis
// Story: mitarbeiter-dokumente: Basisqualifikation ohne Urkunde
func TestMissingProofsFollowFromTheEmployeesFlags(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, lead := fx.Tokens["office"], fx.Tokens["teamlead"]
	proofs := func(token string) []string {
		var out []string
		raw, _ := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, token, nil)["missingProofs"].([]any)
		for _, p := range raw {
			out = append(out, p.(string))
		}
		return out
	}
	if _, has := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, office, nil)["missingProofs"]; has {
		t.Fatal("setup: a plain employee misses a proof")
	}

	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{
		"minijob": true, "weeklyHours": 8, "qualifications": []map[string]string{{"name": basicQualification}},
		"personnel": map[string]any{"severelyDisabled": true, "disabilityDegree": 50, "pensionInsuranceWaiver": true}})
	if got := proofs(office); strings.Join(got, ",") != "berufsurkunde,schwerbehindertennachweis,rv_befreiung" {
		t.Errorf("the office misses %v", got)
	}
	// The disability and the release from pension insurance are personnel data: the hint stays with those who may read them.
	if got := proofs(lead); strings.Join(got, ",") != "berufsurkunde" {
		t.Errorf("the team lead is told %v, want the professional certificate only", got)
	}

	for i, kind := range []string{"schwerbehindertennachweis", "berufsurkunde", "rv_befreiung"} {
		if status, out := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": kind, "checkedOn": "2026-03-01"}, kind+".pdf", pdfBytes); status != 201 {
			t.Fatalf("upload %s: %d %v", kind, status, out)
		}
		if left := proofs(office); len(left) != 2-i {
			t.Errorf("after %s the office still misses %v", kind, left)
		}
	}
}

// Story: mitarbeiter-dokumente: Teamleitung sieht die Warnung, nicht die Datei
func TestDocumentsAndFilesNeedThePersonnelFilePermissions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, pdl, lead := fx.Tokens["office"], fx.Tokens["pdl"], fx.Tokens["teamlead"]
	base := "/api/v1/employees/" + fx.EmployeeID + "/documents"
	_, doc := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "fuehrerschein", "checkedOn": dateText(daysFromNow(10).AddDate(-2, 0, 0)), "note": "Klasse B"}, "f.pdf", pdfBytes)
	id := doc["id"].(string)

	// Reading is for personalakte.lesen (office, PDL), changing for personalakte.bearbeiten (office).
	if n := len(e.documentsOf(t, pdl, fx.EmployeeID)); n != 1 {
		t.Errorf("the PDL sees %d documents", n)
	}
	e.expect(t, 200, "GET", base+"/"+id, pdl, nil)
	e.expect(t, 403, "POST", base, pdl, map[string]any{"kind": "fuehrungszeugnis", "checkedOn": "2026-01-10"})
	e.expect(t, 403, "PUT", base+"/"+id, pdl, map[string]any{"checkedOn": "2026-01-10"})
	e.expect(t, 403, "DELETE", base+"/"+id, pdl, nil)

	// The team lead sees the warning with kind and date, but no list, no file and no note.
	warning := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, lead, nil)["documentReminders"].([]any)
	if len(warning) != 1 || warning[0].(map[string]any)["kind"] != "fuehrerschein" || warning[0].(map[string]any)["daysLeft"] != 10.0 {
		t.Errorf("the team lead's warning = %v", warning)
	}
	for _, c := range []struct{ method, path string }{{"GET", base}, {"GET", base + "/" + id}, {"POST", base}, {"PUT", base + "/" + id}, {"DELETE", base + "/" + id}} {
		e.expect(t, 403, c.method, c.path, lead, map[string]any{"kind": "fuehrungszeugnis", "checkedOn": "2026-01-10"})
	}
	_, raw := e.getText(t, "/api/v1/employees/"+fx.EmployeeID, lead)
	for _, secret := range []string{"Klasse B", "f.pdf"} {
		if strings.Contains(raw, secret) {
			t.Errorf("the team lead's employee record carries %q", secret)
		}
	}
	// A carer reads neither.
	e.expect(t, 403, "GET", base, fx.Tokens["field"], nil)
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_documents WHERE id=$1 AND note='Klasse B'`, id); n != "1" {
		t.Errorf("a refused request changed the document")
	}
}

// Story: mitarbeiter-dokumente: Abruf im Zugriffsprotokoll
func TestDownloadingADocumentIsInTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	_, doc := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "fuehrerschein", "checkedOn": "2026-03-01"}, "f.pdf", pdfBytes)
	id := doc["id"].(string)
	e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID+"/documents/"+id, office, nil)
	e.expect(t, 403, "GET", "/api/v1/employees/"+fx.EmployeeID+"/documents/"+id, fx.Tokens["teamlead"], nil)

	rows := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/employees/{id}/documents/{documentId}'`, fx.ID)
	if len(rows) != 2 {
		t.Fatalf("%d entries, want the download and the refusal: %+v", len(rows), rows)
	}
	userID := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if rows[0].Method != "GET" || rows[0].Status != 200 || rows[0].UserID != userID ||
		rows[0].IDs != "{"+fx.EmployeeID+","+id+"}" || rows[1].Status != 403 {
		t.Errorf("entries %+v, want the office's download naming employee and document, then the refusal", rows)
	}
	if strings.Contains(fmt.Sprint(rows), "f.pdf") {
		t.Error("the access log holds the file name")
	}
}

func TestDataAccessExportCarriesTheDocumentsForThoseWhoMayRead(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.uploadDocument(t, fx.Tokens["office"], fx.EmployeeID, map[string]string{"kind": "fuehrerschein", "checkedOn": "2026-03-01", "note": "Klasse B"}, "Führerschein.pdf", pdfBytes)

	files := unzip(t, e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", fx.Tokens["office"]).Body.Bytes())
	if !strings.Contains(string(files["dokumente.json"]), "Klasse B") || strings.Contains(string(files["dokumente.json"]), "PDF") {
		t.Errorf("dokumente.json = %s", files["dokumente.json"])
	}
	var found bool
	for name, data := range files {
		if strings.HasPrefix(name, "dokumente/") && strings.HasSuffix(name, "Führerschein.pdf") && bytes.Equal(data, pdfBytes) {
			found = true
		}
	}
	if !found {
		t.Errorf("export files %v hold no copy of the file", fileNames(files))
	}
	e.newRole(t, fx.Tokens["office"], "auskunft", "datenschutz.verwalten", "mitarbeitende.lesen:alle")
	clerk := e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "auskunft")
	for name := range unzip(t, e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", clerk).Body.Bytes()) {
		if name == "dokumente.json" || strings.HasPrefix(name, "dokumente/") {
			t.Errorf("an export without personalakte.lesen carries %s", name)
		}
	}
}

func TestErasingAnEmployeeDeletesTheDocumentsAndTheirHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.uploadDocument(t, fx.Tokens["office"], fx.EmployeeID, map[string]string{"kind": "personalausweis", "checkedOn": "2026-03-01"}, "ausweis.pdf", pdfBytes)
	history := `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_document'`
	if e.scalar(t, history, fx.ID) == "0" {
		t.Fatal("setup: the history knows no document")
	}
	e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})
	if n := e.scalar(t, `SELECT count(*)::text FROM employee_documents WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Errorf("%s documents remain", n)
	}
	if n := e.scalar(t, history, fx.ID); n != "0" {
		t.Errorf("%s document history entries remain", n)
	}
}

// The documents of an employee stay out of every history a caller without
// personalakte.lesen can read, out of webhooks and out of the tools.
func TestDocumentsStayOutOfHistoriesWebhooksAndTools(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	_, doc := e.uploadDocument(t, office, fx.EmployeeID, map[string]string{"kind": "schwerbehindertennachweis", "checkedOn": "2026-03-01", "note": "GdB 50"}, "bescheid.pdf", pdfBytes)
	id := doc["id"].(string)
	e.newRole(t, office, "verlauf", "aenderungen.lesen", "mitarbeitende.lesen:alle")
	reader := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "verlauf")

	for _, path := range []string{"/api/v1/changes?limit=200", "/api/v1/changes?entity=employee_document"} {
		status, body := e.getText(t, path, reader)
		if status != http.StatusOK || strings.Contains(body, "schwerbehindertennachweis") || strings.Contains(body, "GdB 50") || strings.Contains(body, "employee_document") {
			t.Errorf("%s shows the document to a reader without personalakte.lesen: %d %s", path, status, body)
		}
	}
	e.expect(t, 404, "GET", "/api/v1/history/employee_document/"+id, reader, nil)
	e.expect(t, 404, "GET", "/api/v1/history/employee_document/"+id+"/1", reader, nil)
	e.expect(t, 200, "GET", "/api/v1/history/employee_document/"+id, office, nil)
	if _, body := e.getText(t, "/api/v1/changes?entity=employee_document", office); !strings.Contains(body, "employee_document") {
		t.Errorf("the office does not see the document in the change log: %s", body)
	}

	for _, call := range []struct {
		tool string
		args map[string]any
	}{{"list_changes", map[string]any{"limit": 200}}, {"list_changes", map[string]any{"entity": "employee_document"}},
		{"entity_history", map[string]any{"entity": "employee_document", "entityId": id}}} {
		out, _ := e.callTool(t, reader, call.tool, call.args)
		if raw := fmt.Sprint(out); strings.Contains(raw, "schwerbehindertennachweis") || strings.Contains(raw, "GdB 50") {
			t.Errorf("%s %v returns the document: %s", call.tool, call.args, raw)
		}
	}
	for _, source := range webhooksChangeEntities() {
		if source == "employee_document" || source == "employee_document_interval" {
			t.Errorf("a change of %s becomes a webhook event", source)
		}
	}
	for _, found := range e.leaks(t, fx.ID, "bescheid.pdf") {
		if !strings.HasPrefix(found, "entity_changes") && !strings.HasPrefix(found, "entity_versions") {
			t.Errorf("the file name is stored in the open: %s", found)
		}
	}
	for _, found := range e.leaks(t, fx.ID, "GdB 50") {
		if !strings.HasPrefix(found, "entity_changes") && !strings.HasPrefix(found, "entity_versions") && !strings.HasPrefix(found, "audit_log") {
			t.Errorf("the note is stored in the open: %s", found)
		}
	}
}
