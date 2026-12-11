package api

import (
	"testing"
	"time"
)

// An exit ends the series of the leaver on the exit day, also those that start
// later. Such a series has valid_to before valid_from, runs never, and must not
// count in a period: not in the hours of a week, not as the partner of a pair.

// leaveBeforeStart lets the employee leave on exitDay, before the series starts,
// and checks the exit left the series ending before it starts.
func leaveBeforeStart(t *testing.T, e *itEnv, fx tenantFx, employeeID, series, exitDay string) {
	t.Helper()
	e.expect(t, 200, "PUT", "/api/v1/employees/"+employeeID, fx.Tokens["office"], map[string]any{"exitDate": exitDay})
	if bad := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE id=$1 AND valid_to < valid_from`, series); bad != "1" {
		t.Fatalf("series %s must end before it starts after the exit", series)
	}
}

// Story: dienstplanung: Wochenstunden überschritten
func TestWeeklyHoursIgnoreASeriesEndedBeforeItStarts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday := mondayOf(truncateDay(time.Now())).AddDate(0, 0, 14)
	day := func(offset int) string { return monday.AddDate(0, 0, offset).Format(dayLayout) }

	// 20 h contract: the Tuesday series starts after the exit on Wednesday and never runs.
	dead := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 2, "08:00", "18:00", map[string]any{"validFrom": day(3)}))["id"].(string)
	e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 1, "08:00", "18:00", map[string]any{"validFrom": day(0)}))
	leaveBeforeStart(t, e, fx, fx.EmployeeID, dead, day(2))

	// Monday and Wednesday fill the 20 h of the week exactly.
	out := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 3, "08:00", "18:00", map[string]any{"validFrom": day(0), "validTo": day(2)}))
	if w := stringsOf(t, out, "warnings"); len(w) != 0 {
		t.Fatalf("a series that never runs counts in the week: %v", w)
	}
}

// Story: doppelbesetzung: Zweite Kraft fehlt
func TestAPartnerEndedBeforeItStartsLeavesTheSeatOpen(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday := mondayOf(truncateDay(time.Now())).AddDate(0, 0, 14)
	day := func(offset int) string { return monday.AddDate(0, 0, offset).Format(dayLayout) }

	own := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil))["id"].(string)
	leaver := e.addEmployee(t, fx.ID, "Team A")
	partner := e.expect(t, 201, "POST", "/api/v1/assignments/"+own+"/second-employee", office,
		map[string]any{"employeeId": leaver, "validFrom": day(3)})["id"].(string)
	leaveBeforeStart(t, e, fx, leaver, partner, day(2))

	t.Run("the week view shows the seat as open", func(t *testing.T) {
		for _, raw := range e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+day(0), office, nil)["assignments"].([]any) {
			if a := raw.(map[string]any); a["id"] == own {
				if a["partnerMissing"] != true || a["partnerEmployeeId"] != nil {
					t.Fatalf("seat = missing %v, partner %v; want an open seat", a["partnerMissing"], a["partnerEmployeeId"])
				}
				return
			}
		}
		t.Fatal("series missing from its week")
	})

	t.Run("a series that never runs reports no open seat", func(t *testing.T) {
		first, second := e.addEmployee(t, fx.ID, "Team A"), e.addEmployee(t, fx.ID, "Team A")
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, first, 2, "09:00", "10:00",
			map[string]any{"validFrom": day(3), "secondEmployeeId": second}))
		dead := out["assignments"].([]any)[0].(map[string]any)["id"].(string)
		leaveBeforeStart(t, e, fx, first, dead, day(2))
		e.expect(t, 200, "PUT", "/api/v1/employees/"+second, office, map[string]any{"exitDate": day(2)})

		list := e.expect(t, 200, "GET", "/api/v1/assignments?employeeId="+first, office, nil)["items"].([]any)
		if len(list) != 1 || list[0].(map[string]any)["partnerMissing"] != false {
			t.Fatalf("series that never runs = %v, want no open seat", list)
		}
	})

	t.Run("another carer can fill the seat", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		e.expect(t, 201, "POST", "/api/v1/assignments/"+own+"/second-employee", office,
			map[string]any{"employeeId": other, "validFrom": day(3)})
	})
}
