//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

func TestStoriesMitarbeiterverwaltungAustritt(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: mitarbeiterverwaltung: Besetzungsauswahl nach dem Austritt
	t.Run("Besetzungsauswahl nach dem Austritt", func(t *testing.T) {
		id, employee := createStoryEmployee(t, office)
		exit := berlinToday().AddDate(0, 0, 10)
		employee["exitDate"] = day(exit)
		office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)

		inWeek := func(weekStart string) bool {
			for _, e := range office.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+weekStart, nil).object(t)["employees"].([]any) {
				if e.(map[string]any)["id"] == id {
					return true
				}
			}
			return false
		}
		exitWeek := mondayOf(exit)
		if !inWeek(day(exitWeek)) {
			t.Error("employee missing in the week of the exit")
		}
		if inWeek(day(exitWeek.AddDate(0, 0, 7))) {
			t.Error("employee still listed in the week after the exit")
		}
	})
}
