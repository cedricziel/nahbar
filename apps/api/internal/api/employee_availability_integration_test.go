package api

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// melanie is a part-time carer with 10 weekly hours.
func (e *itEnv) melanie(t *testing.T, fx tenantFx) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team, start_date)
		VALUES ($1,'Melanie','Meyer','part_time',10,'Team A','2020-01-01') RETURNING id::text`, fx.ID)
}

func TestNewEmployeeHasNoAvailabilityLimits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	got := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], nil)
	if days, ok := got["unavailableWeekdays"].([]any); !ok || len(days) != 0 {
		t.Errorf("unavailableWeekdays = %v, want an empty list", got["unavailableWeekdays"])
	}
	if got["planningNote"] != "" {
		t.Errorf("planningNote = %v, want empty", got["planningNote"])
	}
	if v, ok := got["maxWeeklyHours"]; !ok || v != nil {
		t.Errorf("maxWeeklyHours = %v (present %v), want null", v, ok)
	}
}

// Matthias saves the availability of Melanie; the change history names him.
// The board's own part of the scenario is asserted with the board
// (TestBoardMarksAbsentAndUnavailableDays).
// Story: auslastungsplanung: Verfügbarkeit erfassen
func TestSavingAvailabilityShowsInTheEmployeeAndTheHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	melanie := e.melanie(t, fx)

	e.expect(t, 200, "PUT", "/api/v1/employees/"+melanie, office, map[string]any{
		"unavailableWeekdays": []int{5}, "planningNote": "ganzer Tag", "maxWeeklyHours": 12})

	got := e.expect(t, 200, "GET", "/api/v1/employees/"+melanie, office, nil)
	if days := got["unavailableWeekdays"]; !reflect.DeepEqual(days, []any{float64(5)}) {
		t.Errorf("unavailableWeekdays = %v, want [5]", days)
	}
	if got["planningNote"] != "ganzer Tag" || got["maxWeeklyHours"] != float64(12) {
		t.Errorf("planningNote %v, maxWeeklyHours %v, want \"ganzer Tag\" and 12", got["planningNote"], got["maxWeeklyHours"])
	}

	history := items(t, e.expect(t, 200, "GET", "/api/v1/changes?entity=employee&entityId="+melanie, office, nil))
	if len(history) == 0 || history[0]["kind"] != "event" {
		t.Fatalf("history = %v, want the saving event first", history)
	}
	event := history[0]
	if event["actorName"] != "office" {
		t.Errorf("history names %v, want the saving user", event["actorName"])
	}
	after, _ := event["after"].(map[string]any)
	if after["maxWeeklyHours"] != float64(12) || after["planningNote"] != "ganzer Tag" ||
		!reflect.DeepEqual(after["unavailableWeekdays"], []any{float64(5)}) {
		t.Errorf("the event records %v, want the saved values", after)
	}
	changes, _ := event["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("changes = %v, want one", event["changes"])
	}
	changed := fmt.Sprint(changes[0].(map[string]any)["changedFields"])
	for _, field := range []string{"unavailable_weekdays", "planning_note", "max_weekly_hours"} {
		if !strings.Contains(changed, field) {
			t.Errorf("changed fields %s lack %s", changed, field)
		}
	}
}

// Story: auslastungsplanung: Höchststunden unter den Wochenstunden
func TestMaximumHoursBelowTheWeeklyHoursAreRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	melanie := e.melanie(t, fx)
	path := "/api/v1/employees/" + melanie
	e.expect(t, 200, "PUT", path, office, map[string]any{"maxWeeklyHours": 12, "planningNote": "ganzer Tag"})

	status, out := e.call(t, "PUT", path, office, map[string]any{"maxWeeklyHours": 8, "planningNote": "nur vormittags"})
	if status != 422 || out["message"] != "Höchststunden dürfen nicht unter den Wochenstunden liegen" {
		t.Fatalf("PUT = %d %v, want 422 with the hint", status, out)
	}
	if fields, _ := out["fields"].(map[string]any); fields["maxWeeklyHours"] == nil {
		t.Errorf("fields = %v, want maxWeeklyHours named", out["fields"])
	}

	got := e.expect(t, 200, "GET", path, office, nil)
	if got["maxWeeklyHours"] != float64(12) || got["planningNote"] != "ganzer Tag" {
		t.Errorf("after the refusal maxWeeklyHours %v, planningNote %v, want 12 and \"ganzer Tag\" unchanged",
			got["maxWeeklyHours"], got["planningNote"])
	}
	// Equal to the weekly hours is allowed; so is no limit at all.
	e.expect(t, 200, "PUT", path, office, map[string]any{"maxWeeklyHours": 10})
	e.expect(t, 200, "PUT", path, office, map[string]any{"maxWeeklyHours": nil})
}

func TestAvailabilityFieldsAreChecked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/employees/" + fx.EmployeeID
	for name, body := range map[string]map[string]any{
		"weekday 0":       {"unavailableWeekdays": []int{0}},
		"weekday 8":       {"unavailableWeekdays": []int{8}},
		"weekday twice":   {"unavailableWeekdays": []int{5, 5}},
		"81 characters":   {"planningNote": strings.Repeat("x", 81)},
		"zero maximum":    {"maxWeeklyHours": 0},
		"negative number": {"maxWeeklyHours": -3},
	} {
		t.Run(name, func(t *testing.T) {
			if status, out := e.call(t, "PUT", path, office, body); status != 422 {
				t.Errorf("PUT %v = %d %v, want 422", body, status, out)
			}
		})
	}
}

func TestOnlyWhoMayEditEmployeesChangesTheAvailability(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/employees/" + fx.EmployeeID
	body := map[string]any{"unavailableWeekdays": []int{5}}
	e.expect(t, 403, "PUT", path, fx.Tokens["field"], body)
}

func TestAvailabilityIsPartOfTheEmployeesDataExport(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{
		"unavailableWeekdays": []int{2}, "planningNote": "kein Dienstag", "maxWeeklyHours": 25})

	rec := e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", fx.Tokens["pdl"])
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.String())
	}
	var master map[string]any
	if err := json.Unmarshal(unzip(t, rec.Body.Bytes())["stammdaten.json"], &master); err != nil {
		t.Fatal(err)
	}
	if days, _ := master["unavailable_weekdays"].([]any); !slices.Equal(days, []any{float64(2)}) ||
		master["planning_note"] != "kein Dienstag" || master["max_weekly_hours"] != float64(25) {
		t.Errorf("the data export lacks the availability: %v", master)
	}
}
