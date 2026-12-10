//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"testing"
)

// Scenarios of openspec/changes/lohn-zulage-und-einsicht: the § 45b allowance apart from the base wage, and wages for the PDL and team leads.
func TestStoriesLohnZulageUndEinsicht(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: lohn-und-befristung: Grundlohn mit Zulage § 45b
	t.Run("Grundlohn mit Zulage § 45b", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{
			"validFrom": "2025-02-01", "hourlyCents": 1450, "allowance45bCents": 50})
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1450) || wage["allowance45bCents"] != float64(50) || wage["totalHourlyCents"] != float64(1500) {
			t.Errorf("currentWage = %v, want 1450 + 50 = 1500", wage)
		}
		entry := office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)[0]
		if entry["allowance45bCents"] != float64(50) || entry["totalHourlyCents"] != float64(1500) {
			t.Errorf("history entry = %v", entry)
		}
	})

	// Story: lohn-und-befristung: Kraft ohne Zulage
	t.Run("Kraft ohne Zulage", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": "2025-02-01", "hourlyCents": 1450})
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
		if wage["allowance45bCents"] != nil || wage["totalHourlyCents"] != float64(1450) {
			t.Errorf("currentWage = %v, want no allowance and a total of 1450", wage)
		}
	})

	// Story: lohn-und-befristung: Zulage nur mit Stundenlohn
	t.Run("Zulage nur mit Stundenlohn", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		res := office.must(t, http.StatusUnprocessableEntity, "POST", wagesPath(id), map[string]any{
			"validFrom": "2025-02-01", "monthlyCents": 55600, "allowance45bCents": 50}).object(t)
		fields, _ := res["fields"].(map[string]any)
		if fields["allowance45bCents"] != "needs_hourly" || res["message"] != "Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn" {
			t.Errorf("answer = %v", res)
		}
		if n := len(office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)); n != 0 {
			t.Errorf("%d wages saved", n)
		}
	})

	// Story: lohn-und-befristung: Nur Gesamtlohn in der Liste
	t.Run("Nur Gesamtlohn in der Liste", func(t *testing.T) {
		prefix := "E2E Lohn " + rand.Text()[:6]
		emails := cleanupImportedEmployees(t, office, prefix)
		file := csvFile("Nachname;Vorname;E-Mail;Gesamtlohn €/Std.", [][]string{{prefix + " Petra", "Petra", emails("petra"), "15,00"}})
		preview := importPreview(t, office, "employees", "gesamt.csv", file, nil, "").expectStatus(t, http.StatusOK).object(t)
		mapping := preview["mapping"].(map[string]any)
		if mapping["hourlyWage"] != "Gesamtlohn €/Std." {
			t.Fatalf("suggested mapping = %v, want Gesamtlohn as the base wage", mapping)
		}
		explicit := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "hourlyWage": "Gesamtlohn €/Std."}
		importRun(t, office, "employees", "gesamt.csv", file, explicit, "").expectStatus(t, http.StatusOK)
		petra := employeesNamed(t, office, prefix+" Petra")
		if len(petra) != 1 {
			t.Fatalf("%d employees imported", len(petra))
		}
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+petra[0]["id"].(string), nil).object(t)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) || wage["allowance45bCents"] != nil || wage["totalHourlyCents"] != float64(1500) {
			t.Errorf("Petra's wage = %v, want 15,00 € without allowance", wage)
		}
	})

	// Story: lohn-und-befristung: Zulage ohne Grundlohn im Import
	t.Run("Zulage ohne Grundlohn im Import", func(t *testing.T) {
		prefix := "E2E Lohn " + rand.Text()[:6]
		emails := cleanupImportedEmployees(t, office, prefix)
		rows := [][]string{
			{prefix + " A", "Anna", emails("a"), "14,50", "0,50"},
			{prefix + " B", "Berta", emails("b"), "14,50", ""},
			{prefix + " C", "Clara", emails("c"), "14,50", "0,50"},
			{prefix + " D", "Dora", emails("d"), "", "0,50"},
		}
		file := csvFile("Nachname;Vorname;E-Mail;Grundlohn €/Std.;Zulage §45b €/Std.", rows)
		mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail",
			"hourlyWage": "Grundlohn €/Std.", "allowance45b": "Zulage §45b €/Std."}
		issue := issueAt(t, importPreview(t, office, "employees", "zulage.csv", file, mapping, "").expectStatus(t, http.StatusOK).object(t), 4)
		if issue["column"] != "Zulage §45b €/Std." || issue["reason"] == "" {
			t.Errorf("issue = %v", issue)
		}
		importRun(t, office, "employees", "zulage.csv", file, mapping, "").expectStatus(t, http.StatusUnprocessableEntity)
		if n := len(employeesNamed(t, office, prefix)); n != 0 {
			t.Errorf("%d employees imported from a file with an error", n)
		}
		withoutD := csvFile("Nachname;Vorname;E-Mail;Grundlohn €/Std.;Zulage §45b €/Std.", rows[:3])
		importRun(t, office, "employees", "zulage.csv", withoutD, mapping, "").expectStatus(t, http.StatusOK)
		anna := employeesNamed(t, office, prefix+" A")
		if len(anna) != 1 {
			t.Fatalf("%d employees imported", len(anna))
		}
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+anna[0]["id"].(string), nil).object(t)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1450) || wage["allowance45bCents"] != float64(50) || wage["totalHourlyCents"] != float64(1500) {
			t.Errorf("Anna's wage = %v, want 14,50 € + 0,50 € = 15,00 €", wage)
		}
	})
}
