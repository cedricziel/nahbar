package api

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"matthias/api/internal/csvimport"
)

func importPayload(fileName, content string, mapping map[string]string, presetID string) map[string]any {
	body := map[string]any{"fileName": fileName, "content": content, "mapping": mapping}
	if presetID != "" {
		body["presetId"] = presetID
	}
	return body
}

func importErrors(t *testing.T, out map[string]any) []map[string]any {
	t.Helper()
	raw, _ := out["errors"].([]any)
	items := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		if item, ok := entry.(map[string]any); ok {
			items = append(items, item)
		}
	}
	return items
}

func findImportIssue(items []map[string]any, row float64) map[string]any {
	for _, item := range items {
		if item["row"] == row {
			return item
		}
	}
	return nil
}

func nextMonday() time.Time {
	today := time.Now().In(time.Local)
	d := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, 1)
	for d.Weekday() != time.Monday {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func TestCsvImportPreviewWritesNothingAndNamesBadRows(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	header := "Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Versichertennummer"
	var file strings.Builder
	file.WriteString(header + "\n")
	for i := 1; i <= 25; i++ {
		file.WriteString(fmt.Sprintf("Import%d;Kunde;01.02.1940;Teststraße 1;40217;Düsseldorf;A%09d\n", i, i))
	}
	mapping := map[string]string{
		"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
		"street": "Straße", "zip": "PLZ", "city": "Ort", "insuranceNumber": "Versichertennummer",
	}
	before := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1`, fx.ID)
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("kunden-altsystem.csv", file.String(), mapping, ""))
	rows, _ := preview["rows"].([]any)
	if len(rows) != 20 {
		t.Fatalf("preview holds %d rows, want the first 20", len(rows))
	}
	first := rows[0].(map[string]any)
	if first["Geburtsdatum"] != "1940-02-01" {
		t.Fatalf("preview row = %v, want the German date converted to 1940-02-01", first)
	}
	if preview["totalRows"] != float64(25) || preview["errorRows"] != float64(0) {
		t.Fatalf("preview counts = %v/%v", preview["totalRows"], preview["errorRows"])
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("clients changed by the preview: %s -> %s", before, after)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='import'`, fx.ID); got != "0" {
		t.Fatalf("preview wrote %s import events", got)
	}
}

func TestCsvImportUsesMappingAndMissingRequiredColumn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	file := "Vorname;Geb.-Datum;PLZ\nKunde;01.02.1940;40217\n"
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("kunden.csv", file, map[string]string{"firstName": "Vorname", "birthDate": "Geb.-Datum"}, ""))
	if preview["message"] != "Nachname ist keiner Spalte zugeordnet" {
		t.Fatalf("preview message = %v", preview["message"])
	}
	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office,
		importPayload("kunden.csv", file, map[string]string{"firstName": "Vorname", "birthDate": "Geb.-Datum"}, ""))
	if !strings.Contains(fmt.Sprint(out["message"]), "Nachname ist keiner Spalte zugeordnet") {
		t.Fatalf("import answer = %v", out)
	}
}

func TestCsvImportIsAllOrNothingAndReportsRowAndColumn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	header := "Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Versichertennummer"
	var file strings.Builder
	file.WriteString(header + "\n")
	for i := 1; i <= 40; i++ {
		insurance := fmt.Sprintf("A%09d", i)
		if i == 17 {
			insurance = "12345"
		}
		file.WriteString(fmt.Sprintf("Import%d;Kunde;01.02.1940;Teststraße 1;40217;Düsseldorf;%s\n", i, insurance))
	}
	mapping := map[string]string{
		"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
		"street": "Straße", "zip": "PLZ", "city": "Ort", "insuranceNumber": "Versichertennummer",
	}
	before := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1`, fx.ID)
	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office,
		importPayload("kunden-altsystem.csv", file.String(), mapping, ""))
	issue := findImportIssue(importErrors(t, out), 17)
	if issue == nil || issue["column"] != "Versichertennummer" || issue["reason"] == "" {
		t.Fatalf("row 17 issue = %v, want column Versichertennummer and a reason: %v", issue, out)
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("failed import left clients behind: %s -> %s", before, after)
	}
}

func TestCsvImportRefusesAnExistingClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	var file strings.Builder
	file.WriteString("Nachname;Vorname;Geb.-Datum;Versichertennummer\n")
	for i := 1; i <= 6; i++ {
		insurance := fmt.Sprintf("A%09d", i)
		if i == 5 {
			insurance = "A123456780"
		}
		file.WriteString(fmt.Sprintf("Import%d;Kunde;01.02.1940;%s\n", i, insurance))
	}
	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office,
		importPayload("kunden.csv", file.String(), map[string]string{
			"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum", "insuranceNumber": "Versichertennummer",
		}, ""))
	issue := findImportIssue(importErrors(t, out), 5)
	if issue == nil || issue["reason"] != "Kunde existiert bereits" {
		t.Fatalf("row 5 issue = %v, want Kunde existiert bereits: %v", issue, out)
	}
}

func TestCsvImportClientsCreatesThem(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	var file strings.Builder
	file.WriteString("Nachname;Vorname;Geb.-Datum;Versichertennummer\n")
	for i := 1; i <= 3; i++ {
		file.WriteString(fmt.Sprintf("Import%d;Kunde;01.02.1940;a%09d\n", i, i))
	}
	out := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients", office,
		importPayload("kunden.csv", file.String(), map[string]string{
			"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum", "insuranceNumber": "Versichertennummer",
		}, ""))
	if out["imported"] != float64(3) {
		t.Fatalf("imported = %v, want 3", out["imported"])
	}
	if got := e.scalar(t, `SELECT insurance_number FROM clients WHERE tenant_id=$1 AND last_name='Import1'`, fx.ID); got != "A000000001" {
		t.Fatalf("insurance number = %q, want normalized A000000001", got)
	}
	if got := e.scalar(t, `SELECT after->>'fileName' FROM audit_log WHERE tenant_id=$1 AND action='import' AND entity='client'`, fx.ID); got != "kunden.csv" {
		t.Fatalf("change log file name = %q", got)
	}
	after := e.scalar(t, `SELECT after::text FROM audit_log WHERE tenant_id=$1 AND action='import' AND entity='client'`, fx.ID)
	if strings.Contains(after, "Kunde") || strings.Contains(after, "A000000001") {
		t.Fatalf("the import event carries contents: %s", after)
	}
}

func TestCsvImportEmployeesCreatesLoginsAndLinks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	var file strings.Builder
	file.WriteString("Nachname;Vorname;E-Mail;Team;Wochenstunden;Beschäftigungsart\n")
	for i := 1; i <= 12; i++ {
		file.WriteString(fmt.Sprintf("Import%d;Kraft;import%d@example.test;E2E;20,5;Teilzeit\n", i, i))
	}
	out := e.expect(t, http.StatusOK, "POST", "/api/v1/import/employees", office,
		importPayload("mitarbeitende.csv", file.String(), map[string]string{
			"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "team": "Team",
			"weeklyHours": "Wochenstunden", "employmentType": "Beschäftigungsart",
		}, ""))
	if out["imported"] != float64(12) || out["accounts"] != float64(12) {
		t.Fatalf("result = %v, want 12 employees and 12 accounts", out)
	}
	links, _ := out["invitationLinks"].([]any)
	if len(links) != 12 || links[0].(map[string]any)["token"] == "" {
		t.Fatalf("invitation links = %v, want one per employee", links)
	}
	users := e.expect(t, http.StatusOK, "GET", "/api/v1/users", office, nil)
	created := 0
	for _, item := range users["items"].([]any) {
		user := item.(map[string]any)
		if !strings.HasPrefix(fmt.Sprint(user["email"]), "import") {
			continue
		}
		created++
		if user["hasPassword"] != false {
			t.Errorf("%v has a password", user["email"])
		}
		roles := fmt.Sprint(user["roles"])
		if !strings.Contains(roles, "betreuungskraft") {
			t.Errorf("%v has roles %v, want betreuungskraft", user["email"], user["roles"])
		}
	}
	if created != 12 {
		t.Fatalf("created %d logins, want 12", created)
	}

	duplicate := "Nachname;Vorname;E-Mail\nImport99;Kraft;import1@example.test\n"
	before := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID)
	refused := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/employees", office,
		importPayload("doppelt.csv", duplicate, map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail"}, ""))
	issue := findImportIssue(importErrors(t, refused), 1)
	if issue == nil || issue["reason"] != "E-Mail-Adresse schon vergeben" {
		t.Fatalf("duplicate email issue = %v", issue)
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("refused import created an employee: %s -> %s", before, after)
	}
}

func TestCsvImportSeriesReferencesAndConflicts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday := nextMonday()
	weekday := int(monday.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	header := "Kunde;Mitarbeiter;Wochentag;Beginn;Ende;Gültig ab\n"
	mapping := map[string]string{
		"client": "Kunde", "employee": "Mitarbeiter", "weekday": "Wochentag",
		"startTime": "Beginn", "endTime": "Ende", "validFrom": "Gültig ab",
	}
	row := fmt.Sprintf("Karl Kunde;Erika Muster;%d;04:00;04:30;%s\n", weekday, monday.Format(dayLayout))

	out := e.expect(t, http.StatusOK, "POST", "/api/v1/import/assignments", office,
		importPayload("serien.csv", header+row, mapping, ""))
	if out["imported"] != float64(1) {
		t.Fatalf("imported = %v, want 1", out["imported"])
	}
	visits := e.expect(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+fx.ClientID, office, nil)
	items, _ := visits["items"].([]any)
	if len(items) == 0 {
		t.Fatalf("series expanded to no visits: %v", visits)
	}

	unknown := header + fmt.Sprintf("Niemand Bekannt;Erika Muster;%d;05:00;05:30;%s\n", weekday, monday.Format(dayLayout))
	before := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, fx.ID)
	refused := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/assignments", office,
		importPayload("serien.csv", unknown, mapping, ""))
	issue := findImportIssue(importErrors(t, refused), 1)
	if issue == nil || issue["reason"] != "Kunde nicht gefunden" {
		t.Fatalf("unknown client issue = %v", issue)
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("refused series import created a series: %s -> %s", before, after)
	}

	overlap := header +
		fmt.Sprintf("Karl Kunde;Erika Muster;%d;06:00;07:00;%s\n", weekday, monday.Format(dayLayout)) +
		fmt.Sprintf("Karl Kunde;Erika Muster;%d;06:30;07:30;%s\n", weekday, monday.Format(dayLayout))
	refused = e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/assignments", office,
		importPayload("serien.csv", overlap, mapping, ""))
	if issue := findImportIssue(importErrors(t, refused), 2); issue == nil || !strings.Contains(fmt.Sprint(issue["reason"]), "überschneidenden") {
		t.Fatalf("overlap issue = %v", issue)
	}

	exit := monday.AddDate(0, 0, -1)
	e.exec(t, `UPDATE employees SET exit_date=$2 WHERE tenant_id=$1 AND id=$3`, fx.ID, exit.Format(dayLayout), fx.EmployeeID)
	refused = e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/assignments", office,
		importPayload("serien.csv", header+fmt.Sprintf("Karl Kunde;Erika Muster;%d;08:00;08:30;%s\n", weekday, monday.Format(dayLayout)), mapping, ""))
	if issue := findImportIssue(importErrors(t, refused), 1); issue == nil || !strings.Contains(fmt.Sprint(issue["reason"]), "Austritt") {
		t.Fatalf("exit issue = %v", issue)
	}
}

// Story: csv-import: Preset eines anderen Mandanten
func TestCsvImportPresetsAndTenantIsolation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "zip": "PLZ"}
	created := e.expect(t, http.StatusCreated, "POST", "/api/v1/import/presets", office, map[string]any{
		"kind": "clients", "name": "Altsystem Kunden", "mapping": mapping,
	})
	presetID := created["id"].(string)
	listed := e.expect(t, http.StatusOK, "GET", "/api/v1/import/presets?kind=clients", office, nil)
	if len(listed["items"].([]any)) != 1 || listed["items"].([]any)[0].(map[string]any)["name"] != "Altsystem Kunden" {
		t.Fatalf("preset list = %v", listed)
	}
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("zweite.csv", "Nachname;Vorname\nMuster;Erika\n", nil, presetID))
	if preview["mapping"].(map[string]any)["lastName"] != "Nachname" {
		t.Fatalf("preset mapping not applied: %v", preview["mapping"])
	}
	missing := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("ohne-plz.csv", "Nachname;Vorname\nMuster;Erika\n", nil, presetID))
	missingColumns, _ := missing["missingColumns"].([]any)
	if len(missingColumns) != 1 || missingColumns[0] != "PLZ" {
		t.Fatalf("missing columns = %v, want [PLZ]", missingColumns)
	}
	if missing["mapping"].(map[string]any)["lastName"] != "Nachname" {
		t.Fatalf("other mappings were lost: %v", missing["mapping"])
	}
	e.expect(t, http.StatusConflict, "POST", "/api/v1/import/presets", office, map[string]any{
		"kind": "clients", "name": "Altsystem Kunden", "mapping": mapping,
	})
	updated := e.expect(t, http.StatusOK, "POST", "/api/v1/import/presets", office, map[string]any{
		"kind": "clients", "name": "Altsystem Kunden", "overwrite": true,
		"mapping": map[string]string{"lastName": "Nachname", "firstName": "Vorname", "city": "Ort"},
	})
	if updated["mapping"].(map[string]any)["city"] != "Ort" {
		t.Fatalf("overwritten mapping = %v", updated["mapping"])
	}

	// Row-level security: the other tenant sees the preset neither in its list
	// nor by ID, and the app role cannot read it under the other tenant context.
	other := e.newTenant(t)
	otherList := e.expect(t, http.StatusOK, "GET", "/api/v1/import/presets?kind=clients", other.Tokens["office"], nil)
	if len(otherList["items"].([]any)) != 0 {
		t.Fatalf("another tenant sees presets: %v", otherList)
	}
	e.expect(t, http.StatusNotFound, "DELETE", "/api/v1/import/presets/"+presetID, other.Tokens["office"], nil)
	e.expect(t, http.StatusNotFound, "POST", "/api/v1/import/clients/preview", other.Tokens["office"],
		importPayload("fremd.csv", "Nachname\nMuster\n", nil, presetID))
	visible := ""
	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		if err := tx.QueryRow(t.Context(), `SELECT count(*)::text FROM import_presets`).Scan(&visible); err != nil {
			t.Fatal(err)
		}
	})
	if visible != "1" {
		t.Fatalf("tenant A sees %s presets, want 1", visible)
	}
	e.inTenant(t, other.ID, func(tx pgx.Tx) {
		if err := tx.QueryRow(t.Context(), `SELECT count(*)::text FROM import_presets`).Scan(&visible); err != nil {
			t.Fatal(err)
		}
	})
	if visible != "0" {
		t.Fatalf("tenant B sees %s presets, want 0", visible)
	}
}

func TestCsvImportNeedsTheImportPermission(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, http.StatusForbidden, "POST", "/api/v1/import/clients", fx.Tokens["field"],
		importPayload("kunden.csv", "Nachname\nMuster\n", map[string]string{"lastName": "Nachname"}, ""))
}

func TestCsvImportTeamScopeCannotCreateLoginsOutsideTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	// A custom role that may import staff but holds login management only for
	// its own team, and covers what a field login gets.
	permissions := []string{
		"uebersicht.lesen:team", "mitarbeitende.lesen:alle", "mitarbeitende.bearbeiten",
		"feiertage.lesen", "einsaetze.lesen:team", "einsaetze.durchfuehren:team",
		"anhaenge.lesen:team", "anhaenge.hochladen:team",
		"abwesenheiten.lesen:team", "abwesenheiten.beantragen:team",
		"fahrten.lesen:team", "fahrtkostenabrechnungen.lesen:team",
		"fahrtkostenabrechnungen.einreichen:team", "zugaenge.verwalten:team",
	}
	e.expect(t, http.StatusCreated, "POST", "/api/v1/roles", office, map[string]any{
		"key": "importteam", "name": "Import Team", "kind": "personal", "permissions": permissions,
	})
	email := "import-team@" + fx.Slug + ".test"
	userID := e.scalar(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id)
		VALUES ($1,$2,$3,'Import Team','field','Team A',$4) RETURNING id::text`,
		fx.ID, email, e.hash, fx.EmployeeID)
	e.exec(t, `INSERT INTO user_roles (tenant_id, user_id, role_key) VALUES ($1,$2,'importteam')`, fx.ID, userID)
	token := e.expect(t, http.StatusOK, "POST", "/api/v1/auth/login", "",
		map[string]string{"email": email, "password": testPassword})["token"].(string)

	mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail", "team": "Team"}
	otherTeam := "Nachname;Vorname;E-Mail;Team\nFremd;Kraft;fremd@example.test;Team B\n"
	before := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID)
	e.expect(t, http.StatusForbidden, "POST", "/api/v1/import/employees", token,
		importPayload("team-b.csv", otherTeam, mapping, ""))
	if after := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("refused import created an employee: %s -> %s", before, after)
	}
	if users := e.scalar(t, `SELECT count(*)::text FROM users WHERE tenant_id=$1 AND email='fremd@example.test'`, fx.ID); users != "0" {
		t.Fatalf("refused import created %s logins", users)
	}

	sameTeam := "Nachname;Vorname;E-Mail;Team\nEigen;Kraft;eigen@example.test;Team A\n"
	out := e.expect(t, http.StatusOK, "POST", "/api/v1/import/employees", token,
		importPayload("team-a.csv", sameTeam, mapping, ""))
	if out["accounts"] != float64(1) {
		t.Fatalf("same-team import = %v, want one account", out)
	}
}

// "Nicht zuordnen" on a column the wizard suggested must stick: an empty
// column in the mapping means the person left the field out, so the header
// match must not map it again.
func TestCsvImportKeepsAnExplicitlyUnmappedFieldUnmapped(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	file := "Nachname;Vorname;Geb.-Datum;Ort\nMuster;Erika;01.02.1940;Hagen\n"
	suggested := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("kunden.csv", file, nil, ""))
	if suggested["mapping"].(map[string]any)["city"] != "Ort" {
		t.Fatalf("the header Ort is no longer suggested for the city: %v", suggested["mapping"])
	}

	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office,
		importPayload("kunden.csv", file, map[string]string{"city": ""}, ""))
	mapping := preview["mapping"].(map[string]any)
	if _, mapped := mapping["city"]; mapped {
		t.Fatalf("city is mapped again after the person left it out: %v", mapping)
	}
	if mapping["lastName"] != "Nachname" {
		t.Fatalf("the other suggestions were lost: %v", mapping)
	}
	if row := preview["rows"].([]any)[0].(map[string]any); row["Ort"] != "" {
		t.Fatalf("preview row = %v, want an empty city", row)
	}
}

// Story: csv-import: Kostenträger wird zugeordnet
// Story: csv-import: Privatversichert ist Selbstzahler
// Story: csv-import: Unbekannter Kostenträger
func TestCsvImportMapsTheInsurerToAPayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	tkID := e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Techniker Krankenkasse','pflegekasse') RETURNING id::text`, fx.ID)
	e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'DAK-Gesundheit','pflegekasse') RETURNING id::text`, fx.ID)
	mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum", "payer": "Krankenkasse"}
	payersBefore := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID)

	good := "Nachname;Vorname;Geb.-Datum;Krankenkasse\n" +
		"Eins;Kunde;01.02.1940;techniker krankenkasse\n" +
		"Zwei;Kunde;01.02.1940;DAK Gesundheit\n" +
		"Drei;Kunde;01.02.1940;Privatversichert\n" +
		"Vier;Kunde;01.02.1940;\n"
	e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients", office, importPayload("kunden.csv", good, mapping, ""))
	if got := e.scalar(t, `SELECT payer_id::text FROM clients WHERE tenant_id=$1 AND last_name='Eins'`, fx.ID); got != tkID {
		t.Fatalf("payer of Eins = %q, want %q", got, tkID)
	}
	if got := e.scalar(t, `SELECT p.name FROM clients c JOIN payers p ON p.id=c.payer_id WHERE c.tenant_id=$1 AND c.last_name='Zwei'`, fx.ID); got != "DAK-Gesundheit" {
		t.Fatalf("payer of Zwei = %q", got)
	}
	for _, name := range []string{"Drei", "Vier"} {
		if got := e.scalar(t, `SELECT coalesce(payer_id::text,'') || '/' || billing_mode FROM clients WHERE tenant_id=$1 AND last_name=$2`, fx.ID, name); got != "/private" {
			t.Fatalf("%s: payer/billing = %q, want a self-payer", name, got)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID); n != payersBefore {
		t.Fatalf("import created a payer: %s payers, was %s", n, payersBefore)
	}

	bad := "Nachname;Vorname;Geb.-Datum;Krankenkasse\n" +
		"Fuenf;Kunde;01.02.1940;Techniker Krankenkasse\n" +
		"Sechs;Kunde;01.02.1940;TK\n"
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients/preview", office, importPayload("bad.csv", bad, mapping, ""))
	issue := findImportIssue(importErrors(t, preview), 2)
	if issue == nil || issue["column"] != "Krankenkasse" || issue["reason"] != "Kostenträger nicht gefunden" {
		t.Fatalf("issue for the unknown insurer = %v", issue)
	}
	if preview["rows"].([]any)[0].(map[string]any)["Kostenträger"] != "Techniker Krankenkasse" {
		t.Fatalf("preview row = %v", preview["rows"])
	}
	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office, importPayload("bad.csv", bad, mapping, ""))
	if findImportIssue(importErrors(t, out), 2) == nil {
		t.Fatalf("import did not refuse the unknown insurer: %v", out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name IN ('Fuenf','Sechs')`, fx.ID); n != "0" {
		t.Fatalf("a refused file left %s clients", n)
	}
}

// Story: csv-import: Angehöriger wird Kontakt des Kunden
// Story: csv-import: Kontakt ohne Namen
func TestCsvImportMapsTheRelativeToAContact(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum",
		"contactName": "Angehöriger", "contactRelation": "Beziehung", "contactPhone": "Telefon Angehöriger", "contactEmail": "E-Mail Angehöriger"}
	header := "Nachname;Vorname;Geb.-Datum;Angehöriger;Beziehung;Telefon Angehöriger;E-Mail Angehöriger\n"

	e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients", office, importPayload("kunden.csv",
		header+"Eins;Kunde;01.02.1940;Thomas Eins;Sohn;0151-1;thomas@example.com\nZwei;Kunde;01.02.1940;;;;\n", mapping, ""))
	contact := e.scalar(t, `SELECT contacts->0->>'name' || '|' || (contacts->0->>'relation') || '|' || (contacts->0->>'phone') || '|' ||
		(contacts->0->>'email') || '|' || (contacts->0->>'authorized') FROM clients WHERE tenant_id=$1 AND last_name='Eins'`, fx.ID)
	if contact != "Thomas Eins|Sohn|0151-1|thomas@example.com|false" {
		t.Fatalf("contact = %q", contact)
	}
	if n := e.scalar(t, `SELECT jsonb_array_length(contacts)::text FROM clients WHERE tenant_id=$1 AND last_name='Zwei'`, fx.ID); n != "0" {
		t.Fatalf("a row without a relative has %s contacts", n)
	}

	bad := header + "Drei;Kunde;01.02.1940;;Tochter;0151-3;\nVier;Kunde;01.02.1940;Eva Vier;Tochter;;keine-mail\n"
	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office, importPayload("bad.csv", bad, mapping, ""))
	if issue := findImportIssue(importErrors(t, out), 1); issue == nil || issue["column"] != "Angehöriger" || issue["reason"] != "Name des Kontakts fehlt" {
		t.Fatalf("issue for the nameless contact = %v", issue)
	}
	if issue := findImportIssue(importErrors(t, out), 2); issue == nil || issue["column"] != "E-Mail Angehöriger" || issue["reason"] != "Ungültige E-Mail-Adresse" {
		t.Fatalf("issue for the bad e-mail = %v", issue)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name IN ('Drei','Vier')`, fx.ID); n != "0" {
		t.Fatalf("a refused file left %s clients", n)
	}
}

// Story: csv-import: Zu große Arbeitsmappe
func TestCsvImportRefusesAWorkbookOverTheRowLimit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	book := excelize.NewFile()
	rows := csvimport.MaxRows + 1
	if err := book.SetSheetRow("Sheet1", "A1", &[]string{"Nachname", "Vorname"}); err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= rows+1; i++ {
		if err := book.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i), &[]string{fmt.Sprintf("Import%d", i), "Kunde"}); err != nil {
			t.Fatal(err)
		}
	}
	var file bytes.Buffer
	if err := book.Write(&file); err != nil {
		t.Fatal(err)
	}
	before := e.scalar(t, `SELECT count(*) FROM clients WHERE tenant_id=$1`, fx.ID)

	out := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/clients", office, map[string]any{
		"fileName": "kunden.xlsx", "contentBase64": base64.StdEncoding.EncodeToString(file.Bytes()),
		"mapping": map[string]string{"lastName": "Nachname", "firstName": "Vorname"},
	})
	if message, _ := out["message"].(string); !strings.Contains(message, "5.000 Zeilen") {
		t.Fatalf("message = %q, want it to name the limit of 5.000 rows", message)
	}
	if after := e.scalar(t, `SELECT count(*) FROM clients WHERE tenant_id=$1`, fx.ID); after != before {
		t.Fatalf("the refused workbook left %s clients behind the %s before", after, before)
	}
}
