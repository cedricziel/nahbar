//go:build e2e

package e2etest

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change personalbogen-export
// (task 3.1), walked as one story through the public API with Matthias' own
// workbook: the office completes the personnel details of Sandra and Andrea,
// exports Sandra's sheet as PDF and the whole workbook as CSV, finds both in
// the access log, and the PDL, who has no right to export, is refused and
// found there too. It carries no "Story:" tag: every scenario it touches is
// tagged on the finer tests of story_personalbogen_export_test.go.
func TestJourneyPersonalbogenExport(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	pdl := login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))
	_, found := importMatthiasEmployees(t, office)

	complete := func(name string, personnel map[string]any) string {
		e := found[name]
		id := e["id"].(string)
		body := map[string]any{"firstName": e["firstName"], "lastName": e["lastName"], "email": e["email"], "employmentType": e["employmentType"],
			"weeklyHours": e["weeklyHours"], "vacationDays": e["vacationDays"], "team": e["team"], "location": e["location"],
			"homeAddress": e["homeAddress"], "homeLat": e["homeLat"], "homeLng": e["homeLng"], "startDate": strings.SplitN(e["startDate"].(string), "T", 2)[0],
			"contractEnd": strings.SplitN(e["contractEnd"].(string), "T", 2)[0], "active": true, "qualifications": e["qualifications"], "personnel": personnel}
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, body)
		return id
	}
	sandra := complete("Sandra Hoffmeister", map[string]any{
		"socialSecurityNumber": "12010190A123", "taxId": "86095742719", "iban": "DE89 3704 0044 0532 0130 00", "accountHolder": "Sandra Hoffmeister"})
	andrea := complete("Andrea Schulte", map[string]any{
		"taxId": "47036892816", "otherMinijob": true, "pensionInsuranceWaiver": true})

	// Sandra's sheet: personnel details, her contract end from the workbook and the wage split of the workbook.
	text := sheetPDF(t, office, sandra)
	for _, want := range []string{"Sandra", "Hoffmeister", "12010190A123", "86095742719", "DE89370400440532013000", "Befristet bis 31.01.2027",
		"Grundlohn 14,50 €/Std.", "Zulage § 45b 0,50 €/Std.", "Gesamtstundenlohn 15,00 €/Std.", "Teilzeit"} {
		if !strings.Contains(text, want) {
			t.Errorf("Sandra's Personalbogen lacks %q: %s", want, text)
		}
	}
	if minijob := sheetPDF(t, office, andrea); !strings.Contains(minijob, "Weiterer Minijob Ja") || !strings.Contains(minijob, "Minijob") {
		t.Errorf("Andrea's Personalbogen lacks the minijob answers: %s", minijob)
	}

	// The CSV of the workbook: one row each, the wage as the workbook has it.
	var ids []string
	for _, e := range found {
		ids = append(ids, e["id"].(string))
	}
	header, rows := sheetCSV(t, office, "?team=all&ids="+strings.Join(ids, ","))
	if len(rows) != len(ids) {
		t.Fatalf("the CSV has %d rows, the workbook has %d employees", len(rows), len(ids))
	}
	for _, row := range rows {
		if row[csvColumn(t, header, "Grundlohn")] != "14,50" || row[csvColumn(t, header, "Zulage § 45b")] != "0,50" || row[csvColumn(t, header, "Gesamtstundenlohn")] != "15,00" {
			t.Errorf("wage of %v = %v", row[csvColumn(t, header, "Nachname")], row)
		}
	}

	// The PDL may not export, in either form, and is on record for it.
	pdl.must(t, http.StatusForbidden, "GET", "/api/v1/employees/"+sandra+"/personnel-sheet.pdf", nil)
	pdl.must(t, http.StatusForbidden, "GET", "/api/v1/employees/personnel-sheets.csv", nil)
	items := pollSheetAccess(t, office, "entityId="+sandra, func(items []map[string]any) bool {
		var ok, refused bool
		for _, item := range items {
			ok = ok || item["status"] == float64(200)
			refused = refused || item["status"] == float64(403)
		}
		return ok && refused
	})
	for _, item := range items {
		if item["userName"] == nil || !slices.Contains(toStrings(item["entityIds"]), sandra) {
			t.Errorf("entry %v lacks the person or Sandra", item)
		}
	}
}
