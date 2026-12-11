//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The demo seed must show the planning features: tours at the Soll with one
// yellow and one red carer, open demand to drag onto the board, a household
// with a deviating Anfahrtspauschale and the particulars of a client and a
// visit. The test reads what `cmd/seed` created through the public API, so it
// fails when the demo tenant looks empty again. Records of other tests are named
// "E2E …" and left out.
func TestDemoSeedShowsThePlanningFeatures(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	board := office.must(t, http.StatusOK, "GET", "/api/v1/utilization/board", nil).object(t)
	weekA := board["weekA"].(map[string]any)["start"].(string)

	t.Run("Touren füllen das Soll, eine Kraft gelb, eine rot", func(t *testing.T) {
		levels := map[string]int{}
		for _, raw := range board["rows"].([]any) {
			row := raw.(map[string]any)
			if strings.HasPrefix(row["name"].(string), e2ePrefix) {
				continue
			}
			levels[row["plusMinusLevel"].(string)]++
		}
		if levels["ok"] < 8 || levels["over"] != 1 || levels["under"] != 1 {
			t.Fatalf("levels %v, want most carers ok, one over and one under", levels)
		}
	})

	t.Run("Offener Bedarf liegt auf der Tafel und lässt sich einplanen", func(t *testing.T) {
		var morning, afternoon, weekly, everySecond, withoutWindow int
		var cards []map[string]any
		for _, raw := range board["demand"].([]any) {
			card := raw.(map[string]any)
			if strings.HasPrefix(card["clientName"].(string), e2ePrefix) {
				continue
			}
			cards = append(cards, card)
			if card["intervalWeeks"] == float64(1) {
				weekly++
			} else {
				everySecond++
			}
			from, _ := card["timeFrom"].(string)
			switch {
			case from == "":
				withoutWindow++
			case from < "12:00":
				morning++
			default:
				afternoon++
			}
		}
		if len(cards) < 4 || len(cards) > 6 || morning == 0 || afternoon == 0 || weekly == 0 || everySecond == 0 || withoutWindow > 1 {
			t.Fatalf("%d open cards (morning %d, afternoon %d, weekly %d, every second week %d, without time %d), want 4 to 6 over both parts of the day and both rhythms",
				len(cards), morning, afternoon, weekly, everySecond, withoutWindow)
		}
		for _, card := range cards {
			if card["draggable"] != true {
				t.Errorf("card of %v is not draggable: %v", card["clientName"], card)
			}
			answer := office.must(t, http.StatusOK, "POST", suggestionsPath, map[string]any{"slotId": card["slotId"], "week": weekA}).object(t)
			fits := 0
			for _, c := range answer["cells"].([]any) {
				if c.(map[string]any)["fits"] == true {
					fits++
				}
			}
			if fits == 0 {
				t.Errorf("no cell fits the card of %v (%v)", card["clientName"], card["slotLabel"])
			}
		}
	})

	t.Run("Ein Haushalt mit abweichender Anfahrtspauschale", func(t *testing.T) {
		households := map[string][]map[string]any{}
		for _, c := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?limit=500", nil).items(t) {
			if strings.HasPrefix(c["firstName"].(string), e2ePrefix) {
				continue
			}
			address := fmt.Sprintf("%v, %v %v", c["street"], c["zip"], c["city"])
			households[address] = append(households[address], c)
		}
		for address, members := range households {
			if len(members) < 2 {
				continue
			}
			var standard, agreed int
			for _, member := range members {
				agreements := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+member["id"].(string)+"/addon-prices", nil).items(t)
				switch len(agreements) {
				case 0:
					standard++
				case 1:
					if cents := agreements[0]["amountCents"].(float64); cents < 500 && agreements[0]["note"] != "" && agreements[0]["validTo"] == nil {
						agreed++
					}
				}
			}
			if standard == 1 && agreed == 1 {
				return
			}
			t.Fatalf("household at %s: %d pay the standard fee and %d have a deviating agreement with a note, want one each", address, standard, agreed)
		}
		t.Fatalf("no two demo clients share an address")
	})

	t.Run("Besonderheiten des Kunden und eines Einsatzes heute", func(t *testing.T) {
		withHints := 0
		for _, c := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?limit=500", nil).items(t) {
			if !strings.HasPrefix(c["firstName"].(string), e2ePrefix) && c["careHints"] != "" {
				withHints++
			}
		}
		if withHints == 0 {
			t.Fatalf("no demo client has Besonderheiten des Kunden")
		}
		today := day(time.Now())
		hinted := 0
		for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+today+"&limit=2000", nil).items(t) {
			if hint, _ := v["teamHint"].(string); strings.Contains(hint, "Arztfahrt") {
				hinted++
			}
		}
		if hinted == 0 {
			t.Fatalf("no visit of %s carries the Besonderheit \"Arztfahrt\"", today)
		}
	})
}
