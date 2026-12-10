package api

import "testing"

// boardSlot inserts a slot of the client. rhythm is "weekly" (1x a week),
// "fortnightly" (1x in two weeks) or "daily".
func (e *itEnv) boardSlot(t *testing.T, fx tenantFx, client, label, rhythm string, minutes int, from, to string) {
	t.Helper()
	pattern, visits, weeks, daily, days := "weekly", 1, 1, "", 0
	switch rhythm {
	case "fortnightly":
		weeks = 2
	case "daily":
		pattern, visits, weeks, daily, days = "daily", 0, 0, "every_n", 1
	}
	e.exec(t, `INSERT INTO client_care_slots (tenant_id, client_id, position, label, care_pattern, care_visits, care_interval_weeks,
			care_daily_kind, care_interval_days, care_minutes, time_from, time_to)
		SELECT $1, $2, COALESCE(max(position), 0) + 1, $3, $4, NULLIF($5, 0), NULLIF($6, 0), NULLIF($7, ''), NULLIF($8, 0), $9,
		       NULLIF($10, '')::time, NULLIF($11, '')::time
		FROM client_care_slots WHERE client_id = $2`, fx.ID, client, label, pattern, visits, weeks, daily, days, minutes, from, to)
}

func boardCards(out map[string]any) map[string]map[string]any {
	cards := map[string]map[string]any{}
	for _, raw := range out["demand"].([]any) {
		card := raw.(map[string]any)
		cards[card["clientName"].(string)+" · "+card["slotLabel"].(string)] = card
	}
	return cards
}

// Story: auslastungsplanung: Karte eines offenen Bedarfseinsatzes
func TestBoardShowsAnOpenCareSlotAsACard(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.exec(t, `UPDATE clients SET city='Neuss' WHERE id=$1`, helga)
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")

	card := boardCards(fx.board(t, e, boardQuery))["Helga Schneider · vormittags"]
	if card == nil {
		t.Fatalf("the board shows no card for the open slot")
	}
	if card["draggable"] != true || card["city"] != "Neuss" || card["minutes"] != float64(120) ||
		card["timeFrom"] != "10:00" || card["timeTo"] != "13:00" || card["employeeId"] != nil ||
		card["intervalWeeks"] != float64(1) || card["neededVisitsPerWeek"] != float64(1) || card["plannedVisitsPerWeek"] != float64(0) {
		t.Errorf("card = %v, want a draggable weekly card for Neuss with 120 minutes, 10:00–13:00, 0 of 1 visits and no regular carer", card)
	}

	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, helga, 2, "10:15", "12:15", 1, "")
	if cards := boardCards(fx.board(t, e, boardQuery)); len(cards) != 0 {
		t.Errorf("cards = %v, want none once a series covers the slot", cards)
	}
}

// Story: auslastungsplanung: Täglicher Bedarf wird nicht gezogen
func TestBoardOffersToPlanADailyDemandInsteadOfDragging(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	e.boardSlot(t, fx.tenantFx, meier, "abends", "daily", 30, "", "")
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "alle zwei Wochen", "fortnightly", 60, "", "")

	cards := boardCards(fx.board(t, e, boardQuery))
	if evening := cards["Frau Meier · abends"]; evening == nil || evening["draggable"] != false || evening["slotId"] == "" {
		t.Errorf("daily card = %v, want a card that is not draggable and names its slot", evening)
	}
	if fortnight := cards["Helga Schneider · alle zwei Wochen"]; fortnight == nil || fortnight["draggable"] != true {
		t.Errorf("14-day card = %v, want a draggable card", fortnight)
	}
}
