//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Story tests for the CSV import. Every file uses an E2E prefix, and imported
// records are ended, deactivated or blocked again when the test finishes.

func TestStoriesCsvImport(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	run := "E2E Import " + rand.Text()[:6]

	// Story: csv-import: Kunden importieren
	t.Run("Kunden importieren", func(t *testing.T) {
		base := time.Now().UnixNano() % 900000000
		var rows [][]string
		for i := 1; i <= 40; i++ {
			rows = append(rows, []string{fmt.Sprintf("%s %d", run, i), "Kunde", "01.02.1940", "Teststraße 1", "40217", "Düsseldorf",
				fmt.Sprintf("a%09d", base+int64(i))})
		}
		res := importRun(t, office, "clients", "kunden-altsystem.csv",
			csvFile("Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Versichertennummer", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
				"street": "Straße", "zip": "PLZ", "city": "Ort", "insuranceNumber": "Versichertennummer"}, "")
		res.expectStatus(t, http.StatusOK)
		clients := clientsNamed(t, office, run)
		if len(clients) != 40 {
			t.Fatalf("client list holds %d imported clients, want 40", len(clients))
		}
		if !strings.HasPrefix(clients[0]["insuranceNumber"].(string), "A") {
			t.Fatalf("insurance number %q was not normalized", clients[0]["insuranceNumber"])
		}
		t.Cleanup(func() {
			for _, client := range clientsNamed(t, office, run) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+client["id"].(string), map[string]any{"status": "ended"})
			}
		})
	})

	// Story: csv-import: Mitarbeitende importieren
	t.Run("Mitarbeitende importieren", func(t *testing.T) {
		prefix := "E2E Import Kraft " + rand.Text()[:6]
		var rows [][]string
		var emails []string
		for i := 1; i <= 12; i++ {
			email := fmt.Sprintf("e2e-import-%s-%d@example.invalid", strings.ToLower(rand.Text()[:6]), i)
			emails = append(emails, email)
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Petra", email, "E2E Import Team", "20,5", "Teilzeit"})
		}
		res := importRun(t, office, "employees", "mitarbeitende.csv",
			csvFile("Nachname;Vorname;E-Mail;Team;Wochenstunden;Beschäftigungsart", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail",
				"team": "Team", "weeklyHours": "Wochenstunden", "employmentType": "Beschäftigungsart"}, "")
		res.expectStatus(t, http.StatusOK)
		employees := employeesNamed(t, office, prefix)
		if len(employees) != 12 {
			t.Fatalf("employee list holds %d imported employees, want 12", len(employees))
		}
		for _, employee := range employees {
			if employee["team"] != "E2E Import Team" || employee["weeklyHours"] != 20.5 {
				t.Fatalf("employee = %v, want team and 20.5 hours", employee)
			}
		}
		t.Cleanup(func() {
			blockLogins(t, office, emails)
			for _, employee := range employeesNamed(t, office, prefix) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+employee["id"].(string), map[string]any{"active": false})
			}
		})
	})

	// Story: csv-import: Laufende Serien importieren
	t.Run("Laufende Serien importieren", func(t *testing.T) {
		w := newPlanWorld(t)
		client := w.client(t)
		employeeID := w.employee(t, "E2E Team")
		employee := w.office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employeeID, nil).object(t)
		name := fmt.Sprintf("%s %s", employee["firstName"], employee["lastName"])
		clientName := fmt.Sprintf("%s %s", client["firstName"], client["lastName"])
		var rows [][]string
		for weekday := 1; weekday <= 7; weekday++ {
			for slot := 0; slot < 3; slot++ {
				rows = append(rows, []string{clientName, name, fmt.Sprint(weekday),
					fmt.Sprintf("%02d:00", 4+slot), fmt.Sprintf("%02d:30", 4+slot), day(localToday())})
			}
		}
		for slot := 0; slot < 4; slot++ {
			rows = append(rows, []string{clientName, name, "1", fmt.Sprintf("%02d:00", 8+slot), fmt.Sprintf("%02d:30", 8+slot), day(localToday())})
		}
		res := importRun(t, w.office, "assignments", "serien.csv",
			csvFile("Kunde;Mitarbeiter;Wochentag;Beginn;Ende;Gültig ab", rows),
			map[string]string{"client": "Kunde", "employee": "Mitarbeiter", "weekday": "Wochentag",
				"startTime": "Beginn", "endTime": "Ende", "validFrom": "Gültig ab"}, "")
		res.expectStatus(t, http.StatusOK)

		assignments := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t)
		mine := 0
		for _, assignment := range assignments {
			if assignment["clientId"] == client["id"] {
				mine++
			}
		}
		if mine != 25 {
			t.Fatalf("weekly plan holds %d imported series, want 25", mine)
		}
		visits := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+client["id"].(string), nil).items(t)
		if len(visits) == 0 {
			t.Fatal("the imported series created no visits")
		}
		t.Cleanup(func() {
			for _, assignment := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
				if assignment["clientId"] != client["id"] {
					continue
				}
				w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+assignment["id"].(string), nil)
			}
			for _, visit := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+client["id"].(string), nil).items(t) {
				if visit["status"] == "planned" || visit["status"] == "in_progress" {
					w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+visit["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
		})
	})

	// Story: csv-import: Spalten zuordnen und Vorschau
	t.Run("Spalten zuordnen und Vorschau", func(t *testing.T) {
		prefix := run + " Vorschau"
		var rows [][]string
		for i := 1; i <= 25; i++ {
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Kunde", "01.02.1940", "Teststraße 1", "40217", "Düsseldorf",
				fmt.Sprintf("A%09d", 100+i)})
		}
		content := csvFile("Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Vers.-Nr", rows)
		mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
			"street": "Straße", "zip": "PLZ", "city": "Ort", "insuranceNumber": "Vers.-Nr"}
		before := len(clientsNamed(t, office, prefix))
		preview := importPreview(t, office, "clients", "kunden.csv", content, mapping, "")
		preview.expectStatus(t, http.StatusOK)
		out := preview.object(t)
		previewRows, _ := out["rows"].([]any)
		if len(previewRows) != 20 {
			t.Fatalf("preview holds %d rows, want 20", len(previewRows))
		}
		first := previewRows[0].(map[string]any)
		if first["Geburtsdatum"] != "1940-02-01" {
			t.Fatalf("preview row = %v, want 1940-02-01", first)
		}
		if after := len(clientsNamed(t, office, prefix)); after != before {
			t.Fatalf("the preview changed the client list: %d -> %d", before, after)
		}
	})

	// Story: csv-import: Pflichtfeld ohne Spalte
	t.Run("Pflichtfeld ohne Spalte", func(t *testing.T) {
		content := "Vorname;Geb.-Datum\nKunde;01.02.1940\n"
		mapping := map[string]string{"firstName": "Vorname", "birthDate": "Geb.-Datum"}
		preview := importPreview(t, office, "clients", "kunden.csv", content, mapping, "")
		preview.expectStatus(t, http.StatusOK)
		if out := preview.object(t); out["message"] != "Nachname ist keiner Spalte zugeordnet" {
			t.Fatalf("preview message = %v", out["message"])
		}
		importRun(t, office, "clients", "kunden.csv", content, mapping, "").expectStatus(t, http.StatusUnprocessableEntity)
	})

	// Story: csv-import: Preset speichern und wiederverwenden
	t.Run("Preset speichern und wiederverwenden", func(t *testing.T) {
		name := "Altsystem Kunden " + rand.Text()[:6]
		mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "zip": "PLZ"}
		created := office.must(t, http.StatusCreated, "POST", "/api/v1/import/presets", map[string]any{
			"kind": "clients", "name": name, "mapping": mapping,
		}).object(t)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/import/presets/"+created["id"].(string), nil)
		})
		preview := importPreview(t, office, "clients", "zweite.csv", "Nachname;Vorname;PLZ\nMuster;Erika;40217\n", nil, created["id"].(string))
		preview.expectStatus(t, http.StatusOK)
		if out := preview.object(t); out["mapping"].(map[string]any)["lastName"] != "Nachname" {
			t.Fatalf("preset did not map the columns: %v", out["mapping"])
		}
		listed := office.must(t, http.StatusOK, "GET", "/api/v1/import/presets?kind=clients", nil).items(t)
		found := false
		for _, preset := range listed {
			if preset["name"] == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("preset list does not name %q", name)
		}
	})

	// Story: csv-import: Preset mit fehlender Spalte
	t.Run("Preset mit fehlender Spalte", func(t *testing.T) {
		name := "Altsystem ohne PLZ " + rand.Text()[:6]
		created := office.must(t, http.StatusCreated, "POST", "/api/v1/import/presets", map[string]any{
			"kind": "clients", "name": name,
			"mapping": map[string]string{"lastName": "Nachname", "firstName": "Vorname", "zip": "PLZ"},
		}).object(t)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/import/presets/"+created["id"].(string), nil)
		})
		preview := importPreview(t, office, "clients", "ohne-plz.csv", "Nachname;Vorname\nMuster;Erika\n", nil, created["id"].(string))
		preview.expectStatus(t, http.StatusOK)
		out := preview.object(t)
		missing, _ := out["missingColumns"].([]any)
		if len(missing) != 1 || missing[0] != "PLZ" {
			t.Fatalf("missing columns = %v, want [PLZ]", missing)
		}
		if out["mapping"].(map[string]any)["lastName"] != "Nachname" {
			t.Fatalf("the other mappings were lost: %v", out["mapping"])
		}
	})

	// Story: csv-import: Eine fehlerhafte Zeile verhindert den Import
	t.Run("Eine fehlerhafte Zeile verhindert den Import", func(t *testing.T) {
		prefix := run + " Fehler"
		var rows [][]string
		for i := 1; i <= 40; i++ {
			insurance := fmt.Sprintf("A%09d", 200+i)
			if i == 17 {
				insurance = "12345"
			}
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Kunde", "01.02.1940", insurance})
		}
		res := importRun(t, office, "clients", "kunden.csv",
			csvFile("Nachname;Vorname;Geb.-Datum;Versichertennummer", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
				"insuranceNumber": "Versichertennummer"}, "")
		res.expectStatus(t, http.StatusUnprocessableEntity)
		issue := issueAt(t, res.object(t), 17)
		if issue["column"] != "Versichertennummer" || issue["reason"] == "" {
			t.Fatalf("row 17 = %v, want the insurance column and a reason", issue)
		}
		if clients := clientsNamed(t, office, prefix); len(clients) != 0 {
			t.Fatalf("a failed import left %d clients behind", len(clients))
		}
	})

	// Story: csv-import: Bestehender Kunde in der Datei
	t.Run("Bestehender Kunde in der Datei", func(t *testing.T) {
		prefix := run + " Dublette"
		existing := createStoryClient(t, office, newStoryClient())
		insurance := fmt.Sprintf("A%09d", 300+len(prefix))
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+existing["id"].(string), map[string]any{"insuranceNumber": insurance})
		var rows [][]string
		for i := 1; i <= 6; i++ {
			value := fmt.Sprintf("A%09d", 400+i)
			if i == 5 {
				value = insurance
			}
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Kunde", "01.02.1940", value})
		}
		res := importRun(t, office, "clients", "kunden.csv",
			csvFile("Nachname;Vorname;Geb.-Datum;Versichertennummer", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
				"insuranceNumber": "Versichertennummer"}, "")
		res.expectStatus(t, http.StatusUnprocessableEntity)
		if issue := issueAt(t, res.object(t), 5); issue["reason"] != "Kunde existiert bereits" {
			t.Fatalf("row 5 = %v, want Kunde existiert bereits", issue)
		}
		if clients := clientsNamed(t, office, prefix); len(clients) != 0 {
			t.Fatalf("the refused import created %d clients", len(clients))
		}
	})

	// Story: csv-import: Serie mit unbekanntem Kunden
	t.Run("Serie mit unbekanntem Kunden", func(t *testing.T) {
		w := newPlanWorld(t)
		employeeID := w.employee(t, "E2E Team")
		employee := w.office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employeeID, nil).object(t)
		name := fmt.Sprintf("%s %s", employee["firstName"], employee["lastName"])
		before := len(w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t))
		res := importRun(t, w.office, "assignments", "serien.csv",
			csvFile("Kunde;Mitarbeiter;Wochentag;Beginn;Ende;Gültig ab", [][]string{
				{"Niemand Bekannt", name, "1", "04:00", "04:30", day(localToday())},
			}),
			map[string]string{"client": "Kunde", "employee": "Mitarbeiter", "weekday": "Wochentag",
				"startTime": "Beginn", "endTime": "Ende", "validFrom": "Gültig ab"}, "")
		res.expectStatus(t, http.StatusUnprocessableEntity)
		if issue := issueAt(t, res.object(t), 1); issue["reason"] != "Kunde nicht gefunden" {
			t.Fatalf("row 1 = %v, want Kunde nicht gefunden", issue)
		}
		after := len(w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t))
		if after != before {
			t.Fatalf("the refused series import created %d series", after-before)
		}
	})

	// Story: csv-import: Zugänge für alle importierten Mitarbeitenden
	t.Run("Zugänge für alle importierten Mitarbeitenden", func(t *testing.T) {
		prefix := "E2E Import Zugang " + rand.Text()[:6]
		var rows [][]string
		var emails []string
		for i := 1; i <= 12; i++ {
			email := fmt.Sprintf("e2e-zugang-%s-%d@example.invalid", strings.ToLower(rand.Text()[:6]), i)
			emails = append(emails, email)
			rows = append(rows, []string{fmt.Sprintf("%s %d", prefix, i), "Petra", email})
		}
		res := importRun(t, office, "employees", "mitarbeitende.csv",
			csvFile("Nachname;Vorname;E-Mail", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail"}, "")
		res.expectStatus(t, http.StatusOK)
		links, _ := res.object(t)["invitationLinks"].([]any)
		if len(links) != 12 {
			t.Fatalf("the answer holds %d invitation links, want 12", len(links))
		}
		users := map[string]map[string]any{}
		for _, user := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			users[fmt.Sprint(user["email"])] = user
		}
		for _, email := range emails {
			user := users[email]
			if user == nil {
				t.Fatalf("no login for %s", email)
			}
			if user["hasPassword"] != false {
				t.Fatalf("%s has a password", email)
			}
			roles := fmt.Sprint(user["roles"])
			if !strings.Contains(roles, "betreuungskraft") {
				t.Fatalf("%s has roles %v, want betreuungskraft", email, user["roles"])
			}
		}
		t.Cleanup(func() {
			blockLogins(t, office, emails)
			for _, employee := range employeesNamed(t, office, prefix) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+employee["id"].(string), map[string]any{"active": false})
			}
		})
	})

	// Story: csv-import: Einladungslinks nur einmal
	t.Run("Einladungslinks nur einmal", func(t *testing.T) {
		prefix := "E2E Import Einmal " + rand.Text()[:6]
		email := fmt.Sprintf("e2e-einmal-%s@example.invalid", strings.ToLower(rand.Text()[:6]))
		res := importRun(t, office, "employees", "mitarbeitende.csv",
			csvFile("Nachname;Vorname;E-Mail", [][]string{{prefix, "Petra", email}}),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail"}, "")
		res.expectStatus(t, http.StatusOK)
		links, _ := res.object(t)["invitationLinks"].([]any)
		if len(links) != 1 {
			t.Fatalf("links = %v", links)
		}
		first := links[0].(map[string]any)
		oldToken := first["token"].(string)
		if oldToken == "" {
			t.Fatal("the import did not return an invitation link")
		}

		var userID string
		for _, user := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if user["email"] == email {
				userID = user["id"].(string)
			}
		}
		if userID == "" {
			t.Fatalf("no login for %s", email)
		}
		// The link lives only in the import answer; the login lists no link.
		for _, user := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if user["email"] == email && user["link"] != nil {
				t.Fatalf("the link is still retrievable: %v", user)
			}
		}
		again := office.must(t, http.StatusOK, "POST", "/api/v1/users/"+userID+"/invitation", nil).object(t)
		newToken, _ := again["token"].(string)
		if newToken == "" || newToken == oldToken {
			t.Fatalf("resending produced %q, want a new link", newToken)
		}
		anonymous(base).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": oldToken, "password": storyPassword()})
		anonymous(base).must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": newToken, "password": storyPassword()})

		t.Cleanup(func() {
			blockLogins(t, office, []string{email})
			for _, employee := range employeesNamed(t, office, prefix) {
				office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+employee["id"].(string), map[string]any{"active": false})
			}
		})
	})

	// Story: csv-import: Vergebene E-Mail-Adresse
	t.Run("Vergebene E-Mail-Adresse", func(t *testing.T) {
		prefix := "E2E Import Belegt " + rand.Text()[:6]
		existing := inviteStoryAccount(t, office, "betreuungskraft")
		rows := [][]string{
			{prefix + " 1", "Petra", fmt.Sprintf("e2e-frei-%s@example.invalid", strings.ToLower(rand.Text()[:6]))},
			{prefix + " 2", "Petra", fmt.Sprintf("e2e-frei-%s@example.invalid", strings.ToLower(rand.Text()[:6]))},
			{prefix + " 3", "Petra", existing.email},
		}
		res := importRun(t, office, "employees", "mitarbeitende.csv",
			csvFile("Nachname;Vorname;E-Mail", rows),
			map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail"}, "")
		res.expectStatus(t, http.StatusUnprocessableEntity)
		if issue := issueAt(t, res.object(t), 3); issue["reason"] != "E-Mail-Adresse schon vergeben" {
			t.Fatalf("row 3 = %v, want E-Mail-Adresse schon vergeben", issue)
		}
		if employees := employeesNamed(t, office, prefix); len(employees) != 0 {
			t.Fatalf("the refused import created %d employees", len(employees))
		}
	})

	// Story: csv-import: Ohne Berechtigung
	t.Run("Ohne Berechtigung", func(t *testing.T) {
		petra := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
		importRun(t, petra, "clients", "kunden.csv", "Nachname;Vorname\nMuster;Erika\n",
			map[string]string{"lastName": "Nachname", "firstName": "Vorname"}, "").expectStatus(t, http.StatusForbidden)
	})
}

func (r response) expectStatus(t *testing.T, want int) response {
	t.Helper()
	if r.status != want {
		t.Fatalf("status %d, want %d: %s", r.status, want, r.body)
	}
	return r
}

func csvFile(header string, rows [][]string) string {
	var out strings.Builder
	out.WriteString(header)
	out.WriteString("\n")
	for _, row := range rows {
		out.WriteString(strings.Join(row, ";"))
		out.WriteString("\n")
	}
	return out.String()
}

func importPreview(t *testing.T, s *session, kind, fileName, content string, mapping map[string]string, presetID string) response {
	t.Helper()
	body := map[string]any{"fileName": fileName, "content": content, "mapping": mapping}
	if presetID != "" {
		body["presetId"] = presetID
	}
	return s.send(t, "POST", "/api/v1/import/"+kind+"/preview", body, nil)
}

func importRun(t *testing.T, s *session, kind, fileName, content string, mapping map[string]string, presetID string) response {
	t.Helper()
	body := map[string]any{"fileName": fileName, "content": content, "mapping": mapping}
	if presetID != "" {
		body["presetId"] = presetID
	}
	return s.send(t, "POST", "/api/v1/import/"+kind, body, nil)
}

func issueAt(t *testing.T, out map[string]any, row float64) map[string]any {
	t.Helper()
	items, _ := out["errors"].([]any)
	for _, entry := range items {
		item, _ := entry.(map[string]any)
		if item["row"] == row {
			return item
		}
	}
	t.Fatalf("no issue for row %v in %v", row, out)
	return nil
}

func clientsNamed(t *testing.T, s *session, query string) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/clients?"+url.Values{"query": {query}}.Encode(), nil).items(t)
}

func employeesNamed(t *testing.T, s *session, query string) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/employees?active=all&"+url.Values{"query": {query}}.Encode(), nil).items(t)
}

// blockLogins blocks the imported logins again, so no E2E login keeps working.
func blockLogins(t *testing.T, office *session, emails []string) {
	t.Helper()
	wanted := map[string]bool{}
	for _, email := range emails {
		wanted[email] = true
	}
	for _, user := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
		if wanted[fmt.Sprint(user["email"])] {
			office.must(t, http.StatusOK, "POST", "/api/v1/users/"+user["id"].(string)+"/block", nil)
		}
	}
}
