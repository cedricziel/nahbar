package api

import (
	"fmt"
	"math"
	"testing"
)

// Story: auslastungsplanung: Jahresübersicht
func TestUtilizationSumsTheMonthlyDifferencesOverARange(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-01-12 08:00+01", 10*60)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-03-09 08:00+01", 20*60)

	var target, planned, actual float64
	for month := 1; month <= 6; month++ {
		out := e.expect(t, 200, "GET", fmt.Sprintf("/api/v1/utilization?month=2027-%02d", month), fx.Tokens["pdl"], nil)
		row := utilizationItems(t, out)["Erika Muster"]
		target += row["targetHours"].(float64)
		planned += row["plannedHours"].(float64)
		actual += row["actualHours"].(float64)
	}
	if actual != 82 {
		t.Fatalf("the months add up to %v actual hours, want 82 (52 + 10 + 20)", actual)
	}

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-01&to=2027-06", fx.Tokens["pdl"], nil)
	row := utilizationItems(t, out)["Erika Muster"]
	assertNumber(t, "target over the range", row["targetHours"], target)
	assertNumber(t, "planned over the range", row["plannedHours"], planned)
	assertNumber(t, "actual over the range", row["actualHours"], actual)
	if got, want := row["variance"].(float64), math.Round((actual-target)*10)/10; math.Abs(got-want) > 0.001 {
		t.Errorf("variance over the range = %v, want the sum of the monthly differences %v", got, want)
	}
	if out["month"] != "2027-01" || out["to"] != "2027-06" {
		t.Errorf("range = %v to %v, want 2027-01 to 2027-06", out["month"], out["to"])
	}
}

func TestUtilizationRejectsAnInvalidRange(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	for _, query := range []string{"month=2027-06&to=2027-01", "month=2027-01&to=2030-01", "month=2027-01&to=Juni"} {
		e.expect(t, 400, "GET", "/api/v1/utilization?"+query, fx.Tokens["pdl"], nil)
	}
}
