package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// minijobFx is a tenant whose employee has a Minijob at 15,00 € plus 0,50 €
// allowance, and a month ahead of every generated visit.
type minijobFx struct {
	tenantFx
	other string
	month time.Time
	limit int
}

func (e *itEnv) newMinijobFx(t *testing.T) minijobFx {
	t.Helper()
	fx := minijobFx{tenantFx: e.newTenant(t)}
	fx.other = e.addEmployee(t, fx.ID, "Team A")
	fx.month = monthStart(time.Now()).AddDate(0, 3, 0)
	fx.limit, _ = minijobLimitIn(fx.month)
	e.exec(t, `UPDATE employees SET employment_type='minijob', weekly_hours=0 WHERE id=$1`, fx.EmployeeID)
	e.expect(t, 201, "POST", wagesPath(fx.EmployeeID), fx.Tokens["office"],
		map[string]any{"validFrom": "2020-01-01", "hourlyCents": 1500, "allowance45bCents": 50})
	return fx
}

// visitOn plans a visit of the employee on the day of the fixture's month.
func (e *itEnv) visitOn(t *testing.T, fx minijobFx, employee string, day int, duration time.Duration) string {
	t.Helper()
	start := fx.month.AddDate(0, 0, day-1).Add(8 * time.Hour)
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5,$6,'planned',3000) RETURNING id::text`, fx.ID, fx.ClientID, employee, fx.ServiceID, start, start.Add(duration))
}

// fillMinijob plans the employee up to the last quarter hour below the limit.
func (e *itEnv) fillMinijob(t *testing.T, fx minijobFx) {
	t.Helper()
	left := time.Duration(fx.limit*4/1550) * 15 * time.Minute
	for day := 1; left > 0; day++ {
		part := min(left, 8*time.Hour)
		e.visitOn(t, fx, fx.EmployeeID, day, part)
		left -= part
	}
}

func minijobWarnings(t *testing.T, out map[string]any) []string {
	t.Helper()
	var found []string
	for _, w := range stringsOf(t, out, "warnings") {
		if strings.Contains(w, minijobWarningText) {
			found = append(found, w)
		}
	}
	return found
}

// Story: mitarbeiter-erfassung: Warnung beim Planen
func TestAVisitOverTheMinijobLimitWarnsAndIsSaved(t *testing.T) {
	e := newEnv(t)
	fx := e.newMinijobFx(t)
	office := fx.Tokens["office"]
	substitute := func(token string, day int) map[string]any {
		visit := e.visitOn(t, fx, fx.other, day, time.Hour)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", token, map[string]string{"employeeId": fx.EmployeeID})
		if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit); got != fx.EmployeeID {
			t.Errorf("the visit is not saved for the employee")
		}
		return out
	}

	if w := minijobWarnings(t, substitute(office, 20)); len(w) != 0 {
		t.Fatalf("one hour a month warns: %v", w)
	}
	e.fillMinijob(t, fx)

	w := minijobWarnings(t, substitute(office, 21))
	if len(w) != 1 || !strings.HasPrefix(w[0], minijobWarningText+": voraussichtlich ") ||
		!strings.HasSuffix(w[0], " im "+germanMonth(fx.month)+", erlaubt sind "+euroFromCents(fx.limit)) {
		t.Errorf("office gets %v", w)
	}
	if audit := e.scalar(t, `SELECT COALESCE(string_agg(after::text, ' '), '') FROM audit_log WHERE tenant_id=$1 AND action='substitute'`, fx.ID); !strings.Contains(audit, minijobWarningText) || strings.Contains(audit, "voraussichtlich") {
		t.Errorf("the audit log should hold the warning without amounts: %s", audit)
	}

	planner := e.withRole(t, fx.tenantFx, "teamlead", "planung_ohne_lohn", "einsaetze.umplanen:alle", "mitarbeitende.lesen:alle")
	if w := minijobWarnings(t, substitute(planner, 22)); len(w) != 1 || w[0] != minijobWarningText {
		t.Errorf("a planner without wage access gets %v, want only %q", w, minijobWarningText)
	}

	e.exec(t, `UPDATE employees SET employment_type='part_time' WHERE id=$1`, fx.EmployeeID)
	if w := minijobWarnings(t, substitute(office, 23)); len(w) != 0 {
		t.Errorf("part time warns: %v", w)
	}
}

func TestTheMinijobWarningCountsWorkedHoursInsteadOfPlannedOnes(t *testing.T) {
	e := newEnv(t)
	fx := e.newMinijobFx(t)
	e.fillMinijob(t, fx)
	// Everybody left early on the first day, so an hour more still fits.
	e.exec(t, `UPDATE visits SET status='completed', actual_start=planned_start, actual_end=planned_start + interval '2 hours'
		WHERE tenant_id=$1 AND employee_id=$2 AND planned_start < $3`, fx.ID, fx.EmployeeID, fx.month.AddDate(0, 0, 1))
	visit := e.visitOn(t, fx, fx.other, 20, time.Hour)
	out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", fx.Tokens["office"], map[string]string{"employeeId": fx.EmployeeID})
	if w := minijobWarnings(t, out); len(w) != 0 {
		t.Errorf("warnings %v", w)
	}
}

func TestASeriesOverTheMinijobLimitWarnsWithoutCountingItselfTwice(t *testing.T) {
	e := newEnv(t)
	fx := e.newMinijobFx(t)
	office := fx.Tokens["office"]
	// Eight hours on one weekday stay below the limit even with five of them.
	monday := assignmentBody(fx.tenantFx, fx.EmployeeID, 1, "08:00", "16:00", nil)
	first := e.expect(t, 201, "POST", "/api/v1/assignments", office, monday)
	path := "/api/v1/assignments/" + fmt.Sprint(first["id"])
	quiet := map[string]map[string]any{
		"create": first,
		"edit":   e.expect(t, 200, "PUT", path, office, monday),
	}
	quiet["split"] = e.expect(t, 201, "POST", path+"/split", office, map[string]any{"from": fx.month.AddDate(0, 0, 9).Format(dayLayout)})
	for step, out := range quiet {
		if w := minijobWarnings(t, out); len(w) != 0 {
			t.Errorf("%s warns: %v", step, w)
		}
	}

	out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx.tenantFx, fx.EmployeeID, 2, "08:00", "11:00", nil))
	if w := minijobWarnings(t, out); len(w) != 1 {
		t.Errorf("a second series over the limit gives %v", w)
	}
}

func TestMinijobLimitByMonth(t *testing.T) {
	for month, want := range map[string]int{"2025-12-01": 55600, "2026-01-01": 60300, "2026-12-01": 60300, "2027-01-01": 63300, "2028-05-01": 63300} {
		day, _ := time.ParseInLocation(dayLayout, month, time.Local)
		if got, ok := minijobLimitIn(day); !ok || got != want {
			t.Errorf("limit in %s = %d, want %d", month, got, want)
		}
	}
	if _, ok := minijobLimitIn(time.Date(2024, 12, 1, 0, 0, 0, 0, time.Local)); ok {
		t.Error("a month before the first known limit has one")
	}
}
