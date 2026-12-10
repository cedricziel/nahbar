//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change befristung-entscheidung
// (task 3.1), walked as one story through the public API with Matthias' own
// workbook: four months before Sandra's fixed term ends the office is asked
// and notified, Nicole is not, an extension closes the question and asks it
// again a year later, and Melanie, whose exit comes before her contract end,
// is never asked. It carries no "Story:" tag: every scenario it touches is
// tagged on the finer tests of story_befristung_entscheidung_test.go.
func TestJourneyBefristungEntscheidung(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)
	_, found := importMatthiasEmployees(t, office)
	at := func(y int, m time.Month, d int) string { return noonOn(time.Date(y, m, d, 0, 0, 0, 0, time.Local)) }

	sandra := contractCase{id: found["Sandra Hoffmeister"]["id"].(string), name: "Sandra Hoffmeister",
		end: time.Date(2027, time.January, 31, 0, 0, 0, 0, time.Local)}
	if !isDay(found["Sandra Hoffmeister"]["contractEnd"], sandra.end) {
		t.Fatalf("Sandra's contract end = %v, want 31.01.2027 from the workbook", found["Sandra Hoffmeister"]["contractEnd"])
	}

	// One day before four months: no question. On the day: the list and the notice.
	if sandra.hasQuestion(t, office, at(2026, time.September, 29)) || len(sandra.notices(t, office, at(2026, time.September, 29))) != 0 {
		t.Fatal("Sandra is asked about on 29.09.2026")
	}
	if !sandra.hasQuestion(t, office, at(2026, time.September, 30)) {
		t.Fatal("Sandra is missing under \"Befristungen entscheiden\" on 30.09.2026")
	}
	notices := sandra.notices(t, office, at(2026, time.September, 30))
	want := "Befristung von Sandra Hoffmeister endet am 31.01.2027: übernehmen, verlängern oder auslaufen lassen?"
	if len(notices) != 1 || notices[0]["text"] != want {
		t.Fatalf("notices = %v, want one saying %q", notices, want)
	}

	// Nicole gets neither list nor notice and may not decide.
	nicole.send(t, "GET", "/api/v1/contract-decisions/open", nil, map[string]string{"X-Test-Now": at(2026, time.September, 30)}).
		expectStatus(t, http.StatusForbidden)
	if n := sandra.notices(t, nicole, at(2026, time.September, 30)); len(n) != 0 {
		t.Fatalf("the team lead got notices %v", n)
	}
	sandra.decide(t, nicole, at(2026, time.September, 30), map[string]any{"decision": "uebernehmen"}, http.StatusForbidden)

	// A year's extension closes the question, which comes back four months before the new end.
	newEnd := time.Date(2028, time.January, 31, 0, 0, 0, 0, time.Local)
	sandra.decide(t, office, at(2026, time.September, 30), map[string]any{"decision": "verlaengern", "newContractEnd": day(newEnd)}, http.StatusOK)
	if sandra.hasQuestion(t, office, at(2026, time.September, 30)) {
		t.Fatal("Sandra is still asked about after the extension")
	}
	if sandra.hasQuestionAbout(t, office, at(2027, time.September, 29), newEnd) || !sandra.hasQuestionAbout(t, office, at(2027, time.September, 30), newEnd) {
		t.Fatal("the question about the new end does not fall due on 30.09.2027")
	}
	employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+sandra.id, nil).object(t)
	decisions, _ := employee["contractDecisions"].([]any)
	if len(decisions) != 1 || !isDay(employee["contractEnd"], newEnd) {
		t.Fatalf("employee after the extension: contractEnd %v, decisions %v", employee["contractEnd"], employee["contractDecisions"])
	}
	if d := decisions[0].(map[string]any); d["decision"] != "verlaengern" || d["contractEnd"] != "2027-01-31" || d["newContractEnd"] != day(newEnd) || d["decidedBy"] == "" {
		t.Fatalf("decision = %v", d)
	}

	// The decision stands in the change history.
	history := office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=employee_contract_decision", nil).object(t)
	if items, _ := history["items"].([]any); len(items) == 0 {
		t.Fatalf("no history entry for the decision: %v", history)
	}

	// Melanie leaves before her contract ends: never a question.
	melanie := contractCase{id: found["Melanie Krüger"]["id"].(string), name: "Melanie Krüger",
		end: time.Date(2027, time.March, 31, 0, 0, 0, 0, time.Local)}
	exit := found["Melanie Krüger"]
	body := map[string]any{"firstName": exit["firstName"], "lastName": exit["lastName"], "email": exit["email"], "employmentType": exit["employmentType"],
		"weeklyHours": exit["weeklyHours"], "vacationDays": exit["vacationDays"], "team": exit["team"], "location": exit["location"],
		"homeAddress": exit["homeAddress"], "homeLat": exit["homeLat"], "homeLng": exit["homeLng"], "startDate": fmt.Sprint(exit["startDate"])[:10],
		"contractEnd": "2027-03-31", "exitDate": "2026-12-31", "active": true, "qualifications": exit["qualifications"]}
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+melanie.id, body)
	if melanie.hasQuestion(t, office, at(2026, time.December, 1)) {
		t.Fatal("Melanie is asked about although she leaves on 31.12.2026")
	}
}
