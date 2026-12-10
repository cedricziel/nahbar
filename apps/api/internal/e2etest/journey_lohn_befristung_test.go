//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change import-lohn-45b-befristung
// (task 4.1), walked as one story through the public API: Matthias imports his
// workbook, reads wage and fixed term of all ten employees, raises one wage,
// is warned when a series outlasts a contract, Nicole sees no wage, and the
// office imports a client list with the use of the relief amount. It carries
// no "Story:" tag: every scenario it touches is tagged on the finer tests of
// story_import_lohn_45b_befristung_test.go.
func TestJourneyLohnBefristung(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)

	// The workbook goes through preview and run; wage and contract end are suggested.
	preview, found := importMatthiasEmployees(t, office)
	mapping := preview["mapping"].(map[string]any)
	if mapping["contractEnd"] != "Befristet bis" || mapping["hourlyWage"] != "Grundlohn €/Std." || mapping["allowance45b"] != "Zulage §45b €/Std." {
		t.Fatalf("suggested = %v", mapping)
	}
	rows := sampleRows(t, "mitarbeiterinnen-windows1252.csv")

	// Wage and fixed term of every employee, on the employee and in the wage history.
	for _, row := range rows {
		who := row["Vorname"] + " " + row["Nachname"]
		e := found[who]
		id := e["id"].(string)
		if end, _ := e["contractEnd"].(string); !strings.HasPrefix(end, isoDay(row["Befristet bis"])) {
			t.Errorf("%s: contractEnd = %v, want %s", who, e["contractEnd"], isoDay(row["Befristet bis"]))
		}
		inCents := strings.NewReplacer(",", "", ".", "")
		baseCents, total := inCents.Replace(row["Grundlohn €/Std."]), inCents.Replace(row["Gesamtlohn €/Std."])
		history := office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)
		if len(history) != 1 || fmt.Sprint(history[0]["hourlyCents"]) != baseCents || fmt.Sprint(history[0]["totalHourlyCents"]) != total ||
			history[0]["validFrom"] != isoDay(row["Eintrittsdatum"]) {
			t.Errorf("%s: wage history = %v, want %s ct (total %s) since %s", who, history, baseCents, total, row["Eintrittsdatum"])
		}
		if wage, _ := e["currentWage"].(map[string]any); wage == nil || fmt.Sprint(wage["hourlyCents"]) != baseCents ||
			fmt.Sprint(wage["totalHourlyCents"]) != total {
			t.Errorf("%s: currentWage = %v, want %s ct (total %s)", who, e["currentWage"], baseCents, total)
		}
	}

	// A raise from a later date is a second entry; today's wage stays.
	first := rows[0]
	who := first["Vorname"] + " " + first["Nachname"]
	id := found[who]["id"].(string)
	office.must(t, http.StatusCreated, "POST", wagesPath(id), map[string]any{"validFrom": day(localToday().AddDate(0, 0, 30)), "hourlyCents": 9900})
	history := office.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)
	if len(history) != 2 || history[0]["hourlyCents"] != float64(9900) {
		t.Fatalf("%s: wage history after the raise = %v", who, history)
	}
	current := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)["currentWage"].(map[string]any)
	if current["hourlyCents"] == float64(9900) {
		t.Errorf("%s: the raise of next month is already the current wage: %v", who, current)
	}

	// A series that outlasts the contract warns the planner.
	end := localToday().AddDate(0, 0, 10)
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, map[string]any{"contractEnd": day(end)})
	client := createStoryClient(t, office, newStoryClient())
	serviceID := office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t)[0]["id"].(string)
	res := office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", map[string]any{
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
	if want := "endet am " + end.Format("02.01.2006"); !strings.Contains(fmt.Sprint(res["warnings"]), want) {
		t.Errorf("warnings = %v, want one with %q", res["warnings"], want)
	}

	// Nicole sees the wages of her own team only, not those of the imported employees.
	nicolesTeam := nicole.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["team"]
	nicole.must(t, http.StatusForbidden, "GET", wagesPath(id), nil)
	for _, e := range nicole.must(t, http.StatusOK, "GET", "/api/v1/employees", nil).items(t) {
		if _, ok := e["currentWage"]; ok && e["team"] != nicolesTeam {
			t.Fatalf("the team lead sees a wage of another team in the list: %v", e)
		}
	}

	// A client list says who uses the relief amount.
	rate := reliefRate(t, office)
	prefix := "E2E Journey " + rand.Text()[:6]
	importRun(t, office, "clients", "kunden.csv",
		csvFile("Nachname;Vorname;Geburtsdatum;Pflegegrad;Entlastungsbetrag genutzt",
			[][]string{{prefix + " Ja", "Frau", "01.02.1940", "2", "ja"}, {prefix + " Nein", "Herr", "01.02.1941", "2", "nein"}}),
		nil, "").expectStatus(t, http.StatusOK)
	t.Cleanup(func() {
		for _, c := range clientsNamed(t, office, prefix) {
			office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+c["id"].(string), map[string]any{"status": "ended"})
		}
	})
	for name, use := range map[string]bool{"Ja": true, "Nein": false} {
		c := clientsNamed(t, office, prefix+" "+name)
		if len(c) != 1 || c[0]["reliefInUse"] != use {
			t.Fatalf("%s: clients = %v", name, c)
		}
		got := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+c[0]["id"].(string), nil).object(t)
		if got["reliefEntitlementCents"] != float64(rate) {
			t.Errorf("%s: reliefEntitlementCents = %v, want %d", name, got["reliefEntitlementCents"], rate)
		}
	}
	var used []string
	for _, c := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?reliefInUse=true", nil).items(t) {
		if name := fmt.Sprint(c["lastName"]); strings.HasPrefix(name, prefix) {
			used = append(used, name)
		}
	}
	if len(used) != 1 || !strings.HasSuffix(used[0], " Ja") {
		t.Errorf("filter reliefInUse=true names %v, want the client who uses it", used)
	}
}
