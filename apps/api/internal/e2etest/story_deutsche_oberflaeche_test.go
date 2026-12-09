//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesDeutscheOberflaeche(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: deutsche-oberflaeche: Urlaub über dem Resturlaub
	t.Run("Urlaub über dem Resturlaub", func(t *testing.T) {
		run := strings.ToLower(rand.Text()[:8])
		employee := map[string]any{
			"firstName": e2ePrefix, "lastName": "Urlaub " + run, "email": "e2e-urlaub-" + run + "@example.invalid",
			"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 1, "qualifications": []any{},
			"team": e2ePrefix, "location": "Düsseldorf", "startDate": "2020-01-01", "active": true,
		}
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
		t.Cleanup(func() {
			employee["active"] = false
			office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
		})

		// Tuesday to Thursday in July two years ahead: three working days without a holiday.
		start := time.Date(time.Now().Year()+2, time.July, 1, 0, 0, 0, 0, time.UTC)
		for start.Weekday() != time.Tuesday {
			start = start.AddDate(0, 0, 1)
		}
		refused := office.must(t, http.StatusConflict, "POST", "/api/v1/absences", map[string]any{
			"employeeId": id, "type": "vacation", "startDate": day(start), "endDate": day(start.AddDate(0, 0, 2)), "note": e2ePrefix,
		}).object(t)
		if refused["reason"] != "insufficient_balance" || refused["requestedDays"] != float64(3) || refused["availableDays"] != float64(1) {
			t.Fatalf("refusal = %v, want insufficient_balance for 3 requested and 1 available day", refused)
		}
		if want := "Nicht genug Resturlaub: 3 Tage beantragt, 1 Tag verfügbar."; refused["message"] != want {
			t.Fatalf("message = %q, want %q", refused["message"], want)
		}
		if absences := office.must(t, http.StatusOK, "GET", "/api/v1/absences?employeeId="+id, nil).items(t); len(absences) != 0 {
			t.Fatalf("the refused request left absences behind: %v", absences)
		}
	})
}
