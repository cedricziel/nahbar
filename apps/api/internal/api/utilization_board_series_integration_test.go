package api

import "testing"

// dropCard lays the card of the slot into a cell: one series of the carer on
// weekdays with the given start, as the board does after the confirmation.
func (e *itEnv) dropCard(t *testing.T, fx twoWeeksFx, status int, client, employee string, body map[string]any) map[string]any {
	t.Helper()
	return e.dropCardAs(t, fx, "office", status, client, employee, body)
}

// dropCardAs is dropCard for the login named by role.
func (e *itEnv) dropCardAs(t *testing.T, fx twoWeeksFx, role string, status int, client, employee string, body map[string]any) map[string]any {
	t.Helper()
	slot := e.scalar(t, `SELECT id::text FROM client_care_slots WHERE client_id=$1 ORDER BY position LIMIT 1`, client)
	full := map[string]any{"slotId": slot, "employeeId": employee, "serviceTypeId": fx.ServiceID}
	for key, value := range body {
		full[key] = value
	}
	return e.expect(t, status, "POST", "/api/v1/clients/"+client+"/care-demand/series?board=2027-01-04", fx.Tokens[role], full)
}

// answerBoard is the rows and cards a route answers with when asked for ?board=.
func answerBoard(t *testing.T, out map[string]any) (rows map[string]map[string]any, demand []any) {
	t.Helper()
	board, ok := out["board"].(map[string]any)
	if !ok {
		t.Fatalf("the answer has no board: %v", out)
	}
	rows = map[string]map[string]any{}
	for _, raw := range board["rows"].([]any) {
		row := raw.(map[string]any)
		rows[row["name"].(string)] = row
	}
	return rows, board["demand"].([]any)
}

// Story: auslastungsplanung: Wöchentlich in Woche A und B
func TestDroppingAWeeklyCardPlansBothWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	// Petra: 17 hours in both weeks against 20 weekly hours.
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 1, "08:00", "19:00", 1, "")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 2, "08:00", "10:00", 1, "")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 3, "08:00", "12:00", 1, "")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	before := boardRows(t, fx.board(t, e, boardQuery))["Erika Muster"]
	if before["plusMinus"] != float64(-6) {
		t.Fatalf("Petra starts with %v plus and minus hours, want -6", before["plusMinus"])
	}

	out := e.dropCard(t, fx, 201, helga, fx.EmployeeID, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05"})

	item := out["items"].([]any)[0].(map[string]any)
	if item["weekday"] != float64(2) || item["startTime"] != "10:15" || item["endTime"] != "12:15" || item["intervalWeeks"] != float64(1) || item["validFrom"] != "2027-01-05" {
		t.Errorf("series = %v, want weekly on Tuesday 10:15–12:15 from 2027-01-05", item)
	}
	rows, demand := answerBoard(t, out)
	petra := rows["Erika Muster"]
	if len(rows) != 1 || petra["a"].(map[string]any)["istHours"] != float64(19) || petra["b"].(map[string]any)["istHours"] != float64(19) || petra["plusMinus"] != float64(-2) {
		t.Errorf("rows = %v, want only Petra with Ist 19 and 19 and −2 plus and minus hours", rows)
	}
	if len(demand) != 0 {
		t.Errorf("demand = %v, want the card gone", demand)
	}
}

// Story: auslastungsplanung: 14-tägig in der gewählten Woche
func TestDroppingAFortnightlyCardPlansTheChosenWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	otto := e.boardClient(t, fx.tenantFx, "Otto", "Brandt")
	e.boardSlot(t, fx.tenantFx, otto, "Einsatz 1", "fortnightly", 180, "", "")

	out := e.dropCard(t, fx, 201, otto, fx.sandra, map[string]any{
		"weekdays": []int{4}, "startTime": "08:00", "validFrom": "2027-01-04", "anchorWeek": "2027-01-11"})

	item := out["items"].([]any)[0].(map[string]any)
	if item["intervalWeeks"] != float64(2) || item["anchorWeek"] != "2027-01-11" || item["endTime"] != "11:00" {
		t.Errorf("series = %v, want every 14 days from the week of 2027-01-11, 08:00–11:00", item)
	}
	rows, demand := answerBoard(t, out)
	sandra := rows["Sandra Sommer"]
	if sandra["a"].(map[string]any)["istHours"] != float64(0) || sandra["b"].(map[string]any)["istHours"] != float64(3) {
		t.Errorf("Sandra = %v, want Ist A 0 and Ist B 3", sandra)
	}
	if len(demand) != 0 {
		t.Errorf("demand = %v, want the card gone", demand)
	}
}

// Story: auslastungsplanung: Wöchentlicher Bedarf nur in einer Woche
func TestDroppingAWeeklyCardForOneWeekLeavesItOpen(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	out := e.dropCard(t, fx, 201, helga, fx.EmployeeID, map[string]any{
		"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05", "intervalWeeks": 2, "anchorWeek": "2027-01-04"})

	item := out["items"].([]any)[0].(map[string]any)
	if item["intervalWeeks"] != float64(2) || item["anchorWeek"] != "2027-01-04" {
		t.Errorf("series = %v, want every 14 days from the week of 2027-01-04", item)
	}
	_, demand := answerBoard(t, out)
	if len(demand) != 1 || demand[0].(map[string]any)["plannedVisitsPerWeek"] != 0.5 || demand[0].(map[string]any)["neededVisitsPerWeek"] != float64(1) {
		t.Errorf("demand = %v, want the card with 0,5 of 1 visits", demand)
	}
}

// The rhythm can only be chosen for a weekly or 14-day demand, and only 1 or 2.
func TestDroppingACardRefusesAnOtherRhythm(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	e.boardSlot(t, fx.tenantFx, meier, "abends", "daily", 30, "", "")
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	e.dropCard(t, fx, 422, meier, fx.EmployeeID, map[string]any{"startTime": "18:00", "validFrom": "2027-01-05", "intervalWeeks": 2})
	e.dropCard(t, fx, 422, helga, fx.EmployeeID, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05", "intervalWeeks": 3})
	e.dropCard(t, fx, 422, helga, fx.EmployeeID, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05", "intervalWeeks": 0})
	if n := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1 AND client_id IN ($2, $3)`, fx.ID, meier, helga); n != "0" {
		t.Errorf("%s series were created, want none", n)
	}
}

// seriesOf counts the series of the client.
func (e *itEnv) seriesOf(t *testing.T, fx twoWeeksFx, client string) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1 AND client_id=$2`, fx.ID, client)
}

// Story: auslastungsplanung: Überschneidung verhindert das Anlegen
func TestDroppingACardOnAnOverlapIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	otto := e.boardClient(t, fx.tenantFx, "Otto", "Brandt")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 3, "08:30", "10:00", 1, "")
	e.boardSlot(t, fx.tenantFx, otto, "morgens", "weekly", 60, "09:00", "")

	out := e.dropCard(t, fx, 409, otto, fx.EmployeeID, map[string]any{"weekdays": []int{3}, "startTime": "09:00", "validFrom": "2027-01-06"})

	if out["error"] != "Erika ist um 09:00 schon eingeplant" {
		t.Errorf("error = %v, want „Erika ist um 09:00 schon eingeplant“", out["error"])
	}
	if n := e.seriesOf(t, fx, otto); n != "0" {
		t.Errorf("%s series were created, want none", n)
	}
}

// Story: auslastungsplanung: Ausgeschlossene Kraft
func TestDroppingACardOnAnExcludedCarerWarns(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.exec(t, `UPDATE clients SET excluded_employee_ids=ARRAY[$2::uuid] WHERE id=$1`, helga, fx.EmployeeID)
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	out := e.dropCard(t, fx, 201, helga, fx.EmployeeID, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05"})

	if got := out["warnings"].([]any); len(got) != 1 || got[0] != "Der Kunde möchte diese Betreuungskraft nicht" {
		t.Errorf("warnings = %v, want „Der Kunde möchte diese Betreuungskraft nicht“", got)
	}
}

// Story: auslastungsplanung: Befristung und Abwesenheit
func TestDroppingACardWarnsOfContractEndAbsenceAndAvailability(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	e.exec(t, `UPDATE employees SET contract_end='2027-03-31', unavailable_weekdays='{5}', max_weekly_hours=10 WHERE id=$1`, fx.sandra)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation','2027-01-11','2027-01-15',5,'approved')`, fx.ID, fx.sandra)

	out := e.dropCard(t, fx, 201, helga, fx.sandra, map[string]any{"weekdays": []int{5}, "startTime": "10:15", "validFrom": "2027-01-08"})

	warnings := map[string]bool{}
	for _, w := range out["warnings"].([]any) {
		warnings[w.(string)] = true
	}
	for _, want := range []string{
		"Die Befristung von Sandra endet am 31.03.2027",
		"Sandra ist vom 11.01. bis 15.01.2027 abwesend",
		"Sandra ist freitags nicht verfügbar",
	} {
		if !warnings[want] {
			t.Errorf("warnings = %v, want „%s“", out["warnings"], want)
		}
	}
}

// Story: auslastungsplanung: Teamleitung plant nur ihr Team
func TestATeamLeadDropsOnlyOnTheirOwnTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	e.dropCardAs(t, fx, "teamlead", 403, helga, fx.melanie, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05"})
	if n := e.seriesOf(t, fx, helga); n != "0" {
		t.Errorf("%s series were created for Team B, want none", n)
	}
	e.dropCardAs(t, fx, "teamlead", 201, helga, fx.EmployeeID, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05"})
}

// Story: auslastungsplanung: Matthias plant alle Teams
func TestTheOfficePlansEveryTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	out := e.dropCardAs(t, fx, "pdl", 201, helga, fx.melanie, map[string]any{"weekdays": []int{2}, "startTime": "10:15", "validFrom": "2027-01-05"})

	if item := out["items"].([]any)[0].(map[string]any); item["employeeId"] != fx.melanie {
		t.Errorf("series = %v, want one with Melanie of Team B", item)
	}
}
