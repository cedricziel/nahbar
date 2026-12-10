//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

func boardPath(week time.Time) string { return "/api/v1/utilization/board?week=" + day(week) }

// weeklySlot is an Einsatz that asks for one visit a week of the given length
// within a time window.
func weeklySlot(label string, minutes int, timeFrom, timeTo string) map[string]any {
	return map[string]any{
		"label": label, "visits": 1, "intervalWeeks": 1, "minutes": minutes,
		"timeFrom": timeFrom, "timeTo": timeTo,
	}
}

// boardRowOf is the row of the carer on the board, or nil.
func boardRowOf(board map[string]any, employeeID string) map[string]any {
	rows, _ := board["rows"].([]any)
	for _, raw := range rows {
		if row := raw.(map[string]any); row["employeeId"] == employeeID {
			return row
		}
	}
	return nil
}

// boardCardOf is the open card of the client, or nil.
func boardCardOf(board map[string]any, clientID string) map[string]any {
	cards, _ := board["demand"].([]any)
	for _, raw := range cards {
		if card := raw.(map[string]any); card["clientId"] == clientID {
			return card
		}
	}
	return nil
}

func istOf(t *testing.T, row map[string]any, week string) float64 {
	t.Helper()
	if row == nil {
		t.Fatalf("the row is missing from the answer")
	}
	return row[week].(map[string]any)["istHours"].(float64)
}

// The journey of the deploy milestone of the change auslastungsplanung, walked
// as one story through the public API: Nicole sees the open Einsatz of a client
// as a card on the board, asks which cells fit, checks one, lays the card
// there and sees Ist and Plus/Minus change and the card go; then she moves the
// series to another carer from the second week on. A carer of another team is
// out of her reach, and Petra cannot see the board at all. It carries no
// "Story:" tag: the scenarios are tagged on the finer tests in apps/api.
func TestJourneyAuslastungsplanung(t *testing.T) {
	w := newPlanWorld(t)
	office, nicole, petra := w.office, w.nicole, w.petra
	weekA, weekB, workdays := w.weekPair(t)
	carer := w.employee(t, "Team A")
	other := w.employee(t, "Team A")
	foreign := w.employee(t, "E2E Team B")
	clientID := w.slotClient(t)
	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}
	var slot map[string]any
	var series string
	var cell map[string]any

	step("Nicole sieht den Einsatz als Karte", func(t *testing.T) {
		slot = addSlot(t, office, clientID, weeklySlot("vormittags", 120, "10:00", "13:00"))
		board := nicole.must(t, http.StatusOK, "GET", boardPath(weekA), nil).object(t)
		card := boardCardOf(board, clientID)
		if card == nil || card["slotId"] != slot["id"] || card["draggable"] != true {
			t.Fatalf("card %v, want a draggable card of the new Einsatz", card)
		}
		row := boardRowOf(board, carer)
		if row == nil || row["editable"] != true || istOf(t, row, "a") != 0 || istOf(t, row, "b") != 0 {
			t.Fatalf("row %v, want an empty row Nicole may plan", row)
		}
		if foreignRow := boardRowOf(board, foreign); foreignRow == nil || foreignRow["editable"] != false {
			t.Fatalf("row %v, want the row of the other team shown but not editable", foreignRow)
		}
	})

	step("Die Vorschläge nennen die Zellen der Kraft, nicht die des fremden Teams", func(t *testing.T) {
		ask := map[string]any{"slotId": slot["id"], "week": day(weekA)}
		for _, c := range nicole.must(t, http.StatusOK, "POST", suggestionsPath, ask).object(t)["cells"].([]any) {
			own := c.(map[string]any)
			if own["employeeId"] == foreign {
				t.Fatalf("Nicole is offered %v of the other team", own)
			}
			if own["employeeId"] == carer && own["fits"] == true && own["week"] == "a" && cell == nil {
				cell = own
			}
		}
		if cell == nil || cell["start"] == "" || cell["end"] == "" {
			t.Fatalf("no fitting cell of the carer in week A: %v", cell)
		}
		seen := false
		for _, c := range office.must(t, http.StatusOK, "POST", suggestionsPath, ask).object(t)["cells"].([]any) {
			seen = seen || c.(map[string]any)["employeeId"] == foreign
		}
		if !seen {
			t.Fatalf("Matthias is not offered the cells of the other team")
		}
	})

	step("Die Prüfung der Zelle gibt Beginn und Ende", func(t *testing.T) {
		ask := map[string]any{
			"slotId": slot["id"], "week": day(weekA), "intervalWeeks": 1,
			"cell": map[string]any{"employeeId": carer, "week": "a", "weekday": cell["weekday"]},
		}
		cells := nicole.must(t, http.StatusOK, "POST", suggestionsPath, ask).object(t)["cells"].([]any)
		if len(cells) != 1 || cells[0].(map[string]any)["start"] != cell["start"] || cells[0].(map[string]any)["fits"] != true {
			t.Fatalf("check %v, want the one cell %v", cells, cell)
		}
	})

	step("Nicole legt die Karte in die Zelle", func(t *testing.T) {
		res := nicole.must(t, http.StatusCreated, "POST", careSeriesPath(clientID)+"?board="+day(weekA), map[string]any{
			"slotId": slot["id"], "employeeId": carer, "serviceTypeId": w.serviceID,
			"weekdays": []int{int(cell["weekday"].(float64))}, "startTime": cell["start"], "validFrom": day(weekA),
		})
		series = res.items(t)[0]["id"].(string)
		w.removeSeriesLater(journey, clientID, series)
		board := res.object(t)["board"].(map[string]any)
		row := boardRowOf(board, carer)
		if istOf(t, row, "a") != 2 || istOf(t, row, "b") != 2 || row["plusMinus"] != float64(-36) {
			t.Fatalf("row %v, want Ist 2 and 2 and −36 plus and minus hours against 20 weekly hours", row)
		}
		if boardCardOf(board, clientID) != nil {
			t.Fatalf("the card is still in %v", board["demand"])
		}
		if entry := openSlot(t, nicole, weekA, clientID, "vormittags"); entry != nil {
			t.Fatalf("vormittags is still open: %v", entry)
		}
	})

	step("Die Tafel zeigt dasselbe nach dem Neuladen", func(t *testing.T) {
		board := nicole.must(t, http.StatusOK, "GET", boardPath(weekA), nil).object(t)
		if row := boardRowOf(board, carer); istOf(t, row, "a") != 2 || istOf(t, row, "b") != 2 || boardCardOf(board, clientID) != nil {
			t.Fatalf("board %v, want the carer at Ist 2 and 2 and no card", row)
		}
	})

	step("Nicole verschiebt die Serie ab Woche B zur anderen Kraft", func(t *testing.T) {
		weekday := workdays[0]
		if weekday == int(cell["weekday"].(float64)) {
			weekday = workdays[1]
		}
		res := nicole.must(t, http.StatusCreated, "POST", "/api/v1/assignments/"+series+"/split?board="+day(weekA), map[string]any{
			"from": day(weekB), "employeeId": other, "weekday": weekday,
		})
		t.Cleanup(func() {
			for _, s := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID, nil).items(t) {
				office.send(t, "DELETE", "/api/v1/assignments/"+s["id"].(string), nil, nil)
			}
		})
		board := res.object(t)["board"].(map[string]any)
		before, after := boardRowOf(board, carer), boardRowOf(board, other)
		if istOf(t, before, "a") != 2 || istOf(t, before, "b") != 0 || istOf(t, after, "a") != 0 || istOf(t, after, "b") != 2 {
			t.Fatalf("rows %v and %v, want the carer at Ist 2 and 0 and the other at 0 and 2", before, after)
		}
	})

	step("Nicole legt nichts bei einer Kraft des anderen Teams ab", func(t *testing.T) {
		second := addSlot(t, office, clientID, weeklySlot("nachmittags", 60, "14:00", "16:00"))
		nicole.must(t, http.StatusForbidden, "POST", careSeriesPath(clientID)+"?board="+day(weekA), map[string]any{
			"slotId": second["id"], "employeeId": foreign, "serviceTypeId": w.serviceID,
			"weekdays": []int{workdays[2]}, "startTime": "14:00", "validFrom": day(weekA),
		})
		for _, s := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments?employeeId="+foreign, nil).items(t) {
			t.Fatalf("series %v of the other team, want none", s)
		}
	})

	step("Petra sieht die Tafel nicht", func(t *testing.T) {
		petra.must(t, http.StatusForbidden, "GET", boardPath(weekA), nil)
		petra.must(t, http.StatusForbidden, "POST", suggestionsPath, map[string]any{"slotId": slot["id"], "week": day(weekA)})
	})
}
