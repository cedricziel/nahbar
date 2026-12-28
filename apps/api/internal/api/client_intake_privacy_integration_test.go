package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// intakeFields are the columns of the Erstgespräch in the database, the
// keys of the change history and of the Datenauskunft.
var intakeFields = []string{"billing_email", "directions", "home_care_service", "home_care_service_name", "gp_name", "gp_phone",
	"tasks", "tasks_note", "agreements", "health_notes", "health_note", "referral", "referral_note", "insurance_kind",
	"advance_directive", "advance_directive_place"}

// intakeTexts are texts of the Erstgespräch that must not survive an erasure anywhere.
var intakeTexts = []string{"rechnung@beispiel.de", "Hinterhaus, zweite Klingel", "Pflegedienst Sonnenschein", "Dr. Weber", "02353 123456",
	"Blumen gießen", "Schlüssel beim Nachbarn", "insulinpflichtig", "Frühstück vor der Spritze", "Pflegeberatung", "beim Sohn"}

// fillIntake saves the Erstgespräch of Frau Meier and changes the agreements
// once, so the history holds the texts in more than one entry.
func fillIntake(t *testing.T, e *itEnv, fx tenantFx) {
	t.Helper()
	path := "/api/v1/clients/" + fx.ClientID
	e.expect(t, http.StatusOK, "PUT", path, fx.Tokens["office"], clientWith(intakeBody()))
	e.expect(t, http.StatusOK, "PUT", path, fx.Tokens["office"], map[string]any{"agreements": "Schlüssel beim Nachbarn, Zweitschlüssel im Büro"})
	e.expect(t, http.StatusOK, "PUT", path, fx.Tokens["office"], map[string]any{"agreements": "Schlüssel beim Nachbarn"})
}

// historyHoldsIntake counts the history entries of the client that still carry
// a value of the Erstgespräch.
func historyHoldsIntake(t *testing.T, e *itEnv, fx tenantFx) int {
	t.Helper()
	total := 0
	for _, column := range intakeFields {
		n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client' AND entity_id=$2
			AND (jsonb_typeof(before -> $3) IN ('string','array') OR jsonb_typeof(after -> $3) IN ('string','array'))`, fx.ID, fx.ClientID, column)
		if n != "0" {
			total++
		}
	}
	return total
}

func choiceListsOf(t *testing.T, e *itEnv, fx tenantFx) string {
	t.Helper()
	return e.scalar(t, `SELECT COALESCE(string_agg(kind || ':' || label || ':' || active::text, ', ' ORDER BY kind, position), '')
		FROM client_choice_lists WHERE tenant_id=$1`, fx.ID)
}

// requireEmptyIntake checks columns and change history; the audit copies only
// when audit is set: archiving keeps them like the phone number and the notes.
func requireEmptyIntake(t *testing.T, e *itEnv, fx tenantFx, step string, audit bool) {
	t.Helper()
	got := e.scalar(t, `SELECT concat_ws('|', billing_email, directions, home_care_service, home_care_service_name, gp_name, gp_phone,
		tasks::text, tasks_note, agreements, health_notes::text, health_note, referral, referral_note, insurance_kind,
		advance_directive, advance_directive_place, 'end')
		FROM clients WHERE id=$1`, fx.ClientID)
	if want := "||unknown||||[]|||[]|||||unknown||end"; got != want {
		t.Errorf("%s: Spalten des Erstgesprächs %q, erwartet %q", step, got, want)
	}
	if n := historyHoldsIntake(t, e, fx); n != 0 {
		t.Errorf("%s: der Änderungsverlauf trägt noch %d Felder des Erstgesprächs", step, n)
	}
	for _, text := range intakeTexts {
		if !audit {
			break
		}
		if copies := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND (before::text LIKE $3 OR after::text LIKE $3)`,
			fx.ID, fx.ClientID, "%"+text+"%"); copies != "0" {
			t.Errorf("%s: %s Einträge des Protokolls tragen noch %q", step, copies, text)
		}
	}
}

// Story: erstgespraech: Löschung leert das Erstgespräch
func TestAnonymisationEmptiesTheErstgespraech(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	fillIntake(t, e, fx)
	long := time.Now().AddDate(-12, 0, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", long, 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, long, 4500)
	lists := choiceListsOf(t, e, fx)
	if n := historyHoldsIntake(t, e, fx); n == 0 {
		t.Fatal("der Änderungsverlauf trägt das Erstgespräch gar nicht; der Test würde nichts prüfen")
	}

	out := e.expect(t, http.StatusOK, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Neu Kunde"})
	if steps, _ := json.Marshal(out["steps"]); string(steps) != `["erase_archive","erase_care_records","anonymize"]` {
		t.Fatalf("Schritte %s, erwartet die Anonymisierung", steps)
	}
	requireEmptyIntake(t, e, fx, "Anonymisierung", true)
	got := e.expect(t, http.StatusOK, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if got["anonymizedAt"] == nil || got["homeCareService"] != "unknown" || got["directions"] != "" || got["insuranceKind"] != "" {
		t.Errorf("der anonymisierte Kunde zeigt noch Angaben: %v", got)
	}
	if after := choiceListsOf(t, e, fx); after != lists {
		t.Errorf("die Auswahllisten des Mandanten haben sich verändert:\n vorher %s\n nachher %s", lists, after)
	}
}

func TestArchiveEmptiesTheErstgespraech(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	fillIntake(t, e, fx)
	e.exec(t, `UPDATE clients SET status='ended', end_date=CURRENT_DATE - 1 WHERE id=$1`, fx.ClientID)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -2, 0), 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, time.Now().AddDate(0, -1, 0), 3000)
	lists := choiceListsOf(t, e, fx)

	out := e.expect(t, http.StatusOK, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Neu Kunde"})
	if plan, _ := out["plan"].(map[string]any); plan["mode"] != "archive" {
		t.Fatalf("Antwort %v, erwartet die Archivierung", out)
	}
	requireEmptyIntake(t, e, fx, "Archivierung", false)
	if after := choiceListsOf(t, e, fx); after != lists {
		t.Errorf("die Auswahllisten des Mandanten haben sich verändert: %s", after)
	}
}

func TestDeletionRemovesTheErstgespraechWithTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	fillIntake(t, e, fx)
	lists := choiceListsOf(t, e, fx)
	e.expect(t, http.StatusOK, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Neu Kunde"})
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID); n != "0" {
		t.Fatalf("der Kunde wurde nicht gelöscht")
	}
	if n := historyHoldsIntake(t, e, fx); n != 0 {
		t.Errorf("der Änderungsverlauf trägt noch %d Felder des Erstgesprächs", n)
	}
	if after := choiceListsOf(t, e, fx); after != lists {
		t.Errorf("die Auswahllisten des Mandanten haben sich verändert: %s", after)
	}
}

func TestPersonalDataExportHoldsTheErstgespraech(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	fillIntake(t, e, fx)

	rec := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["pdl"])
	if rec.Code != http.StatusOK {
		t.Fatalf("Auskunft: Status %d: %s", rec.Code, rec.Body.String())
	}
	var master map[string]any
	if err := json.Unmarshal(unzip(t, rec.Body.Bytes())["stammdaten.json"], &master); err != nil {
		t.Fatal(err)
	}
	for _, column := range intakeFields {
		if _, present := master[column]; !present {
			t.Errorf("die Auskunft enthält %s nicht", column)
		}
	}
	text, _ := json.Marshal(master)
	for _, want := range []string{"rechnung@beispiel.de", "Hinterhaus, zweite Klingel von oben", "Pflegedienst Sonnenschein", "Dr. Weber", "02353 123456",
		"Blumen gießen", "Schlüssel beim Nachbarn", "insulinpflichtig / Unterzuckerung möglich", "Frühstück vor der Spritze", "Pflegeberatung", "statutory", "beim Sohn"} {
		if !strings.Contains(string(text), want) {
			t.Errorf("die Auskunft enthält %q nicht", want)
		}
	}
}

func TestEveryChangeOfTheErstgespraechIsInTheHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID
	e.expect(t, http.StatusOK, "PUT", path, fx.Tokens["office"], clientWith(intakeBody()))
	changes := e.changes(t, fx.ID, "client", fx.ClientID)
	last := changes[len(changes)-1]
	for _, column := range intakeFields {
		if column == "referral_note" {
			continue // stays empty for "Pflegeberatung"
		}
		if !slices.Contains(last.Changed, column) {
			t.Errorf("die Änderung am Erstgespräch nennt %s nicht unter den geänderten Feldern %v", column, last.Changed)
		}
	}
	// Nobody but the office and the PDL reads the history.
	for role, want := range map[string]int{"office": 200, "pdl": 200, "teamlead": 403, "field": 403, "client": 403} {
		e.expect(t, want, "GET", "/api/v1/history/client/"+fx.ClientID, fx.Tokens[role], nil)
	}
}
