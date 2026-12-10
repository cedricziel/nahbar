//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// sheetPDF is the text of the personnel sheet of an employee, whitespace collapsed.
func sheetPDF(t *testing.T, s *session, id string) string {
	t.Helper()
	r := s.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id+"/personnel-sheet.pdf", nil)
	if r.header.Get("Content-Type") != "application/pdf" || r.header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers %v, want a PDF that is not cached", r.header)
	}
	return strings.Join(strings.Fields(pdftest.Text(r.body)), " ")
}

// savePersonnel stores personnel details and a contract end on a story employee.
func savePersonnel(t *testing.T, office *session, id string, employee map[string]any, personnel map[string]any) {
	t.Helper()
	body := map[string]any{}
	for k, v := range employee {
		body[k] = v
	}
	body["personnel"] = personnel
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, body)
}

// pollSheetAccess reads the access log of the personnel sheet exports until done accepts it.
func pollSheetAccess(t *testing.T, office *session, query string, done func([]map[string]any) bool) []map[string]any {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		items := office.must(t, http.StatusOK, "GET", "/api/v1/access?entity=personnel_sheet&"+query, nil).items(t)
		if done(items) {
			return items
		}
		if time.Now().After(deadline) {
			t.Fatalf("access log for %q = %v", query, items)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// Scenarios of openspec/changes/personalbogen-export: the personnel sheet for the tax adviser, as PDF per employee and as CSV for a selection.
// The dates of the scenarios are examples: the tests use dates relative to today, because the wage valid today goes onto the sheet.
func TestStoriesPersonalbogenExport(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	pdl := login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))
	nicole := login(t, base, envOr("E2E_TEAMLEAD_EMAIL", "team@matthias.de"))

	// newPetra is a part-time employee with personnel details, a wage since the start of the year and a contract end.
	newPetra := func(t *testing.T) (string, string) {
		id, employee := createStoryEmployeeIn(t, office, "Team A")
		employee["weeklyHours"] = 20
		employee["contractEnd"] = day(localToday().AddDate(1, 0, 0))
		savePersonnel(t, office, id, employee, map[string]any{
			"socialSecurityNumber": "12010190A123", "taxId": "86095742719", "iban": "DE89 3704 0044 0532 0130 00", "accountHolder": "E2E Story",
		})
		from := day(localToday().AddDate(0, -1, 0))
		entry := office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": from, "hourlyCents": 1500}).object(t)["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", wagesPath(id)+"/"+entry, nil) })
		return id, from
	}

	// Story: personalbogen-export: Petras Personalbogen
	t.Run("Petras Personalbogen", func(t *testing.T) {
		id, from := newPetra(t)
		text := sheetPDF(t, office, id)
		end := localToday().AddDate(1, 0, 0)
		for _, want := range []string{
			"Personalbogen", "Stand " + localToday().Format("02.01.2006"), "12010190A123", "86095742719", "DE89370400440532013000",
			"Befristet bis " + end.Format("02.01.2006"), "15,00 €/Std. seit " + mustParseDay(t, from).Format("02.01.2006"),
		} {
			if !strings.Contains(text, want) {
				t.Errorf("Petras Personalbogen lacks %q: %s", want, text)
			}
		}
	})

	// Story: personalbogen-export: Minijob-Angaben im Personalbogen
	t.Run("Minijob-Angaben im Personalbogen", func(t *testing.T) {
		petra, _ := newPetra(t)
		andrea, employee := createStoryEmployeeIn(t, office, "Team A")
		employee["minijob"], employee["weeklyHours"] = true, 10
		savePersonnel(t, office, andrea, employee, map[string]any{"otherMinijob": true, "pensionInsuranceWaiver": true})
		minijob := sheetPDF(t, office, andrea)
		for _, want := range []string{"Weiterer Minijob Ja", "Befreiung von der Rentenversicherung Ja"} {
			if !strings.Contains(minijob, want) {
				t.Errorf("Andreas Personalbogen lacks %q: %s", want, minijob)
			}
		}
		if parttime := sheetPDF(t, office, petra); strings.Contains(parttime, "Weiterer Minijob") || strings.Contains(parttime, "Befreiung von der Rentenversicherung") {
			t.Errorf("Petras Personalbogen asks the minijob questions: %s", parttime)
		}
	})

	// Story: personalbogen-export: Team A für die Steuerberatung
	t.Run("Team A für die Steuerberatung", func(t *testing.T) {
		pending(t, "there is no personnel sheet CSV yet")
	})

	// Story: personalbogen-export: PDL und Teamleitung ohne Export
	t.Run("PDL und Teamleitung ohne Export", func(t *testing.T) {
		id, _ := newPetra(t)
		for _, who := range []*session{pdl, nicole} {
			who.must(t, http.StatusForbidden, "GET", "/api/v1/employees/"+id+"/personnel-sheet.pdf", nil)
			if perms := who.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["permissions"]; strings.Contains(strings.Join(toStrings(perms), ","), "personalbogen.exportieren") {
				t.Errorf("%s holds personalbogen.exportieren", who.email)
			}
		}
	})

	// Story: personalbogen-export: Export nachvollziehen
	t.Run("Export nachvollziehen", func(t *testing.T) {
		pending(t, "there is no personnel sheet export yet")
	})

	// Story: personalbogen-export: Abgelehnter Versuch im Protokoll
	t.Run("Abgelehnter Versuch im Protokoll", func(t *testing.T) {
		id, _ := newPetra(t)
		pdl.must(t, http.StatusForbidden, "GET", "/api/v1/employees/"+id+"/personnel-sheet.pdf", nil)
		items := pollSheetAccess(t, office, "entityId="+id, func(items []map[string]any) bool { return len(items) > 0 })
		if len(items) != 1 || items[0]["status"] != float64(403) || items[0]["userName"] == nil {
			t.Errorf("the log shows %v, want one refused attempt of the PDL", items)
		}
	})
}

func mustParseDay(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func toStrings(v any) []string {
	list, _ := v.([]any)
	out := make([]string, 0, len(list))
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
