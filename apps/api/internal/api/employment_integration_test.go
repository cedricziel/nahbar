package api

import (
	"net/http"
	"testing"
)

func newKraft(e *itEnv, t *testing.T, token string, fields map[string]any) map[string]any {
	t.Helper()
	body := map[string]any{"firstName": "Neu", "lastName": "Kraft", "vacationDays": 30, "active": true, "startDate": "2020-01-01"}
	for k, v := range fields {
		body[k] = v
	}
	return e.expect(t, 201, "POST", "/api/v1/employees", token, body)
}

func utilizationNames(t *testing.T, e *itEnv, token, query string) []string {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02"+query, token, nil)
	var got []string
	for _, raw := range out["items"].([]any) {
		got = append(got, raw.(map[string]any)["name"].(string))
	}
	return got
}

// Story: mitarbeiter-erfassung: Ehrenamtliche Kraft ohne Stunden
func TestHonoraryFlagWithoutHoursSavesAsHonoraryWithNoTarget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	got := newKraft(e, t, fx.Tokens["office"], map[string]any{"honorary": true, "weeklyHours": 0})
	if got["employmentType"] != "honorary" || got["honorary"] != true || got["minijob"] != false {
		t.Fatalf("saved as %v / honorary %v / minijob %v", got["employmentType"], got["honorary"], got["minijob"])
	}
	assertNumber(t, "monthly target", got["targetHours"], 0)
}

// Story: mitarbeiter-erfassung: Teilzeit ergibt sich aus den Stunden
func TestWeeklyHoursDecideBetweenFullTimeAndPartTime(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	part := newKraft(e, t, office, map[string]any{"lastName": "Teil", "weeklyHours": 20})
	full := newKraft(e, t, office, map[string]any{"lastName": "Voll", "weeklyHours": 40})
	if part["employmentType"] != "part_time" || full["employmentType"] != "full_time" {
		t.Fatalf("20 h is %v and 40 h is %v, want part_time and full_time", part["employmentType"], full["employmentType"])
	}
}

// Story: mitarbeiter-erfassung: Minijob
func TestMinijobFlagSavesAsMinijobAndTheUtilizationFilterFindsIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	got := newKraft(e, t, fx.Tokens["office"], map[string]any{"lastName": "Mini", "minijob": true, "weeklyHours": 6})
	if got["employmentType"] != "minijob" {
		t.Fatalf("saved as %v, want minijob", got["employmentType"])
	}
	if names := utilizationNames(t, e, fx.Tokens["pdl"], "&employmentType=minijob"); len(names) != 1 || names[0] != "Neu Mini" {
		t.Errorf("the filter Minijob shows %v, want Neu Mini", names)
	}
}

// Story: mitarbeiter-erfassung: Ehrenamt und Minijob zugleich
func TestHonoraryAndMinijobTogetherAreRefusedAndNothingIsSaved(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	before := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID)
	status, out := e.call(t, "POST", "/api/v1/employees", fx.Tokens["office"], map[string]any{
		"firstName": "Neu", "lastName": "Beides", "honorary": true, "minijob": true, "weeklyHours": 6, "vacationDays": 30, "active": true})
	if status != http.StatusUnprocessableEntity || out["message"] != "Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig" {
		t.Fatalf("answer %d %v, want 422 with the hint", status, out)
	}
	if after := e.scalar(t, `SELECT count(*)::text FROM employees WHERE tenant_id=$1`, fx.ID); after != before {
		t.Errorf("an employee was saved: %s -> %s", before, after)
	}
}

func TestSavingAgainRederivesFromTheNewHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := newKraft(e, t, office, map[string]any{"weeklyHours": 20})["id"].(string)
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"weeklyHours": 40}); got["employmentType"] != "full_time" {
		t.Errorf("40 h after 20 h is %v", got["employmentType"])
	}
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"minijob": true, "weeklyHours": 6}); got["employmentType"] != "minijob" {
		t.Errorf("minijob flag gives %v", got["employmentType"])
	}
	// The legacy field of an old client still sets the flag, and an unrelated edit keeps it.
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"employmentType": "honorary", "weeklyHours": 0}); got["employmentType"] != "honorary" {
		t.Errorf("legacy honorary gives %v", got["employmentType"])
	}
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"team": "Team Z"}); got["employmentType"] != "honorary" {
		t.Errorf("an unrelated edit turned the employee into %v", got["employmentType"])
	}
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"honorary": false, "weeklyHours": 30}); got["employmentType"] != "part_time" {
		t.Errorf("removing the honorary flag gives %v", got["employmentType"])
	}
}

// Story: mitarbeiter-erfassung: Import mit alter Beschäftigungsart
func TestImportWithOldEmploymentTypeIsDerivedFromTheHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	file := "Nachname;Vorname;E-Mail;Wochenstunden;Beschäftigungsart\n" +
		"Voll;Vera;vera@example.test;40;Teilzeit\n" +
		"Ehren;Egon;egon@example.test;0;Ehrenamt\n"
	e.expect(t, http.StatusOK, "POST", "/api/v1/import/employees", fx.Tokens["office"],
		importPayload("mitarbeitende.csv", file, map[string]string{
			"lastName": "Nachname", "firstName": "Vorname", "email": "E-Mail",
			"weeklyHours": "Wochenstunden", "employmentType": "Beschäftigungsart"}, ""))
	for email, want := range map[string]string{"vera@example.test": "full_time", "egon@example.test": "honorary"} {
		if got := e.scalar(t, `SELECT employment_type FROM employees WHERE tenant_id=$1 AND email=$2`, fx.ID, email); got != want {
			t.Errorf("%s imported as %s, want %s", email, got, want)
		}
	}
}

// Story: mitarbeiter-erfassung: Vollzeit ab 39,5 Stunden
func TestAFreshTenantCountsFullTimeFromThirtyNineAndAHalfHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	if got := newKraft(e, t, office, map[string]any{"lastName": "Voll", "weeklyHours": 39.5}); got["employmentType"] != "full_time" {
		t.Errorf("39.5 h is %v, want full_time", got["employmentType"])
	}
	if got := newKraft(e, t, office, map[string]any{"lastName": "Teil", "weeklyHours": 39}); got["employmentType"] != "part_time" {
		t.Errorf("39 h is %v, want part_time", got["employmentType"])
	}
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["fullTimeWeeklyHours"] != 39.5 {
		t.Errorf("the tenant shows %v full-time hours, want 39.5", got["fullTimeWeeklyHours"])
	}
	e.expect(t, 200, "PUT", "/api/v1/tenant/full-time-hours", office, map[string]any{"fullTimeWeeklyHours": 39.5})
}

// Story: mitarbeiter-erfassung: Vollzeit auf 39 Stunden stellen
func TestFullTimeHoursOfThe39HourTenantDecideFullTime(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/tenant/full-time-hours", office, map[string]any{"fullTimeWeeklyHours": 39})
	if got := newKraft(e, t, office, map[string]any{"weeklyHours": 39}); got["employmentType"] != "full_time" {
		t.Errorf("39 h is %v with full time at 39 h", got["employmentType"])
	}
	if got := e.expect(t, 200, "GET", "/api/v1/tenant", office, nil); got["fullTimeWeeklyHours"] != float64(39) {
		t.Errorf("tenant shows %v hours", got["fullTimeWeeklyHours"])
	}
}

func TestExistingEmployeesAreOnlyReclassifiedWhenSaved(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := newKraft(e, t, office, map[string]any{"weeklyHours": 39})["id"].(string)
	e.expect(t, 200, "PUT", "/api/v1/tenant/full-time-hours", office, map[string]any{"fullTimeWeeklyHours": 39})
	if got := e.scalar(t, `SELECT employment_type FROM employees WHERE id=$1`, id); got != "part_time" {
		t.Fatalf("changing the setting reclassified at once: %s", got)
	}
	if got := e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"team": "Team Y"}); got["employmentType"] != "full_time" {
		t.Errorf("next save gives %v", got["employmentType"])
	}
}

// Story: mitarbeiter-erfassung: Unzulässige Vollzeit
func TestFullTimeHoursOutsideTenAndFortyEightAreRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for _, hours := range []float64{60, 9.5, 0} {
		status, out := e.call(t, "PUT", "/api/v1/tenant/full-time-hours", office, map[string]any{"fullTimeWeeklyHours": hours})
		if status != http.StatusUnprocessableEntity || out["message"] != "Vollzeit liegt zwischen 10 und 48 Wochenstunden" {
			t.Errorf("%v h: answer %d %v", hours, status, out)
		}
	}
	if got := e.scalar(t, `SELECT full_time_weekly_hours::text FROM tenants WHERE id=$1`, fx.ID); got != "39.50" {
		t.Errorf("the value changed to %s", got)
	}
	for _, role := range []string{"pdl", "teamlead", "field"} {
		if status, _ := e.call(t, "PUT", "/api/v1/tenant/full-time-hours", fx.Tokens[role], map[string]any{"fullTimeWeeklyHours": 38}); status != http.StatusForbidden {
			t.Errorf("%s may change the full-time hours: %d", role, status)
		}
	}
}

func TestDeriveEmploymentTable(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		name      string
		req       employeeRequest
		fullTime  float64
		want      string
		wantField string
	}{
		{"honorary", employeeRequest{Honorary: &yes}, 40, "honorary", ""},
		{"minijob", employeeRequest{Minijob: &yes, WeeklyHours: 6}, 40, "minijob", ""},
		{"both", employeeRequest{Honorary: &yes, Minijob: &yes}, 40, "", "employment"},
		{"full time at the limit", employeeRequest{WeeklyHours: 40}, 40, "full_time", ""},
		{"just below", employeeRequest{WeeklyHours: 39.99}, 40, "part_time", ""},
		{"39.5 h at the default of 39.5", employeeRequest{WeeklyHours: 39.5}, defaultFullTimeHours, "full_time", ""},
		{"39.4 h at the default of 39.5", employeeRequest{WeeklyHours: 39.4}, defaultFullTimeHours, "part_time", ""},
		{"39 h tenant", employeeRequest{WeeklyHours: 39}, 39, "full_time", ""},
		{"explicit no flags", employeeRequest{Honorary: &no, Minijob: &no, WeeklyHours: 20, EmploymentType: "honorary"}, 40, "part_time", ""},
		{"legacy honorary", employeeRequest{EmploymentType: "honorary"}, 40, "honorary", ""},
		{"legacy minijob", employeeRequest{EmploymentType: "minijob", WeeklyHours: 5}, 40, "minijob", ""},
		{"legacy part time at 45 h", employeeRequest{EmploymentType: "part_time", WeeklyHours: 45}, 40, "full_time", ""},
		{"legacy full time at 20 h", employeeRequest{EmploymentType: "full_time", WeeklyHours: 20}, 40, "part_time", ""},
		{"unknown legacy value stays for validation", employeeRequest{EmploymentType: "freelance"}, 40, "freelance", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			errs := req.deriveEmployment(tc.fullTime)
			if tc.wantField != "" {
				if errs[tc.wantField] == "" {
					t.Fatalf("errors %v lack %s", errs, tc.wantField)
				}
				return
			}
			if len(errs) > 0 || req.EmploymentType != tc.want {
				t.Errorf("got %q with errors %v, want %q", req.EmploymentType, errs, tc.want)
			}
		})
	}
}
