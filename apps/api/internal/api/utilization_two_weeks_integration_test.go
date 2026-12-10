package api

import (
	"net/url"
	"testing"
	"time"
)

// Week A of the stories below is KW 1 of 2027 (Monday 4 January), week B is
// KW 2 (Monday 11 January).
const twoWeeksQuery = "/api/v1/utilization/two-weeks?week=2027-01-04"

// twoWeeksFx is a tenant whose carers have planned visits in the pair KW 1/KW 2.
type twoWeeksFx struct {
	teamScopeFx
	sandra, melanie string
}

func at(day string, hour int) time.Time {
	d, err := time.ParseInLocation(dayLayout, day, time.Local)
	if err != nil {
		panic(err)
	}
	return d.Add(time.Duration(hour) * time.Hour)
}

// newTwoWeeksTenant has Erika Muster (Team A, 20 h/week), Sandra Sommer (Team A)
// and Melanie Meyer (Team B), all employed since 2020, and no visits yet.
func (e *itEnv) newTwoWeeksTenant(t *testing.T) twoWeeksFx {
	t.Helper()
	fx := twoWeeksFx{teamScopeFx: e.newTeamScopeTenant(t)}
	e.exec(t, `DELETE FROM visits WHERE tenant_id=$1`, fx.ID)
	named := func(first, last, team string) string {
		return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team, start_date)
			VALUES ($1,$2,$3,'part_time',20,$4,'2020-01-01') RETURNING id::text`, fx.ID, first, last, team)
	}
	fx.sandra = named("Sandra", "Sommer", "Team A")
	fx.melanie = named("Melanie", "Meyer", "Team B")
	e.exec(t, `UPDATE employees SET start_date='2020-01-01' WHERE tenant_id=$1`, fx.ID)
	return fx
}

// plan inserts a planned visit of the given hours for employee on day.
func (e *itEnv) plan(t *testing.T, fx twoWeeksFx, employee, day string, hours int) {
	t.Helper()
	e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + make_interval(hours => $6),'planned',3000)`,
		fx.ID, fx.ClientID, employee, fx.ServiceID, at(day, 9), hours)
}

func (fx twoWeeksFx) twoWeeks(t *testing.T, e *itEnv, query string) map[string]any {
	t.Helper()
	return e.expect(t, 200, "GET", query, fx.Tokens["office"], nil)
}

func twoWeekItems(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	return utilizationItems(t, out)
}

func weekHours(t *testing.T, item map[string]any, week string) (target, planned, actual float64) {
	t.Helper()
	w, ok := item[week].(map[string]any)
	if !ok {
		t.Fatalf("item has no %q: %v", week, item)
	}
	return w["targetHours"].(float64), w["plannedHours"].(float64), w["actualHours"].(float64)
}

func assertWeek(t *testing.T, item map[string]any, week string, target, planned, actual float64) {
	t.Helper()
	gotTarget, gotPlanned, gotActual := weekHours(t, item, week)
	assertNumber(t, week+" target", gotTarget, target)
	assertNumber(t, week+" planned", gotPlanned, planned)
	assertNumber(t, week+" actual", gotActual, actual)
}

// Story: zwei-wochen-planer: Wöchentliche und 14-tägige Serie
func TestTwoWeeksShowsWeeklyAndFortnightlySeries(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	// A weekly Monday series of 4 hours and a fortnightly Tuesday series of 3 hours that starts in week A.
	e.plan(t, fx, fx.EmployeeID, "2027-01-04", 4)
	e.plan(t, fx, fx.EmployeeID, "2027-01-11", 4)
	e.plan(t, fx, fx.EmployeeID, "2027-01-05", 3)

	out := fx.twoWeeks(t, e, twoWeeksQuery)
	petra := twoWeekItems(t, out)["Erika Muster"]
	assertWeek(t, petra, "a", 20, 7, 0)
	assertWeek(t, petra, "b", 20, 4, 0)
	week := out["weekA"].(map[string]any)
	if week["start"] != "2027-01-04" || week["isoWeek"] != float64(1) {
		t.Errorf("weekA = %v, want KW 1 from 2027-01-04", week)
	}
}

// Story: zwei-wochen-planer: Gerade Woche gewählt
func TestTwoWeeksFromAnEvenWeekShowsItAsWeekB(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)

	out := fx.twoWeeks(t, e, "/api/v1/utilization/two-weeks?week=2027-01-13")
	a, b := out["weekA"].(map[string]any), out["weekB"].(map[string]any)
	if a["start"] != "2027-01-04" || a["isoWeek"] != float64(1) || b["start"] != "2027-01-11" || b["isoWeek"] != float64(2) {
		t.Errorf("weeks = %v and %v, want KW 1 from 2027-01-04 and KW 2 from 2027-01-11", a, b)
	}
}

func TestTwoWeeksRejectsAnInvalidWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.expect(t, 400, "GET", "/api/v1/utilization/two-weeks?week=morgen", fx.Tokens["office"], nil)
	e.expect(t, 400, "GET", twoWeeksQuery+"&employmentType=freelance", fx.Tokens["office"], nil)
}

// Story: zwei-wochen-planer: Urlaub mindert das Soll einer Woche
func TestTwoWeeksVacationReducesTheTargetOfOneWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation','2027-01-11','2027-01-15',5,'approved')`, fx.ID, fx.EmployeeID)

	petra := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Erika Muster"]
	assertWeek(t, petra, "a", 20, 0, 0)
	assertWeek(t, petra, "b", 0, 0, 0)
}

// Story: zwei-wochen-planer: Erbrachte Stunden
func TestTwoWeeksCountsCompletedVisitsAsWorked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-01-04 09:00+01", 4*60)
	e.plan(t, fx, fx.EmployeeID, "2027-01-05", 3)
	e.plan(t, fx, fx.EmployeeID, "2027-01-11", 4)

	petra := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Erika Muster"]
	assertWeek(t, petra, "a", 20, 7, 4)
	assertWeek(t, petra, "b", 20, 4, 0)
}

func TestTwoWeeksLeavesOutCancelledVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.plan(t, fx, fx.EmployeeID, "2027-01-04", 4)
	e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '5 hours','cancelled',3000)`,
		fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, at("2027-01-05", 9))

	assertWeek(t, twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Erika Muster"], "a", 20, 4, 0)
}

// Story: zwei-wochen-planer: Betreuungskraft ohne Zugriff
func TestTwoWeeksIsClosedToFieldStaffAndClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	for _, role := range []string{"field", "client"} {
		e.expect(t, 403, "GET", twoWeeksQuery, fx.Tokens[role], nil)
	}
	for _, role := range []string{"office", "pdl", "teamlead"} {
		e.expect(t, 200, "GET", twoWeeksQuery, fx.Tokens[role], nil)
	}
}

// Story: zwei-wochen-planer: Ungleich verteilt
func TestTwoWeeksFlagsAnUnevenDistribution(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.plan(t, fx, fx.EmployeeID, "2027-01-04", 4)
	e.plan(t, fx, fx.EmployeeID, "2027-01-05", 3)
	e.plan(t, fx, fx.EmployeeID, "2027-01-11", 4)

	petra := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Erika Muster"]
	assertNumber(t, "difference", petra["plannedDifference"], 3)
	if petra["uneven"] != true {
		t.Errorf("7 h against 4 h: uneven = %v, want true", petra["uneven"])
	}
}

// Story: zwei-wochen-planer: Gleichmäßig verteilt
func TestTwoWeeksAcceptsAnEvenDistribution(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	// Two fortnightly series of 3 hours, one starting in week A and one in week B.
	e.plan(t, fx, fx.sandra, "2027-01-05", 3)
	e.plan(t, fx, fx.sandra, "2027-01-12", 3)

	sandra := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Sandra Sommer"]
	assertWeek(t, sandra, "a", 20, 3, 0)
	assertWeek(t, sandra, "b", 20, 3, 0)
	assertNumber(t, "difference", sandra["plannedDifference"], 0)
	if sandra["uneven"] != false {
		t.Errorf("3 h against 3 h: uneven = %v, want false", sandra["uneven"])
	}
}

// Story: zwei-wochen-planer: Grenze von 2 Stunden
func TestTwoWeeksTreatsTwoHoursAsStillEven(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.plan(t, fx, fx.melanie, "2027-01-04", 10)
	e.plan(t, fx, fx.melanie, "2027-01-11", 8)
	e.plan(t, fx, fx.sandra, "2027-01-05", 8)
	e.plan(t, fx, fx.sandra, "2027-01-12", 10)

	items := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))
	assertNumber(t, "difference", items["Melanie Meyer"]["plannedDifference"], 2)
	if items["Melanie Meyer"]["uneven"] != false {
		t.Errorf("10 h against 8 h: uneven = %v, want false", items["Melanie Meyer"]["uneven"])
	}
	assertNumber(t, "negative difference", items["Sandra Sommer"]["plannedDifference"], -2)
	if items["Sandra Sommer"]["uneven"] != false {
		t.Errorf("8 h against 10 h: uneven = %v, want false", items["Sandra Sommer"]["uneven"])
	}
}

// Story: zwei-wochen-planer: Summenzeile über den Filter
func TestTwoWeeksTotalsFollowTheFilter(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.plan(t, fx, fx.EmployeeID, "2027-01-04", 7)
	e.plan(t, fx, fx.EmployeeID, "2027-01-11", 4)
	e.plan(t, fx, fx.sandra, "2027-01-05", 3)
	e.plan(t, fx, fx.sandra, "2027-01-12", 3)
	e.plan(t, fx, fx.melanie, "2027-01-04", 10)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-01-06 09:00+01", 2*60)

	out := fx.twoWeeks(t, e, twoWeeksQuery+"&team="+url.QueryEscape("Team A"))
	items := twoWeekItems(t, out)
	if len(items) != 2 || items["Melanie Meyer"] != nil {
		t.Fatalf("items = %v, want only the carers of Team A", items)
	}
	totals := out["totals"].(map[string]any)
	assertWeek(t, map[string]any{"a": totals["a"], "b": totals["b"]}, "a", 40, 12, 2)
	assertWeek(t, map[string]any{"a": totals["a"], "b": totals["b"]}, "b", 40, 7, 0)
	assertNumber(t, "uneven carers", totals["uneven"], 1)

	// Without a filter Melanie, who has 10 h against 0 h, counts as well.
	all := fx.twoWeeks(t, e, twoWeeksQuery)
	assertNumber(t, "uneven carers without filter", all["totals"].(map[string]any)["uneven"], 2)
}

// A team lead reads every team, like in the monthly utilization; the app
// only preselects their own team.
func TestTwoWeeksTeamLeadReadsEveryTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	items := twoWeekItems(t, e.expect(t, 200, "GET", twoWeeksQuery, fx.Tokens["teamlead"], nil))
	if items["Melanie Meyer"] == nil || items["Erika Muster"] == nil {
		t.Errorf("a team lead of Team A sees %v, want both teams", items)
	}
	filtered := twoWeekItems(t, e.expect(t, 200, "GET", twoWeeksQuery+"&team=Team+A", fx.Tokens["teamlead"], nil))
	if len(filtered) != 2 || filtered["Melanie Meyer"] != nil {
		t.Errorf("filtered to Team A a team lead sees %v", filtered)
	}
}

func TestTwoWeeksListsLeftCarersOnlyWithVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `UPDATE employees SET exit_date='2026-11-30' WHERE id=$1`, fx.melanie)
	if _, ok := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Melanie Meyer"]; ok {
		t.Error("a carer who left before the pair is listed without visits")
	}
	e.plan(t, fx, fx.melanie, "2027-01-05", 2)
	melanie := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Melanie Meyer"]
	if melanie == nil {
		t.Fatal("a carer who left but has visits in the pair is missing")
	}
	assertWeek(t, melanie, "a", 0, 2, 0)
}

func TestTwoWeeksListsUnpaidVolunteersOnlyWithVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `UPDATE employees SET employment_type='honorary', weekly_hours=0 WHERE id=$1`, fx.melanie)
	if _, ok := twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Melanie Meyer"]; ok {
		t.Error("a volunteer without weekly hours is listed without visits")
	}
	e.plan(t, fx, fx.melanie, "2027-01-12", 2)
	assertWeek(t, twoWeekItems(t, fx.twoWeeks(t, e, twoWeeksQuery))["Melanie Meyer"], "b", 0, 2, 0)
}
