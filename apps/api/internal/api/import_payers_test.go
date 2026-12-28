package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const payerImportHeader = "Name;Art;IK-Nummer;Straße;PLZ;Ort;Telefon;E-Mail für Rechnungen;Versandweg;Ansprechpartner\n"

func payerImport(rows ...string) map[string]any {
	return importPayload("kassen.csv", payerImportHeader+strings.Join(rows, "\n")+"\n", nil, "")
}

func previewStatus(t *testing.T, preview map[string]any, row int) string {
	t.Helper()
	status, _ := preview["rows"].([]any)[row].(map[string]any)["Status"].(string)
	return status
}

// Story: csv-import: Kassen vor den Kunden importieren
func TestCsvImportPayersBeforeTheClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	before := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID)
	var payers []string
	clients := "Nachname;Vorname;Geb.-Datum;Krankenkasse\n"
	for i := range 12 {
		payers = append(payers, fmt.Sprintf("Kasse %c;Pflegekasse;1000001%02d;Kassenweg %d;58553;Halver;02353 1;rechnung%d@kasse.example;E-Mail;Erika Beispiel", 'A'+i, i, i+1, i))
		clients += fmt.Sprintf("Kunde%c;Test;01.02.1940;Kasse %c\n", 'A'+i, 'A'+i)
	}
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/payers/preview", office, payerImport(payers...))
	if len(importErrors(t, preview)) != 0 || previewStatus(t, preview, 0) != "wird angelegt" {
		t.Fatalf("preview = %v", preview)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID); n != before {
		t.Fatal("the preview wrote payers")
	}
	result := e.expect(t, http.StatusOK, "POST", "/api/v1/import/payers", office, payerImport(payers...))
	if result["imported"] != float64(12) || result["updated"] != float64(0) {
		t.Fatalf("result = %v", result)
	}
	e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients", office, importPayload("kunden.csv", clients, nil, ""))
	if n := e.scalar(t, `SELECT count(*)::text FROM clients c JOIN payers p ON p.id=c.payer_id
		WHERE c.tenant_id=$1 AND c.last_name LIKE 'Kunde_' AND right(p.name,1)=right(c.last_name,1)`, fx.ID); n != "12" {
		t.Fatalf("%s clients have their payer, want 12", n)
	}
	if got := e.scalar(t, `SELECT concat_ws('/', entlastung_payment, entlastung_dispatch, contacts->0->>'name', contacts->0->>'main')
		FROM payers WHERE tenant_id=$1 AND name='Kasse A'`, fx.ID); got != "self/email/Erika Beispiel/true" {
		t.Fatalf("Kasse A = %s", got)
	}
}

// Story: csv-import: Kasse gibt es schon
func TestCsvImportUpdatesAPayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	office := fx.Tokens["office"]
	insert := `INSERT INTO payers (tenant_id, name, type, ik_number, phone, email, active, contacts)
		VALUES ($1,$2,'pflegekasse',$3,'02353 9','alt@kasse.example',$4,'[{"name":"Max Beispiel","main":true}]') RETURNING id::text`
	id := e.scalar(t, insert, fx.ID, "Kasse Alt", "100000101", true)
	unnumbered := e.scalar(t, insert, fx.ID, "Kasse-Ohne IK", "", false)
	foreign := e.scalar(t, insert, other.ID, "Kasse Alt", "100000101", true)
	count := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID)

	file := payerImport(
		"Kasse Neu;Pflegekasse;100000101;;;;;neu@kasse.example;;Erika Beispiel",
		"kasse ohne ik;Pflegekasse;100000102;;;Halver;;;;",
	)
	preview := e.expect(t, http.StatusOK, "POST", "/api/v1/import/payers/preview", office, file)
	if previewStatus(t, preview, 0) != "wird aktualisiert" || previewStatus(t, preview, 1) != "wird aktualisiert, bleibt inaktiv" {
		t.Fatalf("preview = %v", preview["rows"])
	}
	result := e.expect(t, http.StatusOK, "POST", "/api/v1/import/payers", office, file)
	if result["updated"] != float64(2) {
		t.Fatalf("result = %v", result)
	}
	state := `SELECT concat_ws('/', name, phone, email, active, contacts->0->>'name', contacts->0->>'main', contacts->1->>'name', contacts->1->>'main') FROM payers WHERE id=$1`
	if got := e.scalar(t, state, id); got != "Kasse Neu/02353 9/neu@kasse.example/t/Erika Beispiel/true/Max Beispiel/false" {
		t.Fatalf("updated payer = %s", got)
	}
	if got := e.scalar(t, `SELECT concat_ws('/', ik_number, city, email, active) FROM payers WHERE id=$1`, unnumbered); got != "100000102/Halver/alt@kasse.example/f" {
		t.Fatalf("payer matched by name = %s", got)
	}
	if got := e.scalar(t, `SELECT email FROM payers WHERE id=$1`, foreign); got != "alt@kasse.example" {
		t.Fatalf("another tenant's payer changed: %s", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID); n != count {
		t.Fatalf("the import created a payer: %s, was %s", n, count)
	}
}

// Story: csv-import: Unbekannte Art
func TestCsvImportPayersNamesBadRows(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, name := range []string{"Doppelt", "Doppelt"} {
		e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,$2,'other') RETURNING id::text`, fx.ID, name)
	}
	before := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID)
	file := payerImport(
		"Verein Halver;Verein;;;;;;;;",
		"Kasse B;;;;;;;;;",
		"Doppelt;Sonstiger;;;;;;;;",
		"Kasse C;Pflegekasse;12;;;;;;;",
		"Kasse D;Pflegekasse;;;;;;;E-Mail;",
		"Kasse E;Pflegekasse;;;;;;;Fax;",
		"Kasse F;Sozialamt;;;;;;;;",
		"KASSE F;Sozialamt;;;;;;;;",
	)
	issues := importErrors(t, e.expect(t, http.StatusOK, "POST", "/api/v1/import/payers/preview", office, file))
	for row, want := range map[float64]string{
		1: "Art/Unbekannte Art. Erlaubt sind: Pflegekasse, Private Pflegeversicherung, Sozialamt, Kommune, Selbstzahler, Sonstiger",
		2: "Art/Pflichtfeld",
		3: "Name/Kostenträger nicht eindeutig",
		4: "IK-Nummer/Ungültige IK-Nummer (erwartet 9 Ziffern)",
		5: "E-Mail für Rechnungen/Für den Versand per E-Mail fehlt die E-Mail-Adresse",
		6: "Versandweg/Unbekannter Versandweg. Erlaubt sind: E-Mail, Post",
		8: "Name/Kostenträger steht schon in Zeile 7",
	} {
		issue := findImportIssue(issues, row)
		if issue == nil || fmt.Sprintf("%v/%v", issue["column"], issue["reason"]) != want {
			t.Errorf("row %v: %v, want %s", row, issue, want)
		}
	}
	if len(issues) != 7 {
		t.Errorf("issues = %v, want 7", issues)
	}
	e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/import/payers", office, file)
	if n := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1`, fx.ID); n != before {
		t.Fatalf("a refused file left payers: %s, was %s", n, before)
	}
}

// Story: csv-import: Ohne Berechtigung
func TestCsvImportPayersNeedsTheCatalogPermission(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	file := payerImport("Kasse G;Pflegekasse;;;;;;;;")
	for _, role := range []string{"field", "teamlead"} {
		for _, path := range []string{"/api/v1/import/payers/preview", "/api/v1/import/payers"} {
			e.expect(t, http.StatusForbidden, "POST", path, fx.Tokens[role], file)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM payers WHERE tenant_id=$1 AND name='Kasse G'`, fx.ID); n != "0" {
		t.Fatal("a refused import wrote a payer")
	}
	preset := map[string]any{"kind": "payers", "name": "Kassenliste", "mapping": map[string]string{"name": "Kasse", "type": "Art"}}
	e.expect(t, http.StatusCreated, "POST", "/api/v1/import/presets", fx.Tokens["office"], preset)
	e.expect(t, http.StatusForbidden, "POST", "/api/v1/import/presets", fx.Tokens["teamlead"], preset)
}
