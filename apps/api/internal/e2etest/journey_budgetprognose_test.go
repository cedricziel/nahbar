//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change budget-prognose (task
// 1.4): Matthias plans Frau Meier weekly until further notice, the plan of the
// next weeks is created, her forecast counts the whole rest of the year and
// names the day the Entlastungsbetrag runs out, and after he shortens the
// series the forecast reaches the end of the year. It carries no "Story:" tag:
// the scenarios are tagged on the finer tests of budget_forecast_integration_test.go.
func TestJourneyBudgetprognose(t *testing.T) {
	journey := t
	now := time.Now().In(time.Local)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.Local)
	if tomorrow.Year() != now.Year() || tomorrow.AddDate(0, 0, 7).Year() != now.Year() {
		t.Skip("less than two weeks are left in the year, the forecast has nothing to extend")
	}
	w := newPlanWorld(t)
	office := w.office
	var visits []time.Time
	for d := tomorrow; d.Year() == now.Year(); d = d.AddDate(0, 0, 7) {
		visits = append(visits, d)
	}
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	payer := office.must(t, http.StatusCreated, "POST", "/api/v1/payers",
		map[string]any{"name": e2ePrefix + " Pflegekasse Prognose", "type": "pflegekasse"}).object(t)["id"].(string)
	t.Cleanup(func() { office.send(t, "DELETE", "/api/v1/payers/"+payer, nil, nil) })
	carer := w.employee(t, "E2E Team")
	body := newStoryClient()
	body["billingMode"], body["payerId"], body["assignmentSigned"] = "assignment", payer, true
	body["startDate"], body["budgetCents"] = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.Local).Format(dateLayout), 100000
	body["assignmentValidFrom"] = body["startDate"]
	client := createStoryClient(t, office, body)
	clientID := client["id"].(string)

	forecast := func(t *testing.T) map[string]any {
		t.Helper()
		account := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID+"/budget-account", nil).object(t)
		f, _ := account["forecast"].(map[string]any)
		if f == nil {
			t.Fatalf("the account has no forecast: %v", account)
		}
		return f
	}

	var seriesID string
	var perVisit int
	step("Matthias plant Frau Meier jede Woche, ohne Ende", func(t *testing.T) {
		series := map[string]any{
			"clientId": clientID, "employeeId": carer, "serviceTypeId": w.serviceID, "weekday": isoWeekday(tomorrow),
			"startTime": "09:00", "endTime": "10:00", "validFrom": day(tomorrow), "validTo": nil, "active": true, "notes": e2ePrefix,
		}
		seriesID = office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", series).object(t)["id"].(string)
		// The series outlives this step: it is removed when the journey ends.
		journey.Cleanup(func() {
			office.send(t, "DELETE", "/api/v1/assignments/"+seriesID, nil, nil)
			for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+clientID, nil).items(t) {
				if v["status"] == "planned" || v["status"] == "in_progress" {
					office.send(t, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"}, nil)
				}
			}
		})
	})

	step("Die Prognose zählt jeden Termin bis 31.12., auch ohne angelegte Einsätze", func(t *testing.T) {
		f := forecast(t)
		planned := int(f["plannedCents"].(float64))
		if planned <= 0 || planned%len(visits) != 0 {
			t.Fatalf("forecast = %v, want %d equal visits", f, len(visits))
		}
		perVisit = planned / len(visits)
		if f["restCents"].(float64) < 0 {
			t.Fatalf("forecast = %v, the budget of 1.000,00 € a month is not used up", f)
		}
	})

	step("Ein knappes Jahresbudget ist am zweiten Termin ausgeschöpft", func(t *testing.T) {
		if len(visits) < 2 {
			t.Skip("fewer than two visits are left")
		}
		// 12 months of the amount just cover one and a half visits.
		monthly := perVisit * 3 / 2 / 12
		body["budgetCents"] = monthly
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+clientID, body)

		f := forecast(t)
		if f["exhaustedOn"] != day(visits[1]) || f["restCents"] != float64(monthly*12-perVisit*len(visits)) {
			t.Fatalf("forecast = %v, want it exhausted on %s", f, day(visits[1]))
		}
		page := office.must(t, http.StatusOK, "GET", "/api/v1/clients", nil).items(t)
		for _, c := range page {
			if c["id"] == clientID {
				if got, _ := c["budget"].(map[string]any)["forecast"].(map[string]any); got["exhaustedOn"] != day(visits[1]) {
					t.Fatalf("budget list forecast = %v, want the same as the account", got)
				}
				return
			}
		}
		t.Fatal("Frau Meier is missing from the client list")
	})

	step("Nach dem Kürzen der Serie reicht das Budget bis Jahresende", func(t *testing.T) {
		end := day(visits[0])
		office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+seriesID, map[string]any{
			"clientId": clientID, "employeeId": carer, "serviceTypeId": w.serviceID, "weekday": isoWeekday(tomorrow),
			"startTime": "09:00", "endTime": "10:00", "validFrom": day(tomorrow), "validTo": end, "active": true, "notes": e2ePrefix,
		})

		f := forecast(t)
		if f["plannedCents"] != float64(perVisit) || f["exhaustedOn"] != nil || f["restCents"].(float64) <= 0 {
			t.Fatalf("forecast = %v, want one visit and a positive rest", f)
		}
	})
}
