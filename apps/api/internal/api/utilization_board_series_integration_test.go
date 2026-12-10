package api

import "testing"

// dropCard lays the card of the slot into a cell: one series of the carer on
// weekdays with the given start, as the board does after the confirmation.
func (e *itEnv) dropCard(t *testing.T, fx twoWeeksFx, status int, client, employee string, body map[string]any) map[string]any {
	t.Helper()
	slot := e.scalar(t, `SELECT id::text FROM client_care_slots WHERE client_id=$1 ORDER BY position LIMIT 1`, client)
	full := map[string]any{"slotId": slot, "employeeId": employee, "serviceTypeId": fx.ServiceID}
	for key, value := range body {
		full[key] = value
	}
	return e.expect(t, status, "POST", "/api/v1/clients/"+client+"/care-demand/series?board=2027-01-04", fx.Tokens["office"], full)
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
