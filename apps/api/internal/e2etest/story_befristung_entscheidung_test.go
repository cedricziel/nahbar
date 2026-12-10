//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Scenarios of openspec/changes/befristung-entscheidung: the decision four months before a fixed-term contract ends.
func TestStoriesBefristungEntscheidung(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)

	// Story: lohn-und-befristung: Frage vier Monate vorher
	t.Run("Frage vier Monate vorher", func(t *testing.T) {
		c := newContractCase(t, office)
		before, due := noonOn(c.due.AddDate(0, 0, -1)), noonOn(c.due)

		if c.hasQuestion(t, office, before) {
			t.Errorf("%s is asked about one day before the due date", c.name)
		}
		if n := c.notices(t, office, before); len(n) != 0 {
			t.Errorf("notice one day before the due date: %v", n)
		}

		if !c.hasQuestion(t, office, due) {
			t.Fatalf("%s is missing under \"Befristungen entscheiden\" on the due date", c.name)
		}
		got := c.notices(t, office, due)
		want := fmt.Sprintf("Befristung von %s endet am %s: übernehmen, verlängern oder auslaufen lassen?", c.name, c.end.Format("02.01.2006"))
		if len(got) != 1 || got[0]["text"] != want || got[0]["kind"] != "contract_decision_due" || got[0]["employeeId"] != c.id || got[0]["readAt"] != nil {
			t.Fatalf("notices = %v, want one unread notice %q for the employee", got, want)
		}
	})

	// Story: lohn-und-befristung: Hinweis nur einmal
	t.Run("Hinweis nur einmal", func(t *testing.T) {
		c := newContractCase(t, office)
		first := c.notices(t, office, noonOn(c.due))
		if len(first) != 1 {
			t.Fatalf("notices on the due date = %v, want one", first)
		}
		office.must(t, http.StatusOK, "POST", "/api/v1/notices/"+first[0]["id"].(string)+"/read", nil)

		next := noonOn(c.due.AddDate(0, 0, 1))
		again := c.notices(t, office, next)
		if len(again) != 1 || again[0]["id"] != first[0]["id"] || again[0]["readAt"] == nil {
			t.Fatalf("notices the next day = %v, want the one read notice and no second", again)
		}
		if !c.hasQuestion(t, office, next) {
			t.Error("the question left the list when its notice was read")
		}
	})

	// Story: lohn-und-befristung: Teamleitung bekommt keine Frage
	t.Run("Teamleitung bekommt keine Frage", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		res := nicole.send(t, "GET", "/api/v1/contract-decisions/open", nil, map[string]string{"X-Test-Now": due})
		if res.status != http.StatusForbidden {
			t.Fatalf("team lead GET contract-decisions/open: status %d, want 403: %s", res.status, res.body)
		}
		if n := c.notices(t, nicole, due); len(n) != 0 {
			t.Errorf("the team lead got notices %v", n)
		}
	})

	// Story: lohn-und-befristung: Austritt vor dem Vertragsende
	t.Run("Austritt vor dem Vertragsende", func(t *testing.T) {
		end := contractEndAhead()
		exit := monthEnd(end.Year(), end.Month()-1)
		c := newContractCaseExit(t, office, &exit)
		due := noonOn(c.due)
		if c.hasQuestion(t, office, due) {
			t.Errorf("%s is asked about although the exit (%s) comes before the contract end (%s)", c.name, day(exit), day(c.end))
		}
		if n := c.notices(t, office, due); len(n) != 0 {
			t.Errorf("notices for an exit before the contract end: %v", n)
		}
	})

	// Story: lohn-und-befristung: Übernehmen
	t.Run("Übernehmen", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		c.notices(t, office, due)
		c.decide(t, office, due, map[string]any{"decision": "uebernehmen"}, http.StatusOK)

		employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+c.id, nil).object(t)
		if employee["contractEnd"] != nil {
			t.Errorf("contractEnd = %v, want none after the take-over", employee["contractEnd"])
		}
		if c.hasQuestion(t, office, due) {
			t.Error("the question is still open after the decision")
		}
		decisions, _ := employee["contractDecisions"].([]any)
		if len(decisions) != 1 {
			t.Fatalf("contractDecisions = %v, want one", employee["contractDecisions"])
		}
		d := decisions[0].(map[string]any)
		if d["decision"] != "uebernehmen" || d["contractEnd"] != day(c.end) || d["decidedBy"] == nil || d["decidedBy"] == "" || d["decidedAt"] == nil {
			t.Errorf("decision = %v, want uebernehmen of the contract end %s with person and time", d, day(c.end))
		}
		for _, n := range c.notices(t, office, due) {
			if n["readAt"] == nil {
				t.Errorf("notice %v stays unread after the decision", n)
			}
		}
	})

	// Story: lohn-und-befristung: Verlängern
	t.Run("Verlängern", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		newEnd := monthEnd(c.end.Year()+1, c.end.Month())
		c.decide(t, office, due, map[string]any{"decision": "verlaengern", "newContractEnd": day(newEnd), "note": "ein Jahr"}, http.StatusOK)

		employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+c.id, nil).object(t)
		if !isDay(employee["contractEnd"], newEnd) {
			t.Errorf("contractEnd = %v, want %s", employee["contractEnd"], day(newEnd))
		}
		if c.hasQuestion(t, office, due) {
			t.Error("the question is still open after the extension")
		}
		again := fourMonthsBefore(newEnd)
		if c.hasQuestionAbout(t, office, noonOn(again.AddDate(0, 0, -1)), newEnd) {
			t.Error("the question is back before four months of the new end")
		}
		if !c.hasQuestionAbout(t, office, noonOn(again), newEnd) {
			t.Errorf("the question is not back on %s, four months before the new end", day(again))
		}
	})

	// Story: lohn-und-befristung: Verlängern ohne späteres Ende
	t.Run("Verlängern ohne späteres Ende", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		for _, earlier := range []time.Time{c.end.AddDate(0, 0, -1), c.end} {
			res := c.decide(t, office, due, map[string]any{"decision": "verlaengern", "newContractEnd": day(earlier)}, http.StatusUnprocessableEntity)
			if res.object(t)["message"] != "Die Verlängerung muss nach dem bisherigen Vertragsende liegen" {
				t.Errorf("message = %v", res.object(t)["message"])
			}
		}
		if !c.hasQuestion(t, office, due) {
			t.Error("the question closed although the extension was refused")
		}
		employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+c.id, nil).object(t)
		if !isDay(employee["contractEnd"], c.end) {
			t.Errorf("contractEnd = %v, want it unchanged at %s", employee["contractEnd"], day(c.end))
		}
	})

	// Story: lohn-und-befristung: Auslaufen lassen
	t.Run("Auslaufen lassen", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		client := createStoryClient(t, office, newStoryClient())
		serviceID := office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t)[0]["id"].(string)
		series := office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", map[string]any{
			"clientId": client["id"], "employeeId": c.id, "serviceTypeId": serviceID, "weekday": isoWeekday(localToday()),
			"startTime": "09:00", "endTime": "10:00", "validFrom": day(localToday()), "active": true, "notes": e2ePrefix,
		}).object(t)["id"].(string)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+series, nil)
			for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+client["id"].(string), nil).items(t) {
				if v["status"] == "planned" || v["status"] == "in_progress" {
					office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
		})

		res := c.decide(t, office, due, map[string]any{"decision": "auslaufen"}, http.StatusOK).object(t)
		employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+c.id, nil).object(t)
		if !isDay(employee["exitDate"], c.end) {
			t.Errorf("exitDate = %v, want the contract end %s", employee["exitDate"], day(c.end))
		}
		if planning, _ := res["exitPlanning"].(map[string]any); planning == nil || planning["seriesEnded"] != float64(1) {
			t.Errorf("exitPlanning = %v, want the series ended like at an exit by hand", res["exitPlanning"])
		}
		for _, a := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments?employeeId="+c.id, nil).items(t) {
			if a["id"] == series && a["validTo"] != day(c.end) {
				t.Errorf("series validTo = %v, want %s", a["validTo"], day(c.end))
			}
		}
		if c.hasQuestion(t, office, due) {
			t.Error("the question is still open after the decision")
		}
	})

	// Story: lohn-und-befristung: Entscheiden ohne Recht
	t.Run("Entscheiden ohne Recht", func(t *testing.T) {
		c := newContractCase(t, office)
		due := noonOn(c.due)
		res := nicole.send(t, "POST", "/api/v1/employees/"+c.id+"/contract-decision", map[string]any{"decision": "uebernehmen"},
			map[string]string{"X-Test-Now": due})
		if res.status != http.StatusForbidden {
			t.Fatalf("team lead POST contract-decision: status %d, want 403: %s", res.status, res.body)
		}
		if !c.hasQuestion(t, office, due) {
			t.Error("the question closed although the team lead may not decide")
		}
		employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+c.id, nil).object(t)
		if !isDay(employee["contractEnd"], c.end) {
			t.Errorf("contractEnd = %v, want it unchanged at %s", employee["contractEnd"], day(c.end))
		}
	})

	t.Run("Entscheiden ohne offene Frage", func(t *testing.T) {
		c := newContractCase(t, office)
		c.decide(t, office, noonOn(c.due.AddDate(0, 0, -1)), map[string]any{"decision": "uebernehmen"}, http.StatusConflict)
	})
}

// contractCase is an E2E employee with a fixed term whose question falls due on due.
type contractCase struct {
	id, name string
	end, due time.Time
}

// contractEndAhead is the last day of the month six months from now: far
// enough ahead for the employee's start date, and a month end for the clamp
// of four calendar months.
func contractEndAhead() time.Time {
	now := localToday()
	return monthEnd(now.Year(), now.Month()+6)
}

func newContractCase(t *testing.T, office *session) contractCase {
	t.Helper()
	return newContractCaseExit(t, office, nil)
}

func newContractCaseExit(t *testing.T, office *session, exit *time.Time) contractCase {
	t.Helper()
	id, employee := createStoryEmployee(t, office)
	end := contractEndAhead()
	employee["contractEnd"] = day(end)
	if exit != nil {
		employee["exitDate"] = day(*exit)
	}
	office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	return contractCase{
		id: id, name: fmt.Sprintf("%s %s", employee["firstName"], employee["lastName"]),
		end: end, due: fourMonthsBefore(end),
	}
}

// monthEnd is the last day of the month; month may exceed 12.
func monthEnd(year int, month time.Month) time.Time {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local)
}

// fourMonthsBefore is the day the question falls due: the contract end minus
// four calendar months, on the last valid day of a shorter month, as Postgres
// computes date - interval '4 months'.
func fourMonthsBefore(end time.Time) time.Time {
	first := time.Date(end.Year(), end.Month()-4, 1, 0, 0, 0, 0, time.Local)
	return time.Date(first.Year(), first.Month(), min(end.Day(), monthEnd(first.Year(), first.Month()).Day()), 0, 0, 0, 0, time.Local)
}

// noonOn is the time of the X-Test-Now header for a day.
func noonOn(d time.Time) string {
	return time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.Local).Format(time.RFC3339)
}

// hasQuestion reports whether the employee stands under "Befristungen entscheiden" for s at the time at.
func (c contractCase) hasQuestion(t *testing.T, s *session, at string) bool {
	t.Helper()
	return c.hasQuestionAbout(t, s, at, c.end)
}

// hasQuestionAbout is hasQuestion for the question about the contract end end.
func (c contractCase) hasQuestionAbout(t *testing.T, s *session, at string, end time.Time) bool {
	t.Helper()
	res := s.send(t, "GET", "/api/v1/contract-decisions/open", nil, map[string]string{"X-Test-Now": at})
	if res.status != http.StatusOK {
		t.Fatalf("GET contract-decisions/open: status %d: %s", res.status, res.body)
	}
	for _, q := range res.items(t) {
		if q["employeeId"] == c.id {
			if q["contractEnd"] != day(end) {
				t.Errorf("question of %s names the contract end %v, want %s", c.name, q["contractEnd"], day(end))
			}
			return true
		}
	}
	return false
}

// notices are the notices of s at the time at that name the employee.
func (c contractCase) notices(t *testing.T, s *session, at string) []map[string]any {
	t.Helper()
	all, _ := noticesAt(t, s, at)
	var mine []map[string]any
	for _, n := range all {
		if n["employeeId"] == c.id {
			mine = append(mine, n)
		}
	}
	return mine
}

func (c contractCase) decide(t *testing.T, s *session, at string, body map[string]any, want int) response {
	t.Helper()
	res := s.send(t, "POST", "/api/v1/employees/"+c.id+"/contract-decision", body, map[string]string{"X-Test-Now": at})
	if res.status != want {
		t.Fatalf("POST contract-decision %v: status %d, want %d: %s", body, res.status, want, res.body)
	}
	return res
}

// isDay reports whether an employee's date field (an RFC 3339 timestamp) is the day d.
func isDay(v any, d time.Time) bool {
	return strings.HasPrefix(fmt.Sprint(v), day(d))
}
