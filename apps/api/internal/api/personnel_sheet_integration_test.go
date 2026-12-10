package api

import (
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
