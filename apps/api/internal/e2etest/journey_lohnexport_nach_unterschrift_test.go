//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change lohnexport-nach-unterschrift
// (task 3.1), walked through the public API: two employees have an approved
// travel statement for the same month, only Petra signs, and the payroll
// export holds Petra's statement and not Peter's until Peter has signed too.
// The statement of Peter stays available as PDF and single CSV, and the office
// finds him among the open signatures. It carries no "Story:" tag: the
// scenarios it touches are tagged on the finer tests of
// travel_signature_integration_test.go and story_lohnexport_nach_unterschrift_test.go.
func TestJourneyLohnexportNachUnterschrift(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	month, people, paths := approvedStatements(t, office, 2)
	petra, peter := people[0], people[1]
	today := localToday().Format("02.01.2006")

	// Nobody has signed: neither statement is exported, both are counted.
	rows, unsigned0 := payrollExport(t, office, month, petra, peter)
	if len(rows) != 0 || unsigned0 < 2 {
		t.Fatalf("export before any signature: rows %v, %d unsigned, want no E2E row and at least 2 unsigned", rows, unsigned0)
	}

	// Petra signs: her row appears with the date, Peter's stays out.
	petra.login(t).must(t, http.StatusOK, "POST", paths[0]+"/sign", map[string]any{"signature": proofSignature})
	rows, unsigned1 := payrollExport(t, office, month, petra, peter)
	if got, ok := rows[petra.run]; !ok || got != today {
		t.Errorf("Petra's signing date = %q (in export: %v), want %q", got, ok, today)
	}
	if _, ok := rows[peter.run]; ok {
		t.Errorf("the export holds Peter's statement before he signed: %v", rows)
	}
	if unsigned1 != unsigned0-1 {
		t.Errorf("unsigned statements: %d, want %d", unsigned1, unsigned0-1)
	}

	// Peter's statement is not lost: PDF and single CSV stay available, and the
	// office finds it among the open signatures.
	office.mustDocument(t, paths[1]+"/export.pdf", "application/pdf", "%PDF")
	single := office.must(t, http.StatusOK, "GET", paths[1]+"/export.csv", nil)
	if !strings.Contains(string(single.body), e2ePrefix+" Feld "+peter.run) {
		t.Errorf("single csv of Peter's unsigned statement: %q", single.body)
	}
	open := map[string]bool{}
	for _, s := range office.must(t, http.StatusOK, "GET", "/api/v1/travel-statements?signature=open&month="+month, nil).items(t) {
		open[s["employeeId"].(string)] = true
	}
	if !open[peter.employeeID] || open[petra.employeeID] {
		t.Errorf("open signatures: Peter %v, Petra %v, want only Peter", open[peter.employeeID], open[petra.employeeID])
	}

	// Peter signs: now both are in the export, and nothing of the two is open.
	peter.login(t).must(t, http.StatusOK, "POST", paths[1]+"/sign", map[string]any{"signature": proofSignature})
	rows, unsigned2 := payrollExport(t, office, month, petra, peter)
	for _, f := range []*feldFixture{petra, peter} {
		if got, ok := rows[f.run]; !ok || got != today {
			t.Errorf("signing date of %s = %q (in export: %v), want %q", f.run, got, ok, today)
		}
	}
	if unsigned2 != unsigned0-2 {
		t.Errorf("unsigned statements: %d, want %d", unsigned2, unsigned0-2)
	}
}
