package api

import (
	"math"
	"slices"
	"testing"

	"matthias/api/internal/config"
)

// addCompletedVisit inserts a completed visit of the given duration for employee.
func (e *itEnv) addCompletedVisit(t *testing.T, fx tenantFx, employee, start string, minutes int) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5::timestamptz,$5::timestamptz + make_interval(mins => $6),
			$5::timestamptz,$5::timestamptz + make_interval(mins => $6),'completed',3000)
		RETURNING id::text`, fx.ID, fx.ClientID, employee, fx.ServiceID, start, minutes)
}

// utilizationFx is a Team A part-timer with a full month and a Team B
// part-timer who starts in the middle of February 2027.
func (e *itEnv) newUtilizationTenant(t *testing.T) teamScopeFx {
	t.Helper()
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE employees SET start_date='2027-02-15' WHERE id=$1`, fx.teamBEmployee)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-02-02 08:00+01", 52*60)
	e.addCompletedVisit(t, fx.tenantFx, fx.teamBEmployee, "2027-02-16 08:00+01", 50*60)
	return fx
}

func utilizationItems(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	items := map[string]map[string]any{}
	for _, raw := range out["items"].([]any) {
		item := raw.(map[string]any)
		items[item["name"].(string)] = item
	}
	return items
}

func assertNumber(t *testing.T, what string, got any, want float64) {
	t.Helper()
	if v, ok := got.(float64); !ok || math.Abs(v-want) > 0.001 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// Story: auslastungsplanung: Soll-Stunden bei Eintritt im Monat
// Story: auslastungsplanung: Überstunden im Monat
func TestUtilizationProratesTargetHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	items := utilizationItems(t, out)
	full, joined := items["Erika Muster"], items["Bernd Teamb"]

	// 20 h/week x 4.33 for the full month; a start on 15 February leaves 10 of 20 working days.
	assertNumber(t, "full-month target", full["targetHours"], 86.6)
	assertNumber(t, "full-month utilization", full["utilization"], 60.0)
	if full["status"] != "unterausgelastet" {
		t.Errorf("52 h of 86.6 h is %v, want unterausgelastet", full["status"])
	}
	assertNumber(t, "pro-rated target", joined["targetHours"], 43.3)
	assertNumber(t, "pro-rated utilization", joined["utilization"], 115.5)
	if joined["status"] != "ueberausgelastet" {
		t.Errorf("50 h of 43.3 h is %v, want ueberausgelastet", joined["status"])
	}
	assertNumber(t, "variance", joined["variance"], 6.7)
	assertNumber(t, "total target", out["totalTarget"], 129.9)
}

// Story: auslastungsplanung: Feldkraft ruft die Auslastung auf
func TestUtilizationIsClosedToFieldStaffAndClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"field", "client"} {
		e.expect(t, 403, "GET", "/api/v1/utilization", fx.Tokens[role], nil)
	}
	for _, role := range []string{"office", "pdl", "teamlead"} {
		e.expect(t, 200, "GET", "/api/v1/utilization", fx.Tokens[role], nil)
	}
}

func TestTargetHoursFollowTheConfiguredFactorEverywhere(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.TargetHoursFactor = 4.0 })
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=25, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)

	list := e.expect(t, 200, "GET", "/api/v1/employees", fx.Tokens["pdl"], nil)
	assertNumber(t, "employee list target", list["items"].([]any)[0].(map[string]any)["targetHours"], 100)
	detail := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["pdl"], nil)
	assertNumber(t, "employee detail target", detail["targetHours"], 100)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	assertNumber(t, "utilization target", out["items"].([]any)[0].(map[string]any)["targetHours"], 100)
}

// Story: auslastungsplanung: Soll-Stunden für Teilzeit
func TestTotalTargetKeepsTwoDecimals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=25, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	assertNumber(t, "item target", out["items"].([]any)[0].(map[string]any)["targetHours"], 108.25)
	assertNumber(t, "total target", out["totalTarget"], 108.25)
}

// Story: auslastungsplanung: Team filtern
// Story: auslastungsplanung: Filter nach Beschäftigungsart
func TestUtilizationFilters(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	e.exec(t, `UPDATE employees SET location='Neuss' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE employees SET location='Düsseldorf', employment_type='minijob' WHERE id=$1`, fx.teamBEmployee)
	names := func(token, query string) []string {
		out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02"+query, token, nil)
		var got []string
		for _, raw := range out["items"].([]any) {
			got = append(got, raw.(map[string]any)["name"].(string))
		}
		return got
	}
	for _, tc := range []struct {
		name, token, query string
		want               []string
	}{
		{"no filter", "pdl", "", []string{"Erika Muster", "Bernd Teamb"}},
		{"team", "pdl", "&team=Team+B", []string{"Bernd Teamb"}},
		{"employment type", "pdl", "&employmentType=part_time", []string{"Erika Muster"}},
		{"location", "pdl", "&location=D%C3%BCsseldorf", []string{"Bernd Teamb"}},
		{"filters combine", "pdl", "&team=Team+B&employmentType=part_time", nil},
		{"team lead sees every team", "teamlead", "", []string{"Erika Muster", "Bernd Teamb"}},
		{"team lead picks the own team", "teamlead", "&team=Team+A", []string{"Erika Muster"}},
		{"team lead picks another team", "teamlead", "&team=Team+B", []string{"Bernd Teamb"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := names(fx.Tokens[tc.token], tc.query)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("filter options ignore the active filter", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02&team=Team+B", fx.Tokens["pdl"], nil)
		teams := out["teams"].([]any)
		if len(teams) != 2 || teams[0] != "Team A" || teams[1] != "Team B" {
			t.Errorf("teams = %v, want Team A and Team B", teams)
		}
		lead := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["teamlead"], nil)
		if teams := lead["teams"].([]any); len(teams) != 2 || teams[0] != "Team A" || teams[1] != "Team B" {
			t.Errorf("team lead teams = %v, want Team A and Team B", teams)
		}
	})

	t.Run("invalid employment type", func(t *testing.T) {
		e.expect(t, 400, "GET", "/api/v1/utilization?employmentType=bogus", fx.Tokens["pdl"], nil)
	})
}

// Story: auslastungsplanung: Drilldown
func TestUtilizationDrilldown(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status) VALUES
		($1,$2,'vacation','2027-01-28','2027-02-02',2,'approved'),
		($1,$2,'sick','2027-02-10','2027-02-11',2,'requested'),
		($1,$2,'vacation','2027-02-15','2027-02-15',1,'rejected'),
		($1,$2,'vacation','2027-03-01','2027-03-02',2,'approved')`, fx.ID, fx.EmployeeID)
	// A visit on the last day of the month and one on the first of the next month.
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-02-28 10:00+01", 60)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-03-01 10:00+01", 60)

	out := e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.EmployeeID+"?month=2027-02", fx.Tokens["pdl"], nil)
	if out["name"] != "Erika Muster" {
		t.Errorf("name = %v", out["name"])
	}
	visits := out["visits"].([]any)
	if len(visits) != 2 {
		t.Fatalf("got %d visits, want the two of February: %v", len(visits), visits)
	}
	first := visits[0].(map[string]any)
	if first["clientName"] != "Karl Kunde" || first["serviceName"] != "Einzelbetreuung" {
		t.Errorf("visit labels: %v", first)
	}
	assertNumber(t, "first visit actual hours", first["actualHours"], 52)
	absences := out["absences"].([]any)
	if len(absences) != 2 {
		t.Fatalf("got %d absences, want the approved one overlapping the month start and the request: %v", len(absences), absences)
	}

	t.Run("team lead reads every team", func(t *testing.T) {
		e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.EmployeeID+"?month=2027-02", fx.Tokens["teamlead"], nil)
		if got := e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.teamBEmployee+"?month=2027-02", fx.Tokens["teamlead"], nil)["name"]; got != "Bernd Teamb" {
			t.Errorf("drilldown of Team B shows %v", got)
		}
		e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.teamBEmployee+"?month=2027-02", fx.Tokens["office"], nil)
	})
	t.Run("roles", func(t *testing.T) {
		for _, role := range []string{"field", "client"} {
			e.expect(t, 403, "GET", "/api/v1/utilization/"+fx.EmployeeID, fx.Tokens[role], nil)
		}
	})
	t.Run("other tenant", func(t *testing.T) {
		other := e.newTenant(t)
		e.expect(t, 404, "GET", "/api/v1/utilization/"+fx.EmployeeID+"?month=2027-02", other.Tokens["pdl"], nil)
	})
	t.Run("invalid id", func(t *testing.T) {
		e.expect(t, 400, "GET", "/api/v1/utilization/nope", fx.Tokens["pdl"], nil)
	})
}

// Story: auslastungsplanung: Genehmigter Urlaub mindert das Soll
// Story: auslastungsplanung: Nur genehmigte Abwesenheiten an Arbeitstagen zählen
func TestApprovedVacationAndSickLeaveReduceTheTarget(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	absence := func(typ, status, start, end string) {
		e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,$3,$4,$5,0,$6)`, fx.ID, fx.EmployeeID, typ, start, end, status)
	}
	// Five approved vacation days and one approved sick day count; a pending
	// request, other absences and a sick weekend do not.
	absence("vacation", "approved", "2027-02-08", "2027-02-12")
	absence("sick", "approved", "2027-02-15", "2027-02-15")
	absence("sick", "requested", "2027-02-16", "2027-02-16")
	absence("other", "approved", "2027-02-17", "2027-02-17")
	absence("sick", "approved", "2027-02-20", "2027-02-21")
	pdl := fx.Tokens["pdl"]

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", pdl, nil)
	// 20 h/week x 4.33 x 14 of 20 working days.
	assertNumber(t, "target", utilizationItems(t, out)["Erika Muster"]["targetHours"], 60.62)
	assertNumber(t, "total target", out["totalTarget"], 103.92)

	// 102 actual hours of 60.62 + 43.3 target hours.
	dash := e.expect(t, 200, "GET", "/api/v1/dashboard?month=2027-02", pdl, nil)
	assertNumber(t, "average utilization", dash["averageUtilization"], 98.2)
}
