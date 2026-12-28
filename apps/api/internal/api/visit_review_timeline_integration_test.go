package api

import (
	"testing"
	"time"
)

// Spec: tagespruefung-zeitstrahl. The day review names each visit's carer, the
// kilometres driven to it and, per carer, the work day of the date.
// Story: tagespruefung-zeitstrahl: Tabelle zu Petras Tag
func TestVisitReviewCarriesKilometresAndWorkDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	day := time.Date(2027, 1, 12, 0, 0, 0, 0, time.Local)
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }

	withTrips := e.addVisit(t, fx.tenantFx, fx.ClientID, "completed", at(9, 0), 60)
	noTrip := e.addVisit(t, fx.tenantFx, fx.ClientID, "completed", at(11, 0), 90)
	foreign := e.addVisit(t, fx.tenantFx, fx.ClientID, "completed", at(10, 0), 60)
	e.exec(t, `UPDATE visits SET employee_id=$1 WHERE id=$2`, fx.teamBEmployee, foreign)
	for _, km := range []float64{2.1, 2.1} {
		e.exec(t, `INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date, distance_km, amount_cents)
			VALUES ($1,$2,$3,$4,$5,$6)`, fx.ID, fx.EmployeeID, withTrips, day.Format(dayLayout), km, int(km*30))
	}
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date, distance_km, amount_cents)
		VALUES ($1,$2,$3,$4,9.9,297)`, fx.ID, fx.teamBEmployee, foreign, day.Format(dayLayout))
	e.exec(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place, backfilled) VALUES ($1,$2,$3,$4,'home',true)`,
		fx.ID, fx.EmployeeID, at(8, 40), at(13, 30))
	e.exec(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place) VALUES ($1,$2,$3,$4,'home')`,
		fx.ID, fx.teamBEmployee, at(8, 0), at(12, 0))
	e.exec(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place) VALUES ($1,$2,$3,$4,'home')`,
		fx.ID, fx.EmployeeID, day.AddDate(0, 0, -1).Add(8*time.Hour), day.AddDate(0, 0, -1).Add(12*time.Hour))

	out := e.expect(t, 200, "GET", "/api/v1/visit-review?date=2027-01-12", fx.Tokens["teamlead"], nil)
	items := map[string]map[string]any{}
	for _, raw := range out["items"].([]any) {
		item := raw.(map[string]any)
		items[item["id"].(string)] = item
	}
	if len(items) != 2 || items[foreign] != nil {
		t.Fatalf("items %v, want the two visits of Team A and none of Team B", items)
	}
	if got := items[withTrips]; got["employeeId"] != fx.EmployeeID || got["km"] != 4.2 {
		t.Fatalf("visit with two trips = %v, want employeeId %s and 4.2 km", got, fx.EmployeeID)
	}
	if got, ok := items[noTrip]["km"]; !ok || got != nil {
		t.Fatalf("visit without a trip has km %v (present %v), want null", got, ok)
	}

	days, _ := out["workDays"].([]any)
	if len(days) != 1 {
		t.Fatalf("workDays = %v, want only the work day of Team A on that date", days)
	}
	got := days[0].(map[string]any)
	started, _ := time.Parse(time.RFC3339, got["startedAt"].(string))
	ended, _ := time.Parse(time.RFC3339, got["endedAt"].(string))
	if got["employeeName"] != "Erika Muster" {
		t.Fatalf("work day names %v, want Erika Muster", got["employeeName"])
	}
	if got["employeeId"] != fx.EmployeeID || !started.Equal(at(8, 40)) || !ended.Equal(at(13, 30)) {
		t.Fatalf("work day = %v, want %s 08:40–13:30", got, fx.EmployeeID)
	}

	if id, _ := got["id"].(string); !mustUUID(id) || got["startOrt"] != "home" || got["backfilled"] != true || got["corrected"] != false {
		t.Fatalf("work day = %v, want its id, the start from home and the mark backfilled", got)
	}

	all := e.expect(t, 200, "GET", "/api/v1/visit-review?date=2027-01-12", fx.Tokens["office"], nil)
	if n := len(all["workDays"].([]any)); n != 2 {
		t.Fatalf("office sees %d work days, want both teams'", n)
	}
	if n := len(all["items"].([]any)); n != 3 {
		t.Fatalf("office sees %d items, want 3", n)
	}
}

// A running work day has no end yet.
// Story: tagespruefung-zeitstrahl: Ohne erfassten Arbeitstag
func TestVisitReviewKeepsAnOpenWorkDayOpen(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	day := time.Date(2027, 1, 12, 0, 0, 0, 0, time.Local)
	e.addVisit(t, fx, fx.ClientID, "completed", day.Add(9*time.Hour), 60)
	e.exec(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, start_place) VALUES ($1,$2,$3,'office')`,
		fx.ID, fx.EmployeeID, day.Add(8*time.Hour))

	out := e.expect(t, 200, "GET", "/api/v1/visit-review?date=2027-01-12", fx.Tokens["teamlead"], nil)
	days, _ := out["workDays"].([]any)
	if len(days) != 1 || days[0].(map[string]any)["endedAt"] != nil {
		t.Fatalf("workDays = %v, want one with endedAt null", days)
	}
	empty := e.expect(t, 200, "GET", "/api/v1/visit-review?date=2027-01-13", fx.Tokens["teamlead"], nil)
	if days, ok := empty["workDays"].([]any); !ok || len(days) != 0 {
		t.Fatalf("workDays of an empty day = %v, want []", empty["workDays"])
	}
}

// Both rows of a double-staffed visit share a key the app pairs them by.
// Story: tagespruefung-zeitstrahl: Doppelbesetzung im Zeitstrahl
func TestVisitReviewNamesTheStaffingPair(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	day := time.Date(2027, 1, 12, 10, 0, 0, 0, time.Local)
	e.addPair(t, fx, fx.ClientID, day, 120)
	single := e.addVisit(t, fx, fx.ClientID, "completed", day.Add(3*time.Hour), 60)

	out := e.expect(t, 200, "GET", "/api/v1/visit-review?date=2027-01-12", fx.Tokens["office"], nil)
	keys := map[string]int{}
	for _, raw := range out["items"].([]any) {
		item := raw.(map[string]any)
		key, _ := item["staffingPairKey"].(string)
		if item["id"] == single {
			if key != "" {
				t.Fatalf("single visit has pair key %q", key)
			}
			continue
		}
		keys[key]++
	}
	if len(keys) != 1 || keys[""] != 0 {
		t.Fatalf("pair keys %v, want one key shared by the two rows", keys)
	}
	for _, n := range keys {
		if n != 2 {
			t.Fatalf("pair keys %v, want two rows on the key", keys)
		}
	}
}
