//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

// The journey of the deploy milestone of the change lohn-zulage-und-einsicht
// (task 4.1), walked as one story through the public API: Matthias enters
// base wage and allowance for Petra, Nicole reads Petra's wage with its
// history but not the wage of an employee of another team, the PDL reads
// both but cannot change them, and Petra sees no wage at all. It carries no
// "Story:" tag: the scenarios are tagged on the finer tests.
func TestJourneyLohnZulageUndEinsicht(t *testing.T) {
	base := baseURL(t)
	matthias := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := login(t, base, envOr("E2E_TEAMLEAD_EMAIL", "team@matthias.de"))
	petra := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
	pdl := login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))

	petraID := petra.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["employeeId"].(string)
	team := petra.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["team"]
	if nicolesTeam := nicole.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["team"]; nicolesTeam != team {
		t.Skipf("Nicole leads %v, Petra works in %v: the demo data changed", nicolesTeam, team)
	}
	otherID, _ := createStoryEmployeeIn(t, matthias, "E2E Anderes Team")

	// Matthias splits Petra's wage into base wage and allowance; a plain wage for the other team.
	// Both entries are removed when the test ends.
	from := day(localToday())
	enter := func(id string, body map[string]any) {
		entry := matthias.must(t, http.StatusCreated, "POST", wagesPath(id), body).object(t)["id"].(string)
		t.Cleanup(func() { matthias.must(t, http.StatusNoContent, "DELETE", wagesPath(id)+"/"+entry, nil) })
	}
	enter(petraID, map[string]any{"validFrom": from, "hourlyCents": 1450, "allowance45bCents": 50})
	enter(otherID, map[string]any{"validFrom": from, "hourlyCents": 1700})

	// Nicole sees Petra's wage with its history, but nothing of the other team.
	wage := nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+petraID, nil).object(t)["currentWage"].(map[string]any)
	if wage["hourlyCents"] != float64(1450) || wage["allowance45bCents"] != float64(50) || wage["totalHourlyCents"] != float64(1500) {
		t.Errorf("Nicole sees %v, want 14,50 € + 0,50 € = 15,00 €", wage)
	}
	if n := len(nicole.must(t, http.StatusOK, "GET", wagesPath(petraID), nil).items(t)); n == 0 {
		t.Errorf("Nicole sees no history of Petra")
	}
	if _, ok := nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+otherID, nil).object(t)["currentWage"]; ok {
		t.Errorf("Nicole sees the wage of an employee of another team")
	}
	nicole.must(t, http.StatusForbidden, "GET", wagesPath(otherID), nil)
	nicole.must(t, http.StatusForbidden, "POST", wagesPath(petraID), map[string]any{"validFrom": from, "hourlyCents": 9900})

	// The PDL reads both and changes none.
	for _, id := range []string{petraID, otherID} {
		if len(pdl.must(t, http.StatusOK, "GET", wagesPath(id), nil).items(t)) == 0 {
			t.Errorf("the PDL sees no wage of %s", id)
		}
		pdl.must(t, http.StatusForbidden, "POST", wagesPath(id), map[string]any{"validFrom": from, "hourlyCents": 9900})
	}

	// Petra sees no wage, not even her own.
	if _, ok := petra.must(t, http.StatusOK, "GET", "/api/v1/employees/"+petraID, nil).object(t)["currentWage"]; ok {
		t.Errorf("Petra sees a wage in her own data")
	}
	petra.must(t, http.StatusForbidden, "GET", wagesPath(petraID), nil)
}
