//go:build e2e

package e2etest

import (
	"net/http"
	"net/url"
	"testing"
)

// TestJourneyTeamuebergreifendeEinsicht is the deploy milestone of the change
// teamuebergreifende-einsicht (task 4.1), walked as one story through the
// public API: Nicole leads Team Nord, reads the schedule, the visits, the
// vacation calendar and the utilization of Team Süd, is refused when she
// changes a series, a substitution or a vacation request there, and goes on
// planning in her own team. The client of Sandra's visit is the first one of
// Matthias' workbook. It carries no "Story:" tag: the scenarios are tagged on
// the finer tests of story_teamuebergreifende_einsicht_test.go.
func TestJourneyTeamuebergreifendeEinsicht(t *testing.T) {
	w := newInsightWorld(t)
	row := sampleRows(t, "kunden-besuchsrhythmus-windows1252.csv")[0]
	client := newStoryClient()
	client["firstName"], client["lastName"] = row["Vorname"], row["Nachname"]
	matthiasClient := createStoryClient(t, w.office, client)
	visit := w.plan(t, matthiasClient["id"].(string), w.sandra, "13:00", "14:00")
	vacation := w.absence(t, w.sandra, "vacation")

	// 1. Nicole reads Team Süd.
	week := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+w.week(), nil).object(t)
	var series map[string]any
	for _, a := range week["assignments"].([]any) {
		if a := a.(map[string]any); a["employeeId"] == w.sandra && a["clientId"] == matthiasClient["id"] {
			series = a
		}
	}
	if series == nil || series["startTime"] != "13:00" {
		t.Fatalf("Nicole's schedule shows no 13:00 series of Sandra for %s %s: %v", row["Vorname"], row["Nachname"], week["assignments"])
	}
	opened := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visit["id"].(string), nil).object(t)
	if opened["employeeId"] != w.sandra {
		t.Fatalf("visit of Team Süd = %v", opened)
	}
	calendar := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t)
	if !idsOfItems(calendar, "id")[vacation["id"].(string)] {
		t.Fatalf("calendar of %s lacks Sandra's vacation", w.month())
	}
	report := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/utilization?month="+w.month()+"&team="+url.QueryEscape(w.sued), nil).object(t)
	if items := report["items"].([]any); len(items) != 1 || items[0].(map[string]any)["name"] != w.sandraName {
		t.Fatalf("utilization of %s: %v, want Sandra only", w.sued, items)
	}

	// 2. She cannot change anything there.
	path := "/api/v1/assignments/" + series["id"].(string)
	if res := w.nicole.send(t, "PUT", path, map[string]any{
		"clientId": series["clientId"], "employeeId": w.sandra, "serviceTypeId": series["serviceTypeId"],
		"weekday": series["weekday"], "startTime": "15:00", "endTime": "16:00",
		"validFrom": series["validFrom"], "validTo": series["validTo"], "active": true,
	}, nil); res.status != http.StatusForbidden {
		t.Fatalf("PUT of Sandra's series by Nicole: status %d, want 403: %s", res.status, res.body)
	}
	if res := w.nicole.send(t, "POST", "/api/v1/visits/"+visit["id"].(string)+"/substitute",
		map[string]any{"employeeId": w.nicoleEmployee}, nil); res.status != http.StatusForbidden {
		t.Fatalf("substitution of Sandra's visit by Nicole: status %d, want 403: %s", res.status, res.body)
	}
	if res := w.nicole.send(t, "POST", "/api/v1/absences/"+vacation["id"].(string)+"/approve", map[string]any{}, nil); res.status != http.StatusForbidden {
		t.Fatalf("approval of Sandra's vacation by Nicole: status %d, want 403: %s", res.status, res.body)
	}
	got := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visit["id"].(string), nil).object(t)
	if got["employeeId"] != w.sandra || got["status"] != "planned" {
		t.Fatalf("Sandra's visit after Nicole's attempts: %v", got)
	}

	// 3. She plans on in her own team.
	own := w.nicole.send(t, "POST", "/api/v1/assignments", map[string]any{
		"clientId": w.ownClient["id"], "employeeId": w.nicoleEmployee, "serviceTypeId": w.serviceID,
		"weekday": isoWeekday(w.day), "startTime": "16:00", "endTime": "17:00",
		"validFrom": day(w.day), "validTo": day(w.day), "active": true, "notes": e2ePrefix,
	}, nil)
	if own.status != http.StatusCreated {
		t.Fatalf("Nicole plans in Team Nord: status %d: %s", own.status, own.body)
	}
	t.Cleanup(func() {
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+own.object(t)["id"].(string), nil)
	})
}
