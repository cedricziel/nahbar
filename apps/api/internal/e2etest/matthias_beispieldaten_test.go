//go:build e2e

package e2etest

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// The care service's sample data (testdata/matthias, invented persons) goes
// through the real import endpoints the wizard uses: preview, preset, import,
// second import. Where Nahbar cannot take a column, the test pins the loss, so
// closing a gap makes it fail and forces the expectation to be updated.
//
// Windows-1252 is what German Excel writes for "CSV (Trennzeichen-getrennt)",
// UTF-8 with BOM for "CSV UTF-8". Both files carry the same rows.

func sampleFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "matthias", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// sampleRows decodes a Windows-1252 fixture independently of the importer, so
// the expectations do not depend on the code under test.
func sampleRows(t *testing.T, name string) []map[string]string {
	t.Helper()
	text, err := charmap.Windows1252.NewDecoder().Bytes(sampleFile(t, name))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(bytes.NewReader(text))
	reader.Comma = ';'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]string
	for _, record := range records[1:] {
		row := map[string]string{}
		for i, column := range records[0] {
			row[column] = record[i]
		}
		rows = append(rows, row)
	}
	return rows
}

// isoDay turns a German date (14.03.1942) into the API's 1942-03-14.
func isoDay(german string) string {
	parts := strings.Split(german, ".")
	return parts[2] + "-" + parts[1] + "-" + parts[0]
}

func sampleImport(t *testing.T, s *session, kind string, preview bool, fileName string, data []byte,
	mapping map[string]string, presetID string) response {
	t.Helper()
	body := map[string]any{"fileName": fileName, "contentBase64": base64.StdEncoding.EncodeToString(data), "mapping": mapping}
	if presetID != "" {
		body["presetId"] = presetID
	}
	path := "/api/v1/import/" + kind
	if preview {
		path += "/preview"
	}
	return s.send(t, "POST", path, body, nil)
}

func savePreset(t *testing.T, s *session, kind, name string, mapping map[string]string) string {
	t.Helper()
	created := s.must(t, http.StatusCreated, "POST", "/api/v1/import/presets",
		map[string]any{"kind": kind, "name": name, "mapping": mapping}).object(t)
	id := created["id"].(string)
	t.Cleanup(func() { s.send(t, "DELETE", "/api/v1/import/presets/"+id, nil, nil) })
	return id
}

func presetNamed(t *testing.T, s *session, kind, name string) bool {
	t.Helper()
	for _, preset := range s.must(t, http.StatusOK, "GET", "/api/v1/import/presets?kind="+kind, nil).items(t) {
		if preset["name"] == name {
			return true
		}
	}
	return false
}

// eraseRecord removes an imported record again so a rerun against the same
// database sees no duplicates. It never fails the test.
func eraseRecord(t *testing.T, s *session, kind, id, name string) {
	t.Helper()
	res := s.send(t, "POST", "/api/v1/"+kind+"/"+id+"/erasure", map[string]any{"confirmName": name}, nil)
	if res.status != http.StatusOK {
		t.Logf("could not erase %s %s: %d %s", kind, name, res.status, res.body)
	}
}

// retirePayer removes a payer again, or deactivates one still in use, so later
// imports do not find its name twice. It never fails the test.
func retirePayer(t *testing.T, s *session, id string) {
	t.Helper()
	path := "/api/v1/payers/" + id
	if s.send(t, "DELETE", path, nil, nil).status != http.StatusConflict {
		return
	}
	payer := s.must(t, http.StatusOK, "GET", path, nil).object(t)
	body := map[string]any{"name": payer["name"], "type": payer["type"], "active": false}
	if res := s.send(t, "PUT", path, body, nil); res.status != http.StatusOK {
		t.Logf("could not deactivate payer %s: %d %s", id, res.status, res.body)
	}
}

// samplePayers creates the insurers of the sample data and removes them when
// the test ends; the client import refuses insurers the tenant does not know.
func samplePayers(t *testing.T, s *session) map[string]string {
	t.Helper()
	ids := map[string]string{}
	for _, name := range []string{"AOK NordWest", "Techniker Krankenkasse", "DAK-Gesundheit", "BARMER", "IKK classic"} {
		id := s.must(t, http.StatusCreated, "POST", "/api/v1/payers",
			map[string]any{"name": name, "type": "pflegekasse"}).object(t)["id"].(string)
		ids[name] = id
		t.Cleanup(func() { retirePayer(t, s, id) })
	}
	return ids
}

func fullName(record map[string]any) string {
	return fmt.Sprintf("%s %s", record["firstName"], record["lastName"])
}

func TestMatthiasSampleDataImport(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	run := strings.ToLower(rand.Text()[:6])

	t.Run("Kunden", func(t *testing.T) {
		const windows, withBOM = "kunden-windows1252.csv", "kunden-utf8-bom.csv"
		sample := sampleRows(t, windows)
		if len(sample) != 20 {
			t.Fatalf("fixture holds %d clients, want 20", len(sample))
		}
		t.Cleanup(func() {
			for _, row := range sample {
				for _, client := range clientsNamed(t, office, row["Nachname"]) {
					if client["firstName"] == row["Vorname"] && client["lastName"] == row["Nachname"] {
						eraseRecord(t, office, "clients", client["id"].(string), fullName(client))
					}
				}
			}
		})

		// Insurers the tenant does not know are refused with the row, never created.
		unknown := sampleImport(t, office, "clients", false, windows, sampleFile(t, windows),
			map[string]string{"payer": "Krankenkasse"}, "").expectStatus(t, http.StatusUnprocessableEntity).object(t)
		if unknown["errorRows"] != 19.0 {
			t.Fatalf("unknown insurers flag %v rows, want 19 (all but Privatversichert): %v", unknown["errorRows"], unknown["errors"])
		}
		if issue := issueAt(t, unknown, 1); issue["reason"] != "Kostenträger nicht gefunden" || issue["column"] != "Krankenkasse" {
			t.Fatalf("row 1 = %v", issue)
		}

		payerIDs := samplePayers(t, office)

		// Excel's two CSV flavours decode to the same rows.
		first := sampleImport(t, office, "clients", true, windows, sampleFile(t, windows), nil, "").expectStatus(t, http.StatusOK).object(t)
		bom := sampleImport(t, office, "clients", true, withBOM, sampleFile(t, withBOM), nil, "").expectStatus(t, http.StatusOK).object(t)
		if first["input"] != "windows-1252" || bom["input"] != "utf-8-bom" || first["delimiter"] != ";" || bom["delimiter"] != ";" {
			t.Fatalf("encodings = %v/%v, delimiters = %v/%v", first["input"], bom["input"], first["delimiter"], bom["delimiter"])
		}
		if fmt.Sprint(first["rows"]) != fmt.Sprint(bom["rows"]) || first["totalRows"] != 20.0 || first["errorCount"] != 0.0 {
			t.Fatalf("preview differs between encodings or has errors: %v | %v", first, bom)
		}

		// The wizard suggests the German headers by alias; the computed age
		// and the relative's address stays unmapped.
		suggested := first["mapping"].(map[string]any)
		want := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geburtsdatum",
			"careLevel": "Pflegegrad", "zip": "PLZ", "city": "Ort", "insuranceNumber": "Versichertennummer",
			"street": "Straße / Hausnummer", "phone": "Telefon Kunde", "payer": "Krankenkasse",
			"contactName": "Angehöriger", "contactRelation": "Beziehung",
			"contactPhone": "Telefon Angehöriger", "contactEmail": "E-Mail Angehöriger"}
		if len(suggested) != len(want) {
			t.Fatalf("suggested mapping = %v, want %v", suggested, want)
		}
		for field, column := range want {
			if suggested[field] != column {
				t.Fatalf("suggested mapping = %v, want %v", suggested, want)
			}
		}

		mapping := map[string]string{}
		for field, column := range want {
			mapping[field] = column
		}
		manual := sampleImport(t, office, "clients", true, windows, sampleFile(t, windows), mapping, "").expectStatus(t, http.StatusOK).object(t)
		if manual["errorCount"] != 0.0 {
			t.Fatalf("manual mapping has errors: %v", manual["errors"])
		}
		firstRow := manual["rows"].([]any)[0].(map[string]any)
		if firstRow["Straße"] != "Thomasstraße 18" || firstRow["Telefon"] != "02353-000101" || firstRow["Geburtsdatum"] != "1942-03-14" {
			t.Fatalf("preview row = %v", firstRow)
		}

		// Preset: save the mapping, then import with the preset alone.
		presetName := "Matthias Kunden " + run
		presetID := savePreset(t, office, "clients", presetName, mapping)
		if !presetNamed(t, office, "clients", presetName) {
			t.Fatalf("preset list does not name %q", presetName)
		}
		viaPreset := sampleImport(t, office, "clients", true, windows, sampleFile(t, windows), nil, presetID).expectStatus(t, http.StatusOK).object(t)
		if fmt.Sprint(viaPreset["mapping"]) != fmt.Sprint(manual["mapping"]) {
			t.Fatalf("preset mapping = %v, want %v", viaPreset["mapping"], manual["mapping"])
		}

		result := sampleImport(t, office, "clients", false, windows, sampleFile(t, windows), nil, presetID).expectStatus(t, http.StatusOK).object(t)
		if result["imported"] != 20.0 {
			t.Fatalf("imported = %v, want 20", result["imported"])
		}

		for _, row := range sample {
			var found map[string]any
			for _, client := range clientsNamed(t, office, row["Nachname"]) {
				if client["firstName"] == row["Vorname"] && client["lastName"] == row["Nachname"] {
					found = office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+client["id"].(string), nil).object(t)
				}
			}
			who := row["Vorname"] + " " + row["Nachname"]
			if found == nil {
				t.Fatalf("%s was not imported", who)
			}
			street, _ := found["street"].(string)
			checks := map[string][2]any{
				"birthDate":       {strings.TrimSuffix(fmt.Sprint(found["birthDate"]), "T00:00:00Z"), isoDay(row["Geburtsdatum"])},
				"careLevel":       {fmt.Sprint(found["careLevel"]), row["Pflegegrad"]},
				"street":          {street, row["Straße / Hausnummer"]},
				"zip":             {found["zip"], row["PLZ"]},
				"city":            {found["city"], row["Ort"]},
				"phone":           {found["phone"], row["Telefon Kunde"]},
				"insuranceNumber": {found["insuranceNumber"], row["Versichertennummer"]},
				"status":          {found["status"], "active"},
				"billingMode":     {found["billingMode"], "private"},
			}
			if row["Krankenkasse"] == "Privatversichert" {
				// Privatversichert has no insurance number; the client is created without one.
				checks["insuranceNumber"] = [2]any{found["insuranceNumber"], ""}
			}
			for field, pair := range checks {
				if pair[0] != pair[1] {
					t.Errorf("%s: %s = %q, want %q", who, field, pair[0], pair[1])
				}
			}

			// Krankenkasse -> payer; Privatversichert is a self-payer without payer.
			wantPayer := payerIDs[row["Krankenkasse"]]
			if gotPayer, _ := found["payerId"].(string); gotPayer != wantPayer {
				t.Errorf("%s: payerId = %q, want %q (%s)", who, gotPayer, wantPayer, row["Krankenkasse"])
			}

			// Angehöriger -> one contact. The relative's address has no contact field and stays unmapped.
			contacts, _ := found["contacts"].([]any)
			if len(contacts) != 1 {
				t.Fatalf("%s: contacts = %v, want the relative", who, contacts)
			}
			contact, _ := contacts[0].(map[string]any)
			wantContact := map[string]string{"name": row["Angehöriger"], "relation": row["Beziehung"],
				"phone": row["Telefon Angehöriger"], "email": row["E-Mail Angehöriger"]}
			for field, want := range wantContact {
				if contact[field] != want {
					t.Errorf("%s: contact %s = %v, want %q", who, field, contact[field], want)
				}
			}
		}
		for _, name := range []string{"Müller", "Krüger", "Köhler", "Schröder", "Braun"} {
			if len(clientsNamed(t, office, name)) == 0 {
				t.Errorf("no imported client named %s", name)
			}
		}
		if len(clientsNamed(t, office, "Karl-Heinz")) == 0 && len(clientsNamed(t, office, "Fischer")) == 0 {
			t.Error("Karl-Heinz Fischer is missing")
		}

		// A second import of the same file is refused as duplicates; nothing is added.
		before := len(clientsNamed(t, office, "Schmidt"))
		for _, file := range []string{windows, withBOM} {
			again := sampleImport(t, office, "clients", false, file, sampleFile(t, file), nil, presetID).expectStatus(t, http.StatusUnprocessableEntity).object(t)
			if again["errorRows"] != 20.0 {
				t.Fatalf("%s: second import flags %v rows, want 20: %v", file, again["errorRows"], again["errors"])
			}
			// Row 7 is Gerda Schmidt, Privatversichert without a number: found by name and birth date.
			if issue := issueAt(t, again, 7); issue["reason"] != "Kunde existiert bereits" {
				t.Fatalf("%s: row 7 = %v", file, issue)
			}
		}
		if after := len(clientsNamed(t, office, "Schmidt")); after != before {
			t.Fatalf("a refused import changed the client list (Schmidt: %d -> %d)", before, after)
		}
	})

	// The second workbook adds the visit rhythm and the duration per visit. Every
	// column but the computed age and the relative's address ends up in Nahbar.
	t.Run("Kunden mit Besuchsrhythmus", func(t *testing.T) {
		const windows, withBOM, book = "kunden-besuchsrhythmus-windows1252.csv", "kunden-besuchsrhythmus-utf8-bom.csv", "matthias-testdaten-besuchsrhythmus.xlsx"
		sample := sampleRows(t, windows)
		if len(sample) != 20 {
			t.Fatalf("fixture holds %d clients, want 20", len(sample))
		}
		t.Cleanup(func() { eraseSampleClients(t, office, windows) })
		samplePayers(t, office)

		csvPreview := sampleImport(t, office, "clients", true, windows, sampleFile(t, windows), nil, "").expectStatus(t, http.StatusOK).object(t)
		bomPreview := sampleImport(t, office, "clients", true, withBOM, sampleFile(t, withBOM), nil, "").expectStatus(t, http.StatusOK).object(t)
		sheet := office.send(t, "POST", "/api/v1/import/clients/preview", map[string]any{
			"fileName": book, "contentBase64": base64.StdEncoding.EncodeToString(sampleFile(t, book)), "sheet": "Kunden"}, nil).expectStatus(t, http.StatusOK).object(t)
		for _, other := range []map[string]any{bomPreview, sheet} {
			for _, key := range []string{"rows", "mapping", "columns"} {
				if fmt.Sprint(other[key]) != fmt.Sprint(csvPreview[key]) {
					t.Fatalf("preview %s = %v, want the CSV's %v", key, other[key], csvPreview[key])
				}
			}
		}
		mapping := csvPreview["mapping"].(map[string]any)
		if len(mapping) != 16 || mapping["careRhythm"] != "Besuchsrhythmus" || mapping["careMinutes"] != "Dauer je Besuch (Minuten)" {
			t.Fatalf("suggested mapping = %v, want the 14 known fields and both demand columns", mapping)
		}
		if csvPreview["totalRows"] != 20.0 || csvPreview["errorCount"] != 0.0 {
			t.Fatalf("preview of the second workbook: %v", csvPreview)
		}

		result := sampleImport(t, office, "clients", false, windows, sampleFile(t, windows), nil, "").expectStatus(t, http.StatusOK).object(t)
		if result["imported"] != 20.0 {
			t.Fatalf("imported = %v, want 20", result["imported"])
		}
		rhythms := map[string][2]float64{"wöchentlich 1x": {1, 1}, "wöchentlich 2x": {2, 1}, "14-tägig": {1, 2}}
		for _, row := range sample {
			who := row["Vorname"] + " " + row["Nachname"]
			client := sampleClient(t, office, row["Vorname"], row["Nachname"])
			if client == nil {
				t.Fatalf("%s was not imported", who)
			}
			rhythm, ok := rhythms[row["Besuchsrhythmus"]]
			var minutes float64
			if _, err := fmt.Sscan(row["Dauer je Besuch (Minuten)"], &minutes); err != nil || !ok {
				t.Fatalf("%s: rhythm %q and duration %q in the fixture", who, row["Besuchsrhythmus"], row["Dauer je Besuch (Minuten)"])
			}
			want := wantDemand(rhythm[0], rhythm[1], minutes)
			if !reflect.DeepEqual(client["careDemand"], want) {
				t.Errorf("%s: care demand %v, want %v", who, client["careDemand"], want)
			}
		}
	})

	t.Run("Mitarbeiterinnen", func(t *testing.T) {
		const windows, withBOM = "mitarbeiterinnen-windows1252.csv", "mitarbeiterinnen-utf8-bom.csv"
		sample := sampleRows(t, windows)
		if len(sample) != 10 {
			t.Fatalf("fixture holds %d employees, want 10", len(sample))
		}
		// example.com addresses belong to the sample; a per-run domain keeps reruns from colliding.
		unique := func(data []byte) []byte {
			return bytes.ReplaceAll(data, []byte("@example.com"), []byte("@"+run+".example.com"))
		}
		emailOf := func(row map[string]string) string {
			return strings.Replace(row["E-Mail"], "@example.com", "@"+run+".example.com", 1)
		}
		var emails []string
		for _, row := range sample {
			emails = append(emails, emailOf(row))
		}
		t.Cleanup(func() {
			blockLogins(t, office, emails)
			for _, row := range sample {
				for _, employee := range employeesNamed(t, office, row["Nachname"]) {
					if employee["firstName"] == row["Vorname"] && employee["lastName"] == row["Nachname"] {
						eraseRecord(t, office, "employees", employee["id"].(string), fullName(employee))
						office.send(t, "PUT", "/api/v1/employees/"+employee["id"].(string), map[string]any{"active": false}, nil)
					}
				}
			}
		})

		first := sampleImport(t, office, "employees", true, windows, unique(sampleFile(t, windows)), nil, "").expectStatus(t, http.StatusOK).object(t)
		bom := sampleImport(t, office, "employees", true, withBOM, unique(sampleFile(t, withBOM)), nil, "").expectStatus(t, http.StatusOK).object(t)
		if first["input"] != "windows-1252" || bom["input"] != "utf-8-bom" {
			t.Fatalf("encodings = %v/%v", first["input"], bom["input"])
		}
		if fmt.Sprint(first["rows"]) != fmt.Sprint(bom["rows"]) || first["totalRows"] != 10.0 || first["errorCount"] != 0.0 {
			t.Fatalf("preview differs between encodings or has errors: %v | %v", first, bom)
		}

		// Suggested from the headers, including "Urlaubstage (5-Tage-Woche)"; the home city
		// "Ort" lands in Standort, the only field that carries an "Ort" alias. Computed
		// columns such as the monthly hours, the total wage and gross pay stay unmapped;
		// Befristet bis, Grundlohn €/Std. and Zulage §45b €/Std. are suggested.
		suggested := first["mapping"].(map[string]any)
		for field, column := range map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail",
			"employmentType": "Beschäftigungsart", "weeklyHours": "Wochenstunden", "startDate": "Eintrittsdatum", "location": "Ort",
			"vacationDays": "Urlaubstage (5-Tage-Woche)"} {
			if suggested[field] != column {
				t.Fatalf("suggested %s = %v, want %s (all: %v)", field, suggested[field], column, suggested)
			}
		}
		for _, column := range suggested {
			if strings.Contains(column.(string), "Rechnerisch") || strings.Contains(column.(string), "Gesamtlohn") {
				t.Fatalf("computed column %v is suggested: %v", column, suggested)
			}
		}
		if suggested["contractEnd"] != "Befristet bis" || suggested["hourlyWage"] != "Grundlohn €/Std." || suggested["allowance45b"] != "Zulage §45b €/Std." {
			t.Fatalf("suggested = %v, want Befristet bis, Grundlohn €/Std. and Zulage §45b €/Std.", suggested)
		}

		mapping := map[string]string{}
		for field, column := range suggested {
			mapping[field] = column.(string)
		}
		presetName := "Matthias Mitarbeiterinnen " + run
		presetID := savePreset(t, office, "employees", presetName, mapping)
		if !presetNamed(t, office, "employees", presetName) {
			t.Fatalf("preset list does not name %q", presetName)
		}
		viaPreset := sampleImport(t, office, "employees", true, windows, unique(sampleFile(t, windows)), nil, presetID).expectStatus(t, http.StatusOK).object(t)
		if viaPreset["mapping"].(map[string]any)["vacationDays"] != "Urlaubstage (5-Tage-Woche)" {
			t.Fatalf("preset mapping = %v", viaPreset["mapping"])
		}

		result := sampleImport(t, office, "employees", false, windows, unique(sampleFile(t, windows)), nil, presetID).expectStatus(t, http.StatusOK).object(t)
		if result["imported"] != 10.0 || result["accounts"] != 10.0 {
			t.Fatalf("result = %v, want 10 employees and 10 accounts", result)
		}
		links, _ := result["invitationLinks"].([]any)
		if len(links) != 10 {
			t.Fatalf("the answer holds %d invitation links, want 10", len(links))
		}
		linked := map[string]map[string]any{}
		for _, entry := range links {
			link := entry.(map[string]any)
			linked[fmt.Sprint(link["email"])] = link
		}

		users := map[string]map[string]any{}
		for _, user := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			users[fmt.Sprint(user["email"])] = user
		}
		types := map[string]string{"Teilzeit": "part_time", "Geringfügig": "minijob"}
		for _, row := range sample {
			who := row["Vorname"] + " " + row["Nachname"]
			email := emailOf(row)
			link := linked[email]
			if link == nil || link["name"] != who || link["expiresAt"] == "" {
				t.Errorf("%s: invitation link = %v", who, link)
			} else if delivery := fmt.Sprint(link["delivery"]); link["token"] == nil && !strings.Contains(delivery, "sent") {
				t.Errorf("%s: link was neither returned nor delivered: %v", who, link)
			}
			if user := users[email]; user == nil || user["hasPassword"] != false || !strings.Contains(fmt.Sprint(user["roles"]), "betreuungskraft") {
				t.Errorf("%s: login = %v", who, user)
			}

			var found map[string]any
			for _, employee := range employeesNamed(t, office, row["Nachname"]) {
				if employee["firstName"] == row["Vorname"] && employee["lastName"] == row["Nachname"] {
					found = office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employee["id"].(string), nil).object(t)
				}
			}
			if found == nil {
				t.Errorf("%s was not imported", who)
				continue
			}
			hours, days := fmt.Sprint(found["weeklyHours"]), fmt.Sprint(found["vacationDays"])
			checks := map[string][2]any{
				"email":          {found["email"], email},
				"employmentType": {found["employmentType"], types[row["Beschäftigungsart"]]},
				"weeklyHours":    {hours, row["Wochenstunden"]},
				"vacationDays":   {days, row["Urlaubstage (5-Tage-Woche)"]},
				"startDate":      {strings.TrimSuffix(fmt.Sprint(found["startDate"]), "T00:00:00Z"), isoDay(row["Eintrittsdatum"])},
				"location":       {found["location"], row["Ort"]},
				"active":         {found["active"], true},
			}
			for field, pair := range checks {
				if pair[0] != pair[1] {
					t.Errorf("%s: %s = %v, want %v", who, field, pair[0], pair[1])
				}
			}

			// Befristet bis, Grundlohn €/Std. and Zulage §45b €/Std. are imported as the contract end and the wage from the start.
			if end, _ := found["contractEnd"].(string); !strings.HasPrefix(end, isoDay(row["Befristet bis"])) {
				t.Errorf("%s: contractEnd = %v, want %s", who, found["contractEnd"], isoDay(row["Befristet bis"]))
			}
			euros := func(amount string) string {
				n, _ := strconv.Atoi(strings.NewReplacer(",", "", ".", "").Replace(amount))
				return strconv.Itoa(n)
			}
			if wage, _ := found["currentWage"].(map[string]any); wage == nil ||
				fmt.Sprint(wage["hourlyCents"]) != euros(row["Grundlohn €/Std."]) ||
				fmt.Sprint(wage["allowance45bCents"]) != euros(row["Zulage §45b €/Std."]) ||
				fmt.Sprint(wage["totalHourlyCents"]) != euros(row["Gesamtlohn €/Std."]) ||
				wage["validFrom"] != isoDay(row["Eintrittsdatum"]) {
				t.Errorf("%s: currentWage = %v, want %s + %s = %s €/Std. since %s", who, found["currentWage"],
					row["Grundlohn €/Std."], row["Zulage §45b €/Std."], row["Gesamtlohn €/Std."], row["Eintrittsdatum"])
			}

			// Gaps: no field in the employee import or model for these columns.
			// Beschäftigtennummer, Geburtsdatum, Straße/PLZ (home address),
			// Monatsstunden, Monatsbrutto. Befristet bis is no exit date.
			if found["exitDate"] != nil {
				t.Errorf("%s: exitDate = %v; Befristet bis must not set the exit date", who, found["exitDate"])
			}
			if found["homeAddress"] != "" {
				t.Errorf("%s: homeAddress = %v; the home address is now imported, update the gap list", who, found["homeAddress"])
			}
		}
		for _, name := range []string{"Krüger", "Schulte", "Hoffmeister"} {
			if len(employeesNamed(t, office, name)) == 0 {
				t.Errorf("no imported employee named %s", name)
			}
		}

		// A second import of the same file is refused: the e-mail addresses are taken.
		for _, file := range []string{windows, withBOM} {
			again := sampleImport(t, office, "employees", false, file, unique(sampleFile(t, file)), nil, presetID).expectStatus(t, http.StatusUnprocessableEntity).object(t)
			if again["errorRows"] != 10.0 {
				t.Fatalf("%s: second import flags %v rows, want 10: %v", file, again["errorRows"], again["errors"])
			}
			if issue := issueAt(t, again, 1); issue["reason"] != "E-Mail-Adresse schon vergeben" {
				t.Fatalf("%s: row 1 = %v", file, issue)
			}
		}
	})

	t.Run("Excel-Datei", func(t *testing.T) {
		// The customer's original workbook has the same rows as the CSVs, split
		// over the sheets Kunden, Mitarbeiterinnen and Hinweise.
		const book = "matthias-testdaten.xlsx"
		samplePayers(t, office)
		data := sampleFile(t, book)
		sheetImport := func(kind string, preview bool, sheet string, mapping map[string]string) response {
			body := map[string]any{"fileName": book, "contentBase64": base64.StdEncoding.EncodeToString(data),
				"sheet": sheet, "mapping": mapping}
			path := "/api/v1/import/" + kind
			if preview {
				path += "/preview"
			}
			return office.send(t, "POST", path, body, nil)
		}

		// Story: csv-import: Excel-Datei hochladen
		t.Run("Excel-Datei hochladen", func(t *testing.T) {
			// Clients: the first sheet is read by default and equals the CSV preview.
			csvClients := sampleImport(t, office, "clients", true, "kunden-windows1252.csv", sampleFile(t, "kunden-windows1252.csv"), nil, "").expectStatus(t, http.StatusOK).object(t)
			clients := sheetImport("clients", true, "", nil).expectStatus(t, http.StatusOK).object(t)
			if clients["input"] != "xlsx" || clients["sheet"] != "Kunden" || fmt.Sprint(clients["sheets"]) != "[Kunden Mitarbeiterinnen Hinweise]" {
				t.Fatalf("input %v, sheet %v, sheets %v", clients["input"], clients["sheet"], clients["sheets"])
			}
			if clients["totalRows"] != 20.0 || clients["errorCount"] != 0.0 {
				t.Fatalf("xlsx clients: %v", clients)
			}
			for _, key := range []string{"rows", "mapping", "columns"} {
				if fmt.Sprint(clients[key]) != fmt.Sprint(csvClients[key]) {
					t.Fatalf("xlsx %s = %v, CSV %s = %v", key, clients[key], key, csvClients[key])
				}
			}

			// Importing the clients sheet creates the same clients the CSV does.
			t.Cleanup(func() {
				for _, row := range sampleRows(t, "kunden-windows1252.csv") {
					for _, client := range clientsNamed(t, office, row["Nachname"]) {
						if client["firstName"] == row["Vorname"] && client["lastName"] == row["Nachname"] {
							eraseRecord(t, office, "clients", client["id"].(string), fullName(client))
						}
					}
				}
			})
			mapping := map[string]string{"street": "Straße / Hausnummer", "phone": "Telefon Kunde"}
			for field, column := range clients["mapping"].(map[string]any) {
				mapping[field] = column.(string)
			}
			result := sheetImport("clients", false, "Kunden", mapping).expectStatus(t, http.StatusOK).object(t)
			if result["imported"] != 20.0 {
				t.Fatalf("imported = %v, want 20", result["imported"])
			}
			var helga map[string]any
			for _, client := range clientsNamed(t, office, "Schneider") {
				if client["firstName"] == "Helga" {
					helga = client
				}
			}
			if helga == nil {
				t.Fatal("Helga Schneider was not imported from the workbook")
			}
			found := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+helga["id"].(string), nil).object(t)
			if got := strings.TrimSuffix(fmt.Sprint(found["birthDate"]), "T00:00:00Z"); got != "1942-03-14" ||
				fmt.Sprint(found["careLevel"]) != "3" || found["phone"] != "02353-000101" || found["zip"] != "58553" {
				t.Fatalf("client from the workbook = %v", found)
			}
		})

		// Story: csv-import: Blatt der Arbeitsmappe wählen
		t.Run("Blatt der Arbeitsmappe wählen", func(t *testing.T) {
			// Employees: the person picks the second sheet. Dates, 26 hours and 30 days
			// arrive as in the CSV preview.
			csvEmployees := sampleImport(t, office, "employees", true, "mitarbeiterinnen-windows1252.csv", sampleFile(t, "mitarbeiterinnen-windows1252.csv"), nil, "").expectStatus(t, http.StatusOK).object(t)
			employees := sheetImport("employees", true, "Mitarbeiterinnen", nil).expectStatus(t, http.StatusOK).object(t)
			if employees["sheet"] != "Mitarbeiterinnen" || employees["totalRows"] != 10.0 || employees["errorCount"] != 0.0 {
				t.Fatalf("xlsx employees: %v", employees)
			}
			for _, key := range []string{"rows", "mapping", "columns"} {
				if fmt.Sprint(employees[key]) != fmt.Sprint(csvEmployees[key]) {
					t.Fatalf("xlsx %s = %v, CSV %s = %v", key, employees[key], key, csvEmployees[key])
				}
			}

			// The notes sheet is no client list, and a sheet that does not exist is refused.
			notes := sheetImport("clients", true, "Hinweise", nil).expectStatus(t, http.StatusOK).object(t)
			if missing, _ := notes["missingFields"].([]any); len(missing) == 0 {
				t.Fatalf("the notes sheet maps to clients: %v", notes)
			}
			sheetImport("clients", true, "Gibt es nicht", nil).expectStatus(t, http.StatusUnprocessableEntity)
		})
	})
}
