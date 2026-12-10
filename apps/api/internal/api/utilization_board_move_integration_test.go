package api

import (
	"time"

	"testing"
)

const movedMessage = "Das Datum muss nach dem Beginn der aktiven Serie, innerhalb ihrer Laufzeit und nicht in der Vergangenheit liegen."

func (e *itEnv) split(t *testing.T, fx twoWeeksFx, status int, series string, body map[string]any) map[string]any {
	t.Helper()
	return e.expect(t, status, "POST", "/api/v1/assignments/"+series+"/split?board=2027-01-18", fx.Tokens["office"], body)
}

// Story: auslastungsplanung: Ab einem Datum zu einer anderen Kraft
func TestMovingAnEntryFromADateHandsTheSeriesOver(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	series := e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 2, "08:00", "10:00", 1, "")

	out := e.split(t, fx, 201, series, map[string]any{"from": "2027-01-18", "employeeId": fx.sandra, "weekday": 3})

	if out["employeeId"] != fx.sandra || out["weekday"] != float64(3) || out["validFrom"] != "2027-01-18" || out["startTime"] != "08:00" || out["endTime"] != "10:00" {
		t.Errorf("new series = %v, want Sandra's weekly Wednesday 08:00–10:00 from 2027-01-18", out)
	}
	if got := e.scalar(t, `SELECT to_char(valid_to,'YYYY-MM-DD') FROM assignments WHERE id=$1`, series); got != "2027-01-17" {
		t.Errorf("Petra's series ends %s, want 2027-01-17", got)
	}
	rows, _ := answerBoard(t, out)
	if len(rows) != 2 || rows["Erika Muster"] == nil || rows["Sandra Sommer"] == nil {
		t.Fatalf("answer rows = %v, want the rows of Petra and Sandra only", rows)
	}
	for _, week := range []string{"a", "b"} {
		if got := tour(t, boardDay(t, rows["Sandra Sommer"], week, 3)); !sameStrings(got, []string{"Frau Meier · 2 · 08:00–10:00"}) {
			t.Errorf("Sandra's Wednesday of week %s = %v, want the visit at Frau Meier", week, got)
		}
		if got := tour(t, boardDay(t, rows["Erika Muster"], week, 2)); len(got) != 0 {
			t.Errorf("Petra's Tuesday of week %s = %v, want nothing from 2027-01-18 on", week, got)
		}
	}
	before := boardRows(t, fx.board(t, e, boardQuery))
	for _, week := range []string{"a", "b"} {
		if got := tour(t, boardDay(t, before["Erika Muster"], week, 2)); !sameStrings(got, []string{"Frau Meier · 2 · 08:00–10:00"}) {
			t.Errorf("Petra's Tuesday of week %s before the date = %v, want her visit unchanged", week, got)
		}
		if got := tour(t, boardDay(t, before["Sandra Sommer"], week, 3)); len(got) != 0 {
			t.Errorf("Sandra's Wednesday of week %s before the date = %v, want nothing", week, got)
		}
	}
}

// Story: auslastungsplanung: 14-tägig in die andere Woche
func TestMovingAFortnightlyEntryToTheOtherWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	vogt := e.boardClient(t, fx.tenantFx, "Ilse", "Vogt")
	series := e.boardSeries(t, fx.tenantFx, fx.EmployeeID, vogt, 1, "08:00", "10:00", 2, "2027-01-04")
	before := boardRows(t, fx.board(t, e, "/api/v1/utilization/board?week=2027-01-18"))["Erika Muster"]
	if got := tour(t, boardDay(t, before, "a", 1)); len(got) != 1 {
		t.Fatalf("Monday of week A before = %v, want the 14-day visit there", got)
	}

	out := e.split(t, fx, 201, series, map[string]any{"from": "2027-01-11", "anchorWeek": "2027-01-11"})

	if out["validFrom"] != "2027-01-11" || out["anchorWeek"] != "2027-01-11" || out["intervalWeeks"] != float64(2) {
		t.Errorf("new series = %v, want a 14-day series from 2027-01-11 starting in the week of 2027-01-11", out)
	}
	rows, _ := answerBoard(t, out)
	after := rows["Erika Muster"]
	if got := tour(t, boardDay(t, after, "a", 1)); len(got) != 0 {
		t.Errorf("Monday of week A = %v, want it empty", got)
	}
	if got := tour(t, boardDay(t, after, "b", 1)); !sameStrings(got, []string{"Ilse Vogt · 2 · 08:00–10:00"}) {
		t.Errorf("Monday of week B = %v, want the entry there", got)
	}
	istBefore, istAfter := before["a"].(map[string]any)["istHours"].(float64), after["a"].(map[string]any)["istHours"].(float64)
	bBefore, bAfter := before["b"].(map[string]any)["istHours"].(float64), after["b"].(map[string]any)["istHours"].(float64)
	if istAfter != istBefore-2 || bAfter != bBefore+2 || after["plusMinus"] != before["plusMinus"] {
		t.Errorf("Ist A %v→%v, Ist B %v→%v, plus/minus %v→%v, want 2.0 less in A, 2.0 more in B and the same plus/minus hours",
			istBefore, istAfter, bBefore, bAfter, before["plusMinus"], after["plusMinus"])
	}
	first := boardRows(t, fx.board(t, e, boardQuery))["Erika Muster"]
	if got := tour(t, boardDay(t, first, "a", 1)); !sameStrings(got, []string{"Ilse Vogt · 2 · 08:00–10:00"}) {
		t.Errorf("Monday of week A in the pair before the move = %v, want the visit of 2027-01-04 with Petra", got)
	}
}

// Story: auslastungsplanung: Datum in der Vergangenheit
func TestMovingAnEntryFromThePastIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	series := e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 2, "08:00", "10:00", 1, "")
	yesterday := time.Now().AddDate(0, 0, -1).Format(dayLayout)

	out := e.split(t, fx, 400, series, map[string]any{"from": yesterday, "employeeId": fx.sandra})

	if out["message"] != movedMessage {
		t.Errorf("message = %v, want %q", out["message"], movedMessage)
	}
	if got := e.scalar(t, `SELECT coalesce(to_char(valid_to,'YYYY-MM-DD'), 'offen') FROM assignments WHERE id=$1`, series); got != "offen" {
		t.Errorf("the series ends %s after the refused move, want it unchanged", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, fx.ID); got != "1" {
		t.Errorf("%s series after the refused move, want the one that was there", got)
	}
}

func TestChangingASeriesAnswersWithTheTouchedRows(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	series := e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 2, "08:00", "10:00", 1, "")

	out := e.expect(t, 200, "PUT", "/api/v1/assignments/"+series+"?board=2027-01-04", fx.Tokens["office"], map[string]any{
		"clientId": meier, "employeeId": fx.sandra, "serviceTypeId": fx.ServiceID, "weekday": 3, "startTime": "09:00", "endTime": "11:00",
		"validFrom": "2026-01-05", "active": true, "intervalWeeks": 1,
	})

	rows, _ := answerBoard(t, out)
	if len(rows) != 2 || len(tour(t, boardDay(t, rows["Erika Muster"], "a", 2))) != 0 ||
		!sameStrings(tour(t, boardDay(t, rows["Sandra Sommer"], "a", 3)), []string{"Frau Meier · 2 · 09:00–11:00"}) {
		t.Errorf("rows = %v, want Petra's Tuesday empty and Sandra's Wednesday with the visit", rows)
	}
	plain := e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, fx.Tokens["office"], map[string]any{
		"clientId": meier, "employeeId": fx.sandra, "serviceTypeId": fx.ServiceID, "weekday": 3, "startTime": "09:00", "endTime": "11:00",
		"validFrom": "2026-01-05", "active": true, "intervalWeeks": 1,
	})
	if _, has := plain["board"]; has {
		t.Errorf("answer without ?board= has a board: %v", plain)
	}
}
