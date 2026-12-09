//go:build e2e

package e2etest

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func wagesPath(employeeID string) string { return "/api/v1/employees/" + employeeID + "/wages" }

// Scenarios of openspec/changes/import-lohn-45b-befristung: wages, fixed-term contracts and the relief amount in master data and import.
func TestStoriesImportLohn45bBefristung(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: lohn-und-befristung: Stundenlohn erfassen
	t.Run("Stundenlohn erfassen", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		from := day(localToday().AddDate(0, 0, -5))
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": from, "hourlyCents": 1500})
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) || wage["validFrom"] != from {
			t.Fatalf("currentWage = %v", wage)
		}
		changes := office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=employee_wage&limit=5", nil).object(t)
		if raw := fmt.Sprint(changes["items"]); !strings.Contains(raw, "hourly_cents") {
			t.Errorf("the change log does not name the amount: %s", raw)
		}
	})

	// Story: lohn-und-befristung: Lohnerhöhung ab einem Datum
	t.Run("Lohnerhöhung ab einem Datum", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday().AddDate(0, 0, -30)), "hourlyCents": 1500})
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday().AddDate(0, 0, 30)), "hourlyCents": 1560})
		items := office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)
		if len(items) != 2 || items[0]["hourlyCents"] != float64(1560) || items[1]["hourlyCents"] != float64(1500) {
			t.Fatalf("history = %v, want the raise first", items)
		}
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) {
			t.Fatalf("currentWage = %v, the raise is not due yet", wage)
		}
	})

	// Story: lohn-und-befristung: Monatsgehalt statt Stundenlohn
	t.Run("Monatsgehalt statt Stundenlohn", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday()), "monthlyCents": 55600})
		wage := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
		if wage["monthlyCents"] != float64(55600) || wage["hourlyCents"] != nil {
			t.Fatalf("currentWage = %v", wage)
		}
	})

	// Story: lohn-und-befristung: Lohn ohne Betrag
	t.Run("Lohn ohne Betrag", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		for _, body := range []map[string]any{
			{"validFrom": day(localToday())},
			{"validFrom": day(localToday()), "hourlyCents": 0, "monthlyCents": 0},
		} {
			res := office.must(t, http.StatusBadRequest, "POST", wagesPath(id), body).object(t)
			if res["message"] != "Bitte einen Stundenlohn oder ein Monatsgehalt angeben" {
				t.Errorf("message = %v", res["message"])
			}
		}
		if n := len(office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)); n != 0 {
			t.Errorf("%d wages saved", n)
		}
	})

	// Story: lohn-und-befristung: Lohn nur für Berechtigte
	t.Run("Lohn nur für Berechtigte", func(t *testing.T) {
		id, _ := createStoryEmployee(t, office)
		office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday()), "hourlyCents": 1500})
		nicole := storyTeamLead(t, base, office)
		nicoleEmployee := nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)
		if _, ok := nicoleEmployee["currentWage"]; ok {
			t.Errorf("the team lead sees a wage: %v", nicoleEmployee)
		}
		nicole.must(t, http.StatusForbidden, "GET", wagesPath(id), nil)
		for _, e := range nicole.must(t, http.StatusOK, "GET", "/api/v1/employees", nil).items(t) {
			if _, ok := e["currentWage"]; ok {
				t.Fatalf("the team lead sees a wage in the list: %v", e)
			}
		}
		petra := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
		petra.must(t, http.StatusForbidden, "GET", wagesPath(id), nil)
		petra.must(t, http.StatusForbidden, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday()), "hourlyCents": 9900})
		petra.must(t, http.StatusForbidden, "GET", "/api/v1/employees/"+id, nil)
	})

	// Story: lohn-und-befristung: Befristung erfassen
	t.Run("Befristung erfassen", func(t *testing.T) {
		id, employee := createStoryEmployee(t, office)
		employee["contractEnd"] = day(localToday().AddDate(0, 0, 60))
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
		got := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)
		if end, _ := got["contractEnd"].(string); !strings.HasPrefix(end, employee["contractEnd"].(string)) {
			t.Errorf("contractEnd = %v", got["contractEnd"])
		}
		if got["exitDate"] != nil {
			t.Errorf("exitDate = %v", got["exitDate"])
		}
	})

	// Story: lohn-und-befristung: Befristung endet bald
	t.Run("Befristung endet bald", func(t *testing.T) {
		pending(t, "Mitarbeiterliste markiert keine Befristung (import-lohn-45b-befristung, Task 3.1)")
	})

	// Story: lohn-und-befristung: Serie über die Befristung hinaus
	t.Run("Serie über die Befristung hinaus", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		team := nicole.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["team"].(string)
		id, employee := createStoryEmployeeIn(t, office, team)
		end := localToday().AddDate(0, 0, 10)
		employee["contractEnd"] = day(end)
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
		client := createStoryClient(t, office, newStoryClient())
		serviceID := office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t)[0]["id"].(string)

		res := nicole.must(t, http.StatusCreated, "POST", "/api/v1/assignments", map[string]any{
			"clientId": client["id"], "employeeId": id, "serviceTypeId": serviceID, "weekday": isoWeekday(localToday()),
			"startTime": "09:00", "endTime": "10:00", "validFrom": day(localToday()), "active": true, "notes": e2ePrefix,
		}).object(t)
		series := res["id"].(string)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+series, nil)
			for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+client["id"].(string), nil).items(t) {
				if v["status"] == "planned" || v["status"] == "in_progress" {
					office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
		})
		want := "Die Befristung von " + e2ePrefix + " endet am " + end.Format("02.01.2006")
		if raw := fmt.Sprint(res["warnings"]); !strings.Contains(raw, want) {
			t.Errorf("warnings = %v, want %q", res["warnings"], want)
		}
	})

	// Story: lohn-und-befristung: Befristung vor dem Eintritt
	t.Run("Befristung vor dem Eintritt", func(t *testing.T) {
		id, employee := createStoryEmployee(t, office)
		employee["contractEnd"] = day(localToday().AddDate(0, -6, 0))
		res := office.must(t, http.StatusUnprocessableEntity, "PUT", "/api/v1/employees/"+id, employee).object(t)
		if fields, _ := res["fields"].(map[string]any); fields["contractEnd"] != "before_start" {
			t.Errorf("fields = %v", res["fields"])
		}
		delete(employee, "contractEnd") // the cleanup saves this map again
	})

	// Story: lohn-und-befristung: Matthias' Mitarbeiterliste mit Lohn und Befristung
	t.Run("Matthias' Mitarbeiterliste mit Lohn und Befristung", func(t *testing.T) {
		preview, found := importMatthiasEmployees(t, office)
		mapping := preview["mapping"].(map[string]any)
		if mapping["contractEnd"] != "Befristet bis" || mapping["hourlyWage"] != "Gesamtlohn €/Std." {
			t.Errorf("suggested mapping = %v", mapping)
		}
		for field, column := range mapping {
			if strings.Contains(column.(string), "Rechnerischer Monatsbruttolohn") || strings.Contains(column.(string), "Grundlohn") || strings.Contains(column.(string), "Zulage") {
				t.Errorf("%s is mapped to the computed column %v", field, column)
			}
		}
		sandra := found["Sandra Hoffmeister"]
		if end, _ := sandra["contractEnd"].(string); !strings.HasPrefix(end, "2027-01-31") {
			t.Errorf("Sandra's contractEnd = %v", sandra["contractEnd"])
		}
		wage, _ := sandra["currentWage"].(map[string]any)
		if wage["hourlyCents"] != float64(1500) || wage["validFrom"] != "2025-02-01" || wage["monthlyCents"] != nil {
			t.Errorf("Sandra's wage = %v", wage)
		}
	})

	// Story: lohn-und-befristung: Lohn gültig ab im Import
	t.Run("Lohn gültig ab im Import", func(t *testing.T) {
		prefix := "E2E Lohn " + rand.Text()[:6]
		emails := cleanupImportedEmployees(t, office, prefix)
		rows := [][]string{
			{prefix + " Petra", "Petra", emails("petra"), "15,60", "01.04.2027", "01.07.2024"},
			{prefix + " Claudia", "Claudia", emails("claudia"), "15,00 €", "", "01.07.2025"},
		}
		importRun(t, office, "employees", "lohn.csv",
			csvFile("Nachname;Vorname;E-Mail;Stundenlohn;Lohn gültig ab;Eintrittsdatum", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "hourlyWage": "Stundenlohn",
				"wageValidFrom": "Lohn gültig ab", "startDate": "Eintrittsdatum"}, "").expectStatus(t, http.StatusOK)
		for name, want := range map[string]struct {
			cents float64
			from  string
		}{"Petra": {1560, "2027-04-01"}, "Claudia": {1500, "2025-07-01"}} {
			employee := employeesNamed(t, office, prefix+" "+name)
			if len(employee) != 1 {
				t.Fatalf("%s: %d employees", name, len(employee))
			}
			wages := office.must(t, http.StatusOK, "GET", wagesPath(employee[0]["id"].(string)), nil).items(t)
			if len(wages) != 1 || wages[0]["hourlyCents"] != want.cents || wages[0]["validFrom"] != want.from {
				t.Errorf("%s: wages = %v, want %v from %s", name, wages, want.cents, want.from)
			}
		}
	})

	// Story: lohn-und-befristung: Unlesbarer Lohn im Import
	t.Run("Unlesbarer Lohn im Import", func(t *testing.T) {
		prefix := "E2E Lohn " + rand.Text()[:6]
		emails := cleanupImportedEmployees(t, office, prefix)
		rows := [][]string{
			{prefix + " A", "Anna", emails("a"), "15,00"},
			{prefix + " B", "Berta", emails("b"), "15,50"},
			{prefix + " C", "Clara", emails("c"), "fünfzehn"},
		}
		file := csvFile("Nachname;Vorname;E-Mail;Stundenlohn", rows)
		mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "hourlyWage": "Stundenlohn"}
		issue := issueAt(t, importPreview(t, office, "employees", "lohn.csv", file, mapping, "").expectStatus(t, http.StatusOK).object(t), 3)
		if issue["column"] != "Stundenlohn" || issue["reason"] == "" {
			t.Errorf("issue = %v", issue)
		}
		importRun(t, office, "employees", "lohn.csv", file, mapping, "").expectStatus(t, http.StatusUnprocessableEntity)
		if n := len(employeesNamed(t, office, prefix)); n != 0 {
			t.Errorf("%d employees imported from a file with an error", n)
		}
	})

	// Story: lohn-und-befristung: Lohnspalten ohne Berechtigung
	t.Run("Lohnspalten ohne Berechtigung", func(t *testing.T) {
		pdl := login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))
		prefix := "E2E Lohn " + rand.Text()[:6]
		emails := cleanupImportedEmployees(t, office, prefix)
		file := csvFile("Nachname;Vorname;E-Mail;Gesamtlohn €/Std.", [][]string{{prefix + " A", "Anna", emails("a"), "15,00"}})
		explicit := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "hourlyWage": "Gesamtlohn €/Std."}
		for _, run := range []func() response{
			func() response { return importPreview(t, pdl, "employees", "lohn.csv", file, explicit, "") },
			func() response { return importRun(t, pdl, "employees", "lohn.csv", file, explicit, "") },
		} {
			res := run().expectStatus(t, http.StatusForbidden).object(t)
			if res["message"] != "Keine Berechtigung für Lohnangaben" {
				t.Errorf("message = %v", res["message"])
			}
		}
		if n := len(employeesNamed(t, office, prefix)); n != 0 {
			t.Fatalf("%d employees imported without the right", n)
		}

		// The wage column is not suggested to them; unmapped, the import works.
		preview := importPreview(t, pdl, "employees", "lohn.csv", file, nil, "").expectStatus(t, http.StatusOK).object(t)
		if _, mapped := preview["mapping"].(map[string]any)["hourlyWage"]; mapped {
			t.Errorf("the wage column is suggested to the PDL: %v", preview["mapping"])
		}
		without := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail"}
		importRun(t, pdl, "employees", "lohn.csv", file, without, "").expectStatus(t, http.StatusOK)
		got := employeesNamed(t, office, prefix)
		if len(got) != 1 {
			t.Fatalf("%d employees imported", len(got))
		}
		if wages := office.must(t, http.StatusOK, "GET", wagesPath(got[0]["id"].(string)), nil).items(t); len(wages) != 0 {
			t.Errorf("wages = %v", wages)
		}
	})

	// Story: entlastungsbetrag-nutzung: Anspruch aus dem Pflegegrad
	t.Run("Anspruch aus dem Pflegegrad", func(t *testing.T) {
		meier := newStoryClient()
		meier["careLevel"] = 2
		meierID := createStoryClient(t, office, meier)["id"].(string)
		krause := newStoryClient()
		krause["careLevel"] = 0
		krauseID := createStoryClient(t, office, krause)["id"].(string)

		got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+meierID, nil).object(t)
		rate := got["budget"].(map[string]any)["monthlyRateCents"]
		if rate == float64(0) || got["reliefEntitlementCents"] != rate {
			t.Errorf("reliefEntitlementCents = %v, want the budget rate %v", got["reliefEntitlementCents"], rate)
		}
		if got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+krauseID, nil).object(t); got["reliefEntitlementCents"] != float64(0) {
			t.Errorf("a client without a care level has an entitlement of %v", got["reliefEntitlementCents"])
		}

		meier["budgetCents"] = 10000
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+meierID, meier)
		if got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+meierID, nil).object(t); got["reliefEntitlementCents"] != float64(10000) {
			t.Errorf("reliefEntitlementCents = %v, want the client's own amount", got["reliefEntitlementCents"])
		}
	})

	// Story: entlastungsbetrag-nutzung: Nutzung erfassen
	t.Run("Nutzung erfassen", func(t *testing.T) {
		meier := newStoryClient()
		meier["careLevel"] = 2
		created := createStoryClient(t, office, meier)
		id := created["id"].(string)
		if created["reliefInUse"] != nil {
			t.Fatalf("reliefInUse = %v, want not recorded", created["reliefInUse"])
		}

		meier["reliefInUse"] = false
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, meier)
		got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t)
		if got["reliefInUse"] != false || got["reliefEntitlementCents"] == float64(0) {
			t.Errorf("client = in use %v, entitlement %v", got["reliefInUse"], got["reliefEntitlementCents"])
		}

		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		versions, _ := historyOf(t, office, "client", id)
		if newest := versions[0]; newest["actorUserId"] != me["id"] || !reflect.DeepEqual(fieldsOf(newest), []string{"relief_in_use"}) {
			t.Errorf("newest version = %v, want a change of relief_in_use by %v", newest, me["id"])
		}

		delete(meier, "reliefInUse")
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, meier)
		if got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t); got["reliefInUse"] != false {
			t.Errorf("a save without reliefInUse changed it to %v", got["reliefInUse"])
		}
	})

	// Story: entlastungsbetrag-nutzung: Kunden nach Nutzung filtern
	t.Run("Kunden nach Nutzung filtern", func(t *testing.T) {
		ids := map[string]string{}
		for name, use := range map[string]any{"true": true, "false": false, "unknown": nil} {
			client := newStoryClient()
			client["reliefInUse"] = use
			ids[name] = createStoryClient(t, office, client)["id"].(string)
		}
		for filter, want := range map[string]string{"true": "true", "false": "false", "unknown": "unknown"} {
			seen := map[string]bool{}
			for _, c := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?reliefInUse="+filter, nil).items(t) {
				seen[c["id"].(string)] = true
			}
			for name, id := range ids {
				if seen[id] != (name == want) {
					t.Errorf("reliefInUse=%s lists the %q client: %v", filter, name, seen[id])
				}
			}
		}
		office.must(t, http.StatusBadRequest, "GET", "/api/v1/clients?reliefInUse=vielleicht", nil)
	})

	// Story: entlastungsbetrag-nutzung: Entlastungsbetrag importieren
	t.Run("Entlastungsbetrag importieren", func(t *testing.T) {
		rate := reliefRate(t, office)
		prefix := "E2E Entlastung " + rand.Text()[:6]
		euro := func(cents int) string { return fmt.Sprintf("%d,%02d", cents/100, cents%100) }
		rows := [][]string{
			{prefix + " Meier", "Frau", "01.02.1940", "2", "ja", euro(rate)},
			{prefix + " Krause", "Herr", "01.02.1941", "2", "nein", ""},
			{prefix + " Lange", "Frau", "01.02.1942", "2", "x", "100,00"},
			{prefix + " Offen", "Herr", "01.02.1943", "2", "", ""},
		}
		importRun(t, office, "clients", "kunden.csv",
			csvFile("Nachname;Vorname;Geburtsdatum;Pflegegrad;Entlastungsbetrag genutzt;Entlastungsbetrag (€/Monat)", rows),
			nil, "").expectStatus(t, http.StatusOK)
		t.Cleanup(func() {
			for _, c := range clientsNamed(t, office, prefix) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+c["id"].(string), map[string]any{"status": "ended"})
			}
		})
		want := map[string]struct {
			use    any
			amount any
		}{"Meier": {true, nil}, "Krause": {false, nil}, "Lange": {true, float64(10000)}, "Offen": {nil, nil}}
		for name, w := range want {
			clients := clientsNamed(t, office, prefix+" "+name)
			if len(clients) != 1 {
				t.Fatalf("%s: %d clients", name, len(clients))
			}
			c := clients[0]
			if c["reliefInUse"] != w.use || c["budgetCents"] != w.amount {
				t.Errorf("%s: reliefInUse %v, budgetCents %v, want %v, %v", name, c["reliefInUse"], c["budgetCents"], w.use, w.amount)
			}
		}
		for name, cents := range map[string]int{"Meier": rate, "Lange": 10000} {
			id := clientsNamed(t, office, prefix+" "+name)[0]["id"].(string)
			if got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t)["reliefEntitlementCents"]; got != float64(cents) {
				t.Errorf("%s: reliefEntitlementCents = %v, want %d", name, got, cents)
			}
		}
	})

	// Story: entlastungsbetrag-nutzung: Unlesbare Nutzung im Import
	t.Run("Unlesbare Nutzung im Import", func(t *testing.T) {
		prefix := "E2E Entlastung " + rand.Text()[:6]
		var rows [][]string
		for i := 1; i <= 7; i++ {
			use := "ja"
			if i == 7 {
				use = "vielleicht"
			}
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Frau", "01.02.1940", use})
		}
		file := csvFile("Nachname;Vorname;Geburtsdatum;Entlastungsbetrag genutzt", rows)
		out := importPreview(t, office, "clients", "kunden.csv", file, nil, "").expectStatus(t, http.StatusOK).object(t)
		if issue := issueAt(t, out, 7); issue["reason"] != "Bitte ja oder nein angeben" || issue["column"] != "Entlastungsbetrag genutzt" {
			t.Errorf("issue = %v", issue)
		}
		importRun(t, office, "clients", "kunden.csv", file, nil, "").expectStatus(t, http.StatusUnprocessableEntity)
		if n := len(clientsNamed(t, office, prefix)); n != 0 {
			t.Errorf("%d clients imported from a file with an error", n)
		}
	})
}

// cleanupImportedEmployees returns a maker of unique e-mail addresses for the
// employees named prefix, and erases them and their logins when the test ends.
func cleanupImportedEmployees(t *testing.T, office *session, prefix string) func(string) string {
	t.Helper()
	var emails []string
	t.Cleanup(func() {
		blockLogins(t, office, emails)
		for _, e := range employeesNamed(t, office, prefix) {
			eraseRecord(t, office, "employees", e["id"].(string), fullName(e))
		}
	})
	return func(local string) string {
		email := "e2e-" + local + "-" + strings.ToLower(rand.Text()[:8]) + "@example.invalid"
		emails = append(emails, email)
		return email
	}
}

// reliefRate is the monthly Entlastungsbetrag a client with a care level gets today.
func reliefRate(t *testing.T, office *session) int {
	t.Helper()
	client := newStoryClient()
	client["careLevel"] = 2
	id := createStoryClient(t, office, client)["id"].(string)
	got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t)
	return int(got["reliefEntitlementCents"].(float64))
}

// importMatthiasEmployees imports the ten employees of Matthias' workbook and
// returns the preview and the stored employees by name. It erases them again.
func importMatthiasEmployees(t *testing.T, office *session) (map[string]any, map[string]map[string]any) {
	t.Helper()
	const book = "matthias-testdaten.xlsx"
	rows := sampleRows(t, "mitarbeiterinnen-windows1252.csv")
	t.Cleanup(func() {
		var emails []string
		for _, row := range rows {
			emails = append(emails, row["E-Mail"])
		}
		blockLogins(t, office, emails)
		for _, row := range rows {
			for _, e := range employeesNamed(t, office, row["Nachname"]) {
				if e["firstName"] == row["Vorname"] && e["lastName"] == row["Nachname"] {
					eraseRecord(t, office, "employees", e["id"].(string), fullName(e))
				}
			}
		}
	})
	send := func(preview bool, mapping map[string]string) response {
		path := "/api/v1/import/employees"
		if preview {
			path += "/preview"
		}
		return office.send(t, "POST", path, map[string]any{"fileName": book, "sheet": "Mitarbeiterinnen",
			"contentBase64": base64.StdEncoding.EncodeToString(sampleFile(t, book)), "mapping": mapping}, nil)
	}
	preview := send(true, nil).expectStatus(t, http.StatusOK).object(t)
	mapping := map[string]string{}
	for field, column := range preview["mapping"].(map[string]any) {
		mapping[field] = column.(string)
	}
	if result := send(false, mapping).expectStatus(t, http.StatusOK).object(t); result["imported"] != 10.0 {
		t.Fatalf("result = %v", result)
	}
	found := map[string]map[string]any{}
	for _, row := range rows {
		name := row["Vorname"] + " " + row["Nachname"]
		for _, e := range employeesNamed(t, office, row["Nachname"]) {
			if e["firstName"] == row["Vorname"] && e["lastName"] == row["Nachname"] {
				found[name] = office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+e["id"].(string), nil).object(t)
			}
		}
		if found[name] == nil {
			t.Fatalf("%s was not imported", name)
		}
	}
	return preview, found
}
