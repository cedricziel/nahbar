package api

import (
	"testing"
	"time"

	"matthias/api/internal/zone"
)

// Story: mitarbeiterverwaltung: Austrittsdatum später verschieben
func TestMovingTheExitDateLaterKeepsEndedSeriesAndClearsSubstituteFlags(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	day := func(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }
	oldExit, newExit := day(10), day(40)
	path := "/api/v1/employees/" + fx.EmployeeID

	series := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, int(time.Now().AddDate(0, 0, 20).Weekday()+6)%7+1, "09:00", "10:00", nil))["id"].(string)
	e.expect(t, 200, "PUT", path, office, map[string]any{"exitDate": oldExit})

	// A visit between the old and the new exit day, and one after both.
	between := e.scalar(t, `SELECT id::text FROM visits WHERE assignment_id=$1 AND planned_start >= ($2::date + 1)::timestamp AT TIME ZONE $4
		AND planned_start < $3::date::timestamp AT TIME ZONE $4 ORDER BY planned_start LIMIT 1`, series, oldExit, newExit, zone.Name())
	needsSubstitute := func(visit string) bool {
		start := e.scalar(t, `SELECT to_char(date_trunc('week', planned_start AT TIME ZONE $2),'YYYY-MM-DD') FROM visits WHERE id=$1`, visit, zone.Name())
		for _, raw := range e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+start, office, nil)["assignments"].([]any) {
			if a := raw.(map[string]any); a["visitId"] == visit {
				return a["needsSubstitute"] == true
			}
		}
		t.Fatalf("visit %s missing from its week", visit)
		return false
	}
	if !needsSubstitute(between) {
		t.Fatal("fixture: the visit after the first exit day should need a substitute")
	}

	e.expect(t, 200, "PUT", path, office, map[string]any{"exitDate": newExit})
	if got := e.scalar(t, `SELECT to_char(valid_to,'YYYY-MM-DD') FROM assignments WHERE id=$1`, series); got != oldExit {
		t.Fatalf("series ends %s, want it to stay ended on the old exit day %s", got, oldExit)
	}
	if needsSubstitute(between) {
		t.Fatal("a visit before the new exit day still needs a substitute")
	}

	e.expect(t, 200, "PUT", path, office, map[string]any{"exitDate": nil})
	if needsSubstitute(between) {
		t.Fatal("a visit still needs a substitute after the exit date was removed")
	}
	if got := e.scalar(t, `SELECT to_char(valid_to,'YYYY-MM-DD') FROM assignments WHERE id=$1`, series); got != oldExit {
		t.Fatalf("series ends %s after removing the exit date, want it to stay ended on %s", got, oldExit)
	}
}

// Story: mitarbeiterverwaltung: Ehrenamt ohne feste Stunden
func TestHonoraryEmployeeHasNoTargetAndInformativeUtilization(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	body := employeeBody()
	body["employmentType"], body["weeklyHours"], body["startDate"] = "honorary", 0, "2020-01-01"
	id := e.expect(t, 201, "POST", "/api/v1/employees", office, body)["id"].(string)
	e.addCompletedVisit(t, fx, id, "2027-02-02 08:00+01", 4*60)

	items := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil))
	honorary := items["Neu Kraft"]
	if honorary == nil {
		t.Fatalf("honorary employee missing from the utilization: %v", items)
	}
	assertNumber(t, "target", honorary["targetHours"], 0)
	assertNumber(t, "actual", honorary["actualHours"], 4)
	if honorary["status"] != "informativ" {
		t.Fatalf("status %v, want informativ instead of a mandatory figure", honorary["status"])
	}
}
