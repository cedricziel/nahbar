package api

import (
	"bytes"
	"encoding/csv"
	"slices"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

func sheetPath(id string) string { return "/api/v1/employees/" + id + "/personnel-sheet.pdf" }

// sheetText is the text of the personnel sheet of an employee, whitespace collapsed.
func (e *itEnv) sheetText(t *testing.T, token, id string) string {
	t.Helper()
	rec := e.getRaw(t, sheetPath(id), token)
	if rec.Code != 200 {
		t.Fatalf("GET %s: status %d: %s", sheetPath(id), rec.Code, rec.Body.String())
	}
	return strings.Join(strings.Fields(pdftest.Text(rec.Body.Bytes())), " ")
}

// Story: personalbogen-export: Petras Personalbogen
func TestPersonnelSheetPDF(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	since := time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	end := time.Now().AddDate(1, 0, 0)
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{
		"contractEnd": end.Format("2006-01-02"), "personnel": personnelBlock(nil)["personnel"],
	})
	e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), office, map[string]any{"validFrom": since, "hourlyCents": 1450, "allowance45bCents": 50})

	rec := e.getRaw(t, sheetPath(fx.EmployeeID), office)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	wantName := "Personalbogen_Muster_Erika_" + time.Now().Format("2006-01-02") + ".pdf"
	if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, wantName) {
		t.Errorf("Content-Disposition = %q, want the file %s", got, wantName)
	}
	text := strings.Join(strings.Fields(pdftest.Text(rec.Body.Bytes())), " ")
	for _, want := range []string{
		"Stand " + time.Now().Format("02.01.2006"), secretSSN, secretTaxID, secretIBAN, "Befristet bis " + end.Format("02.01.2006"),
		"Grundlohn 14,50 €/Std. seit " + deDay(mustDay(t, since)), "Zulage § 45b 0,50 €/Std.", "Gesamtstundenlohn 15,00 €/Std.",
		"Stammdaten", "Vertrag", "Personalangaben", "Lohn", "Teilzeit",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the sheet lacks %q: %s", want, text)
		}
	}
	if strings.Contains(text, "Weiterer Minijob") {
		t.Error("the sheet of an employee in part-time asks the minijob questions")
	}
	if !strings.Contains(text, "Geburtsort –") {
		t.Errorf("an empty field is not a dash: %s", text)
	}
}

func mustDay(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Story: personalbogen-export: Minijob-Angaben im Personalbogen
func TestPersonnelSheetMinijobQuestions(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	minijob := e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 200, "PUT", "/api/v1/employees/"+minijob, office, map[string]any{
		"minijob": true, "weeklyHours": 10,
		"personnel": personnelBlock(map[string]any{"otherMinijob": true, "pensionInsuranceWaiver": true})["personnel"],
	})
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))

	text := e.sheetText(t, office, minijob)
	for _, want := range []string{"Weiterer Minijob Ja", "Befreiung von der Rentenversicherung Ja", "Minijob"} {
		if !strings.Contains(text, want) {
			t.Errorf("the minijob sheet lacks %q: %s", want, text)
		}
	}
	for _, id := range []string{fx.EmployeeID} {
		if other := e.sheetText(t, office, id); strings.Contains(other, "Weiterer Minijob") || strings.Contains(other, "Befreiung von der Rentenversicherung") {
			t.Errorf("a sheet of an employee who is not in a minijob asks the minijob questions: %s", other)
		}
	}
}

// Story: personalbogen-export: PDL und Teamleitung ohne Export
func TestPersonnelSheetNeedsEveryRight(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))

	for _, role := range []string{"pdl", "teamlead", "field"} {
		e.expect(t, 403, "GET", sheetPath(fx.EmployeeID), fx.Tokens[role], nil)
	}
	for _, role := range []string{"buero", "geschaeftsfuehrung", "verwaltung"} {
		if !effectiveGrants(role).has("personalbogen.exportieren") {
			t.Errorf("%s may not export personnel sheets", role)
		}
	}
	for _, role := range []string{"pdl", "teamleitung", "betreuungskraft", "kunde"} {
		if effectiveGrants(role).has("personalbogen.exportieren") {
			t.Errorf("%s may export personnel sheets", role)
		}
	}

	// The permission alone is not enough: the sheet carries the personnel
	// details and the wage, so whoever may not read both gets nothing.
	e.newRole(t, office, "ohne-lohn", "personalbogen.exportieren", "personalakte.lesen", "mitarbeitende.lesen:alle")
	e.newRole(t, office, "ohne-akte", "personalbogen.exportieren", "verguetung.lesen:alle", "mitarbeitende.lesen:alle")
	e.newRole(t, office, "nur-team", "personalbogen.exportieren", "personalakte.lesen", "verguetung.lesen:team", "mitarbeitende.lesen:alle")
	elsewhere := e.addEmployee(t, fx.ID, "Team Z")
	for role, email := range map[string]string{"ohne-lohn": "pdl@", "ohne-akte": "teamlead@", "nur-team": "field@"} {
		token := e.holdOnly(t, office, email+fx.Slug+".test", role)
		e.expect(t, 403, "GET", sheetPath(elsewhere), token, nil)
	}
}

func TestPersonnelSheetOfAnUnknownEmployee(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 404, "GET", sheetPath("00000000-0000-0000-0000-000000000001"), fx.Tokens["office"], nil)
	e.expect(t, 404, "GET", "/api/v1/employees/not-an-id/personnel-sheet.pdf", fx.Tokens["office"], nil)
}

// Story: personalbogen-export: Export nachvollziehen
// Story: personalbogen-export: Abgelehnter Versuch im Protokoll
func TestPersonnelSheetIsInTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))

	e.sheetText(t, office, fx.EmployeeID)
	e.expect(t, 403, "GET", sheetPath(fx.EmployeeID), fx.Tokens["pdl"], nil)

	rows := e.accessRows(t, `tenant_id = $1 AND entity = 'personnel_sheet'`, fx.ID)
	if len(rows) != 2 {
		t.Fatalf("%d entries filed under personnel_sheet, want 2: %+v", len(rows), rows)
	}
	statuses := []int{rows[0].Status, rows[1].Status}
	if !slices.Equal(statuses, []int{200, 403}) {
		t.Errorf("statuses %v, want 200 then 403", statuses)
	}
	for _, r := range rows {
		if r.Route != "/api/v1/employees/{id}/personnel-sheet.pdf" || !strings.Contains(r.IDs, fx.EmployeeID) {
			t.Errorf("entry %+v does not name the route and the employee", r)
		}
	}

	feed := e.expect(t, 200, "GET", "/api/v1/access?entity=personnel_sheet", office, nil)["items"].([]any)
	if len(feed) != 2 {
		t.Errorf("the access log filtered by entity shows %d entries, want 2", len(feed))
	}
	other := e.expect(t, 200, "GET", "/api/v1/access?entity=nothing-like-it", office, nil)["items"].([]any)
	if len(other) != 0 {
		t.Errorf("an entity nobody used shows %d entries", len(other))
	}
}

// sheetCSV reads the personnel sheet CSV: the header and the rows. It checks the BOM and the separator on the way.
func (e *itEnv) sheetCSV(t *testing.T, token, query string) ([]string, [][]string) {
	t.Helper()
	rec := e.getRaw(t, "/api/v1/employees/personnel-sheets.csv"+query, token)
	if rec.Code != 200 {
		t.Fatalf("GET personnel-sheets.csv%s: status %d: %s", query, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, "Personalboegen_"+time.Now().Format("2006-01-02")+".csv") {
		t.Errorf("Content-Disposition = %q", got)
	}
	body := rec.Body.Bytes()
	if !bytes.HasPrefix(body, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("the CSV lacks the UTF-8 byte order mark")
	}
	r := csv.NewReader(bytes.NewReader(body[3:]))
	r.Comma = ';'
	records, err := r.ReadAll()
	if err != nil || len(records) == 0 {
		t.Fatalf("CSV %q: %v", body, err)
	}
	return records[0], records[1:]
}

func column(t *testing.T, header []string, name string) int {
	t.Helper()
	i := slices.Index(header, name)
	if i < 0 {
		t.Fatalf("the CSV has no column %q: %v", name, header)
	}
	return i
}

// Story: personalbogen-export: Team A für die Steuerberatung
func TestPersonnelSheetCSVOfATeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	teamA := e.addEmployee(t, fx.ID, "Team Q1")
	teamB := e.addEmployee(t, fx.ID, "Team Q2")
	e.expect(t, 200, "PUT", "/api/v1/employees/"+teamA, office, map[string]any{
		"lastName": "Alpha", "personnel": personnelBlock(nil)["personnel"],
	})
	e.expect(t, 200, "PUT", "/api/v1/employees/"+teamB, office, map[string]any{"lastName": "Beta"})
	since := time.Now().AddDate(0, -1, 0)
	e.expect(t, 201, "POST", wagesPath(teamA), office, map[string]any{"validFrom": since.Format("2006-01-02"), "hourlyCents": 1450, "allowance45bCents": 50})
	e.expect(t, 201, "POST", wagesPath(teamA), office, map[string]any{"validFrom": "2000-01-01", "hourlyCents": 1000})

	header, rows := e.sheetCSV(t, office, "?team=Team%20Q1")
	if len(rows) != 1 {
		t.Fatalf("the CSV of Team Q1 has %d rows, want 1: %v", len(rows), rows)
	}
	row := rows[0]
	want := map[string]string{
		"Stand": time.Now().Format("02.01.2006"), "Nachname": "Alpha", "Team": "Team Q1", "Beschäftigungsart": "Teilzeit",
		"Sozialversicherungsnummer": secretSSN, "Steuer-ID": secretTaxID, "IBAN": secretIBAN,
		"Grundlohn": "14,50", "Zulage § 45b": "0,50", "Gesamtstundenlohn": "15,00", "Lohn gültig ab": since.Format("02.01.2006"),
		"Schwerbehinderung": "Ja, Grad 50",
	}
	for name, value := range want {
		if got := row[column(t, header, name)]; got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if len(row) != len(header) {
		t.Errorf("%d cells for %d columns", len(row), len(header))
	}

	_, both := e.sheetCSV(t, office, "?team=all")
	var names []string
	for _, r := range both {
		names = append(names, r[column(t, header, "Nachname")])
	}
	if !slices.Contains(names, "Alpha") || !slices.Contains(names, "Beta") {
		t.Errorf("without a team filter the CSV lists %v", names)
	}
	_, none := e.sheetCSV(t, office, "?team=Team%20Q")
	if len(none) != 0 {
		t.Errorf("a team without employees has %d rows", len(none))
	}
	_, ids := e.sheetCSV(t, office, "?team=all&ids="+teamB)
	if len(ids) != 1 || ids[0][column(t, header, "Nachname")] != "Beta" {
		t.Errorf("ids= restricts to %v", ids)
	}
}

// Story: personalbogen-export: PDL und Teamleitung ohne Export
func TestPersonnelSheetCSVNeedsEveryRight(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addEmployee(t, fx.ID, "Team Q1")
	for _, role := range []string{"pdl", "teamlead", "field"} {
		e.expect(t, 403, "GET", "/api/v1/employees/personnel-sheets.csv", fx.Tokens[role], nil)
	}
	// A wage scope that does not cover every selected employee refuses the whole file.
	e.newRole(t, office, "nur-team", "personalbogen.exportieren", "personalakte.lesen", "verguetung.lesen:team", "mitarbeitende.lesen:alle")
	token := e.holdOnly(t, office, "field@"+fx.Slug+".test", "nur-team")
	e.addEmployee(t, fx.ID, "Team Z")
	e.expect(t, 403, "GET", "/api/v1/employees/personnel-sheets.csv?team=Team%20Z", token, nil)
}

// Story: personalbogen-export: Export nachvollziehen
func TestPersonnelSheetCSVIsInTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	one := e.addEmployee(t, fx.ID, "Team Q1")
	two := e.addEmployee(t, fx.ID, "Team Q1")
	e.sheetCSV(t, office, "?team=Team%20Q1")
	rows := e.accessRows(t, `tenant_id = $1 AND entity = 'personnel_sheet'`, fx.ID)
	if len(rows) != 1 || rows[0].Route != "/api/v1/employees/personnel-sheets.csv" {
		t.Fatalf("access log %+v, want one entry of the CSV export", rows)
	}
	for _, id := range []string{one, two} {
		if !strings.Contains(rows[0].IDs, id) {
			t.Errorf("the entry %q lacks the employee %s", rows[0].IDs, id)
		}
	}
	if strings.Contains(rows[0].IDs, fx.EmployeeID) {
		t.Errorf("the entry %q names an employee who is not in Team Q1", rows[0].IDs)
	}
}
