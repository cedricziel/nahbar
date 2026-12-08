package api

import (
	"testing"
	"time"

	"matthias/api/internal/zone"
)

// plannedAt inserts a planned visit of the fixture employee at a local start time and length.
func (e *itEnv) plannedAt(t *testing.T, fx tenantFx, day, clock string, minutes int) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,($5::date + $6::time) AT TIME ZONE $8,
			($5::date + $6::time) AT TIME ZONE $8 + make_interval(mins => $7),'planned',3000) RETURNING id::text`,
		fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, day, clock, minutes, zone.Name())
}

func (e *itEnv) plannedHoursOf(t *testing.T, fx tenantFx, month string) map[string]any {
	t.Helper()
	items := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month="+month, fx.Tokens["pdl"], nil))
	return items["Erika Muster"]
}

// Story: dienstplanung: Einsatz verschieben
func TestRescheduledVisitIsSavedAndUtilizationFollowsTheMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE employees SET start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	visit := e.plannedAt(t, fx, "2027-03-31", "09:00", 60)
	assertNumber(t, "March plan", e.plannedHoursOf(t, fx, "2027-03")["plannedHours"], 1)

	e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/reschedule", office,
		map[string]any{"date": "2027-03-31", "startTime": "10:00", "endTime": "11:00"})
	if got := e.scalar(t, `SELECT to_char(planned_start AT TIME ZONE $2,'HH24:MI')||'-'||to_char(planned_end AT TIME ZONE $2,'HH24:MI') FROM visits WHERE id=$1`,
		visit, zone.Name()); got != "10:00-11:00" {
		t.Fatalf("visit now runs %s, want 10:00-11:00", got)
	}

	// Moving it into the next month, still within its week, takes the hour out of March and counts it in April.
	e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/reschedule", office,
		map[string]any{"date": "2027-04-01", "startTime": "10:00", "endTime": "11:00"})
	assertNumber(t, "March plan after the move", e.plannedHoursOf(t, fx, "2027-03")["plannedHours"], 0)
	assertNumber(t, "April plan after the move", e.plannedHoursOf(t, fx, "2027-04")["plannedHours"], 1)
}

// Story: auslastungsplanung: Einsatzänderung wirkt sofort
func TestLengtheningAVisitChangesThePlanWithoutRecalculation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	visit := e.plannedAt(t, fx, "2027-03-10", "09:00", 60)
	before := e.plannedHoursOf(t, fx, "2027-03")

	e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/reschedule", fx.Tokens["office"],
		map[string]any{"date": "2027-03-10", "startTime": "09:00", "endTime": "12:00"})
	after := e.plannedHoursOf(t, fx, "2027-03")
	assertNumber(t, "planned hours", after["plannedHours"], before["plannedHours"].(float64)+2)
	if after["planPercent"].(float64) <= before["planPercent"].(float64) {
		t.Fatalf("plan percent %v did not rise above %v", after["planPercent"], before["planPercent"])
	}
}

// Story: reporting: Neuer Einsatz
func TestNewVisitRaisesTheDashboardHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	day := time.Now().AddDate(0, 0, 7)
	month := day.Format("2006-01")
	hours := func() float64 {
		return dashboardNumber(t, e.expect(t, 200, "GET", "/api/v1/dashboard?month="+month, pdl, nil), "plannedHours")
	}
	before := hours()
	e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"], assignmentBody(fx, fx.EmployeeID, (int(day.Weekday())+6)%7+1, "09:00", "11:00",
		map[string]any{"validFrom": day.Format("2006-01-02"), "validTo": day.Format("2006-01-02")}))
	if got := hours(); got != before+2 {
		t.Fatalf("planned hours %v after adding a 2 h visit to %v, want %v", got, before, before+2)
	}
}

// Story: reporting: Warnliste anzeigen
func TestBudgetWarningListShowsTheHighestUseFirst(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET start_date=date_trunc('month', CURRENT_DATE) WHERE id=$1`, fx.ClientID)
	// Each client has 1000 EUR accrued this month; 27, 33 and 30 h at 30 EUR are 81, 99 and 90 %.
	hours := map[string]int{fx.ClientID: 27}
	for _, h := range []int{33, 30} {
		c := e.addClient(t, fx)
		e.exec(t, `UPDATE clients SET start_date=date_trunc('month', CURRENT_DATE) WHERE id=$1`, c)
		hours[c] = h
	}
	for id, h := range hours {
		e.addCompletedVisitFor(t, fx, id, time.Now().Format("2006-01-02")+" 06:00+00", h*60)
	}

	items := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)["budgetWarnings"].([]any)
	if len(items) != 3 {
		t.Fatalf("%d warnings, want all three clients: %v", len(items), items)
	}
	last := 101.0
	for _, raw := range items {
		percent := raw.(map[string]any)["percent"].(float64)
		if percent < 80 || percent > last {
			t.Fatalf("warnings %v are not sorted by falling use, all at least 80 %%", items)
		}
		last = percent
	}
	if first := items[0].(map[string]any); first["percent"].(float64) < 95 {
		t.Fatalf("first warning %v, want the client with 99 %% use", first)
	}
}

func (e *itEnv) addCompletedVisitFor(t *testing.T, fx tenantFx, clientID, start string, minutes int) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5::timestamptz,$5::timestamptz + make_interval(mins => $6),
			$5::timestamptz,$5::timestamptz + make_interval(mins => $6),'completed',3000)
		RETURNING id::text`, fx.ID, clientID, fx.EmployeeID, fx.ServiceID, start, minutes)
}
