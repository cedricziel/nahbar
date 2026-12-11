//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// staffedDemand is a care demand that also says how many carers a visit needs.
func staffedDemand(visits, intervalWeeks, minutes, staff any) map[string]any {
	d := demand(visits, intervalWeeks, minutes)
	d["staff"] = staff
	return d
}

func wantStaffedDemand(visits, intervalWeeks, minutes, staff any) map[string]any {
	return map[string]any{"visits": visits, "intervalWeeks": intervalWeeks, "minutes": minutes, "staff": staff}
}

// staffedClient creates an active E2E client whose demand names the number of carers.
func (w *planWorld) staffedClient(t *testing.T, visits, intervalWeeks, minutes, staff any) string {
	t.Helper()
	client := newStoryClient()
	client["status"] = "active"
	client["careDemand"] = staffedDemand(visits, intervalWeeks, minutes, staff)
	return createStoryClient(t, w.office, client)["id"].(string)
}

// Scenarios of openspec/changes/doppelbesetzung: a visit or series staffed by two carers at once.
func TestStoriesDoppelbesetzung(t *testing.T) {
	// Story: doppelbesetzung: Bedarf mit zwei Kräften erfassen
	t.Run("Bedarf mit zwei Kräften erfassen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 1, 120))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, wantStaffedDemand(1.0, 1.0, 120.0, 1.0)) {
			t.Fatalf("care demand before = %v, want one carer by default", got)
		}

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), staffedDemand(1, 1, 120, 2))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, wantStaffedDemand(1.0, 1.0, 120.0, 2.0)) {
			t.Fatalf("care demand = %v, want two carers", got)
		}
		slot := firstCareSlotID(t, office, id)
		newest, _ := historyOf(t, office, "client_care_slot", slot)
		state := versionOf(t, office, "client_care_slot", slot, int(newest[0]["version"].(float64)))["state"].(map[string]any)
		if newest[0]["actorUserId"] != me["id"] || state["care_staff"] != 2.0 {
			t.Fatalf("newest version = %v, state %v, want the editor and care_staff 2", newest[0], state)
		}
		for _, staff := range []any{3, -1} {
			wantRefused(t, office.send(t, "PUT", careDemandPath(id), staffedDemand(1, 1, 120, staff), nil), "careDemand.staff")
		}
	})

	// Story: doppelbesetzung: Serie mit zwei Kräften anlegen
	t.Run("Serie mit zwei Kräften anlegen", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")

		pair := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")

		pairID := pair[0]["staffingPairId"]
		if pairID == nil || pair[0]["employeeId"] != petra || pair[1]["employeeId"] != sandra {
			t.Fatalf("pair %v, want Petra's and Sandra's series with a shared pair", pair)
		}
		wantPartner(t, pair[0], pairID, sandra, w.nameOf(t, sandra), false)
		wantPartner(t, pair[1], pairID, petra, w.nameOf(t, petra), false)
		wantPartner(t, w.scheduleRow(t, pair[0]["id"].(string)), pairID, sandra, w.nameOf(t, sandra), false)
		wantPartner(t, w.scheduleRow(t, pair[1]["id"].(string)), pairID, petra, w.nameOf(t, petra), false)
		wantVisitTimes(t, w.visitOf(t, clientID, petra), "Petra", "10:00", "12:00")
		wantVisitTimes(t, w.visitOf(t, clientID, sandra), "Sandra", "10:00", "12:00")

		// A team lead plans only carers of their own team, also for the second seat.
		team := e2ePrefix + " Doppel " + strings.ToLower(rand.Text()[:8])
		own, colleague := w.employee(t, team), w.employee(t, team)
		lead := storyLoginAs(t, w.office, "teamlead", own, "")
		other := w.client(t)["id"].(string)
		body := w.doubleBody(other, own, petra, "14:00", "16:00")
		lead.send(t, "POST", "/api/v1/assignments", body, nil).expectStatus(t, http.StatusForbidden)
		body["secondEmployeeId"] = colleague
		res := lead.send(t, "POST", "/api/v1/assignments", body, nil).expectStatus(t, http.StatusCreated)
		w.pairOfAnswer(t, other, res)
	})

	// Story: doppelbesetzung: Zweimal dieselbe Kraft
	t.Run("Zweimal dieselbe Kraft", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra := w.employee(t, "E2E Team")

		res := w.office.send(t, "POST", "/api/v1/assignments", w.doubleBody(clientID, petra, petra, "10:00", "12:00"), nil)

		res.expectStatus(t, http.StatusBadRequest)
		if got := res.object(t)["message"]; got != "Bitte zwei verschiedene Betreuungskräfte wählen" {
			t.Fatalf("message %v, want the hint to choose two different carers", got)
		}
		if series := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID, nil).items(t); len(series) != 0 {
			t.Fatalf("series %v, want none", series)
		}
	})

	// Story: doppelbesetzung: Konfliktprüfung je Kraft
	t.Run("Konfliktprüfung je Kraft", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		w.plan(t, w.client(t)["id"].(string), sandra, "11:00", "12:00")

		res := w.office.send(t, "POST", "/api/v1/assignments", w.doubleBody(clientID, petra, sandra, "10:00", "12:00"), nil)

		res.expectStatus(t, http.StatusConflict)
		body := res.object(t)
		byEmployee, _ := body["conflictsByEmployee"].(map[string]any)
		if len(byEmployee) != 1 || byEmployee[sandra] == nil {
			t.Fatalf("conflicts by carer %v, want only Sandra", byEmployee)
		}
		if message, _ := body["message"].(string); !strings.HasPrefix(message, w.nameOf(t, sandra)+": ") {
			t.Fatalf("message %q, want the conflict at Sandra", message)
		}
		for _, id := range []string{petra, sandra} {
			series := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID+"&employeeId="+id, nil).items(t)
			if len(series) != 0 {
				t.Fatalf("carer %s has series %v for the client, want none", id, series)
			}
		}
	})

	// Story: doppelbesetzung: Gemeinsame Angaben ändern
	t.Run("Gemeinsame Angaben ändern", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		pair := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")
		moved := w.doubleBody(clientID, petra, "", "14:00", "16:00")
		delete(moved, "secondEmployeeId")

		w.office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+pair[0]["id"].(string), moved)

		for i, who := range []string{petra, sandra} {
			series := w.seriesOf(t, clientID, pair[i]["id"].(string))
			if series["startTime"] != "14:00" || series["endTime"] != "16:00" || series["employeeId"] != who {
				t.Fatalf("series of carer %d: %v, want 14:00-16:00 with the same carer", i, series)
			}
			wantVisitTimes(t, w.visitOf(t, clientID, who), "carer "+who, "14:00", "16:00")
		}
	})

	// Story: doppelbesetzung: Kraft einer Doppelbesetzung tauschen
	t.Run("Kraft einer Doppelbesetzung tauschen", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra, claudia, lena := w.employee(t, "E2E Team"), w.employee(t, "E2E Team"), w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		pair := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")
		petraVisit := w.visitOf(t, clientID, petra)
		swap := func(to string) response {
			body := w.doubleBody(clientID, to, "", "10:00", "12:00")
			delete(body, "secondEmployeeId")
			return w.office.send(t, "PUT", "/api/v1/assignments/"+pair[1]["id"].(string), body, nil)
		}

		swap(petra).expectStatus(t, http.StatusBadRequest)
		w.plan(t, w.client(t)["id"].(string), claudia, "11:00", "12:00")
		busy := swap(claudia).expectStatus(t, http.StatusConflict)
		if byEmployee, _ := busy.object(t)["conflictsByEmployee"].(map[string]any); len(byEmployee) != 1 || byEmployee[claudia] == nil {
			t.Fatalf("conflicts by carer %v, want only Claudia", byEmployee)
		}
		if got := w.seriesOf(t, clientID, pair[1]["id"].(string))["employeeId"]; got != sandra {
			t.Fatalf("series carer %v after the refused swaps, want Sandra", got)
		}

		swap(lena).expectStatus(t, http.StatusOK)

		seat := w.seriesOf(t, clientID, pair[1]["id"].(string))
		if seat["employeeId"] != lena {
			t.Fatalf("second seat %v, want Lena", seat)
		}
		wantPartner(t, seat, pair[0]["staffingPairId"], petra, w.nameOf(t, petra), false)
		wantPartner(t, w.seriesOf(t, clientID, pair[0]["id"].(string)), pair[0]["staffingPairId"], lena, w.nameOf(t, lena), false)
		if got := w.visitOf(t, clientID, petra); got == nil || got["id"] != petraVisit["id"] {
			t.Fatalf("Petra's visit %v, want %v untouched", got, petraVisit["id"])
		}
		wantVisitTimes(t, w.visitOf(t, clientID, lena), "Lena", "10:00", "12:00")
		if got := w.visitOf(t, clientID, sandra); got != nil {
			t.Fatalf("Sandra still has the visit %v", got)
		}
	})

	// Story: doppelbesetzung: Zweite Kraft fehlt
	t.Run("Zweite Kraft fehlt", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.staffedClient(t, 1, 1, 120, 2)
		petra, sandra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		pair := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")
		if entry := openEntry(t, w.office, w.demandWeek(), clientID); entry != nil {
			t.Fatalf("two carers cover the demand, the client is open: %v", entry)
		}

		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+pair[1]["id"].(string), nil)

		pairID := pair[0]["staffingPairId"]
		wantPartner(t, w.seriesOf(t, clientID, pair[0]["id"].(string)), pairID, nil, nil, true)
		wantPartner(t, w.scheduleRow(t, pair[0]["id"].(string)), pairID, nil, nil, true)
		entry := openEntry(t, w.office, w.demandWeek(), clientID)
		wantCoverage(t, entry, 0, 1, 0, 120.0)
		if entry["incompletePairs"] != 1.0 {
			t.Fatalf("entry %v, want one incomplete pair", entry)
		}

		// The open seat takes a new carer; the pair is complete again.
		filled := w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments/"+pair[0]["id"].(string)+"/second-employee",
			map[string]any{"employeeId": claudia}).object(t)
		w.removeSeriesLater(t, clientID, filled["id"].(string))
		wantPartner(t, filled, pairID, petra, w.nameOf(t, petra), false)
		wantPartner(t, w.seriesOf(t, clientID, pair[0]["id"].(string)), pairID, claudia, w.nameOf(t, claudia), false)
		if entry := openEntry(t, w.office, w.demandWeek(), clientID); entry != nil {
			t.Fatalf("the filled seat covers the demand again, the client is open: %v", entry)
		}
		w.office.must(t, http.StatusConflict, "POST", "/api/v1/assignments/"+pair[0]["id"].(string)+"/second-employee",
			map[string]any{"employeeId": sandra})

		// Ending the double staffing leaves two independent series.
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+pair[0]["id"].(string)+"/staffing-pair", nil)
		wantPartner(t, w.seriesOf(t, clientID, pair[0]["id"].(string)), nil, nil, nil, false)
		wantPartner(t, w.seriesOf(t, clientID, filled["id"].(string)), nil, nil, nil, false)
	})

	// Story: doppelbesetzung: Arbeitszeit beider Kräfte
	t.Run("Arbeitszeit beider Kräfte", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		// Four double visits of two hours on one day stand for four Mondays.
		for _, hours := range [][2]string{{"08:00", "10:00"}, {"10:00", "12:00"}, {"12:00", "14:00"}, {"14:00", "16:00"}} {
			w.planDouble(t, clientID, petra, sandra, hours[0], hours[1])
		}

		items := w.office.must(t, http.StatusOK, "GET", "/api/v1/utilization?month="+w.day.Format("2006-01"), nil).items(t)

		planned := map[string]any{}
		for _, item := range items {
			planned[item["employeeId"].(string)] = item["plannedHours"]
		}
		if planned[petra] != 8.0 || planned[sandra] != 8.0 {
			t.Fatalf("planned hours %v / %v, want 8 for each carer", planned[petra], planned[sandra])
		}
	})

	// Story: doppelbesetzung: Doppelbesetzung im Dienstplan
	t.Run("Doppelbesetzung im Dienstplan", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		both := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")
		half := w.planDouble(t, clientID, petra, sandra, "14:00", "16:00")
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+half[1]["id"].(string), nil)

		pairID := both[0]["staffingPairId"]
		for _, series := range both {
			row := w.scheduleRow(t, series["id"].(string))
			other := sandra
			if row["employeeId"] == sandra {
				other = petra
			}
			wantPartner(t, row, pairID, other, w.nameOf(t, other), false)
		}
		wantPartner(t, w.scheduleRow(t, half[0]["id"].(string)), half[0]["staffingPairId"], nil, nil, true)
	})

	// Story: doppelbesetzung: Doppelbesetzten Bedarf einplanen
	t.Run("Doppelbesetzten Bedarf einplanen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.staffedClient(t, 1, 1, 120, 2)
		petra, sandra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		// The conflict below is planned on w.day, so the series runs on its weekday.
		weekday := isoWeekday(w.day)
		body := func(first, second string) map[string]any {
			b := w.careSeriesBody(first, "10:00", weekday)
			if second != "" {
				b["secondEmployeeId"] = second
			}
			return b
		}
		noSeries := func(why string) {
			t.Helper()
			wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 1, 0, 120.0)
			if series := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+id, nil).items(t); len(series) != 0 {
				t.Fatalf("%s: series %v, want none", why, series)
			}
		}

		// Both seats are needed, and they need two different carers.
		w.planDemand(t, w.office, id, body(petra, "")).expectStatus(t, http.StatusUnprocessableEntity)
		w.planDemand(t, w.office, id, body(petra, petra)).expectStatus(t, http.StatusBadRequest)
		noSeries("refused choices")
		// A hard conflict of the second carer prevents both seats.
		w.plan(t, w.client(t)["id"].(string), sandra, "11:00", "12:00")
		res := w.planDemand(t, w.office, id, body(petra, sandra)).expectStatus(t, http.StatusConflict)
		if byEmployee, _ := res.object(t)["conflictsByEmployee"].(map[string]any); len(byEmployee) != 1 || byEmployee[sandra] == nil {
			t.Fatalf("conflicts by carer %v, want only Sandra", byEmployee)
		}
		noSeries("conflict")
		// The suggestions for the second seat leave out the first carer.
		suggestions := w.office.must(t, http.StatusOK, "GET", careDemandPath(id)+"/candidates?weekdays="+strconv.Itoa(weekday)+"&start=10:00&validFrom="+
			day(w.demandWeek())+"&excludeEmployeeId="+claudia, nil).items(t)
		if ids := candidateIDs(suggestions); contains(ids, claudia) || !contains(ids, petra) {
			t.Fatalf("suggestions %v, want the others but not Claudia", ids)
		}

		res = w.planDemand(t, w.office, id, body(petra, claudia)).expectStatus(t, http.StatusCreated)

		items := res.items(t)
		if len(items) != 2 || items[0]["staffingPairId"] == nil || items[0]["staffingPairId"] != items[1]["staffingPairId"] ||
			items[0]["employeeId"] != petra || items[1]["employeeId"] != claudia {
			t.Fatalf("series %v, want one pair of Petra and Claudia", items)
		}
		for _, item := range items {
			if item["weekday"] != float64(weekday) || item["startTime"] != "10:00" || item["endTime"] != "12:00" || item["partnerMissing"] != false {
				t.Fatalf("series %v, want weekday %d 10:00-12:00 with both seats filled", item, weekday)
			}
		}
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("the double staffing covers the demand, the client is open: %v", entry)
		}

		// A client who needs one carer takes no second one.
		single := w.demandClient(t, "active", 1, 1, 120)
		w.planDemand(t, w.office, single, body(petra, claudia)).expectStatus(t, http.StatusUnprocessableEntity)
	})

	// Story: doppelbesetzung: Doppelbesetzter Bedarf mit nur einer Kraft
	t.Run("Doppelbesetzter Bedarf mit nur einer Kraft", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.staffedClient(t, 1, 1, 120, 2)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 1, start: "10:00", end: "12:00"})

		entry := openEntry(t, w.office, w.demandWeek(), id)

		wantCoverage(t, entry, 0, 1, 0, 120.0)
		if entry["staff"] != 2.0 || entry["incompletePairs"] != 0.0 {
			t.Fatalf("entry %v, want staff 2: a single carer is not a visit with two carers", entry)
		}
	})

	// Story: doppelbesetzung: Doppelbesetzung zählt einmal
	t.Run("Doppelbesetzung zählt einmal", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		body := w.seriesBody(seriesSpec{clientID: id, employeeID: petra, weekday: 1, start: "10:00", end: "11:30"})
		body["secondEmployeeId"] = sandra
		w.pairOfAnswer(t, id, w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", body))

		entry := openEntry(t, w.office, w.demandWeek(), id)

		wantCoverage(t, entry, 1, 2, 90, 180.0)
		if entry["staff"] != 1.0 {
			t.Fatalf("entry %v, want staff 1", entry)
		}
	})

	// Story: doppelbesetzung: Zweite Kraft für einen einzelnen Einsatz
	t.Run("Zweite Kraft für einen einzelnen Einsatz", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		visit := w.plan(t, clientID, petra, "10:00", "12:00")
		add := func(visitID, employeeID string) response {
			return w.office.send(t, "POST", "/api/v1/visits/"+visitID+"/second-employee", map[string]any{"employeeId": employeeID}, nil)
		}
		add(visit["id"].(string), petra).expectStatus(t, http.StatusBadRequest)

		res := add(visit["id"].(string), sandra).expectStatus(t, http.StatusCreated).object(t)

		second := res["visit"].(map[string]any)
		wantVisitTimes(t, second, "Sandra", "10:00", "12:00")
		first := planFind(w.visits(t, w.office), visit["id"].(string))
		if second["employeeId"] != sandra || second["clientId"] != clientID || second["serviceTypeId"] != visit["serviceTypeId"] ||
			second["priceCents"] != visit["priceCents"] || second["status"] != "planned" {
			t.Fatalf("Sandra's visit %v, want the client, service and price of %v", second, visit)
		}
		if key := first["staffingPairKey"]; key == nil || key != second["staffingPairKey"] {
			t.Fatalf("keys %v / %v, want both visits to carry the same key", first["staffingPairKey"], second["staffingPairKey"])
		}
		partnerOf := func(v map[string]any) any { p, _ := v["partner"].(map[string]any); return p["employeeId"] }
		if partnerOf(first) != sandra || partnerOf(second) != petra || first["partnerMissing"] != false {
			t.Fatalf("partners %v / %v, want each the other carer", first["partner"], second["partner"])
		}
		add(visit["id"].(string), w.employee(t, "E2E Team")).expectStatus(t, http.StatusConflict)
	})

	// Story: doppelbesetzung: Vertretung für eine Kraft
	t.Run("Vertretung für eine Kraft", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.client(t)["id"].(string)
		petra, sandra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")
		petraVisit, sandraVisit := w.visitOf(t, clientID, petra), w.visitOf(t, clientID, sandra)
		absence := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": sandra, "type": "vacation", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absence["id"].(string)+"/cancel", map[string]any{})
		})
		w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absence["id"].(string)+"/approve", map[string]any{})

		suggested := candidateIDs(w.office.must(t, http.StatusOK, "GET",
			"/api/v1/visits/"+sandraVisit["id"].(string)+"/substitute-suggestions", nil).items(t))
		if contains(suggested, petra) || !contains(suggested, claudia) {
			t.Fatalf("suggestions %v, want Claudia but not Petra, who works the same visit", suggested)
		}
		w.office.must(t, http.StatusConflict, "POST", "/api/v1/visits/"+sandraVisit["id"].(string)+"/substitute", map[string]any{"employeeId": petra})

		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+sandraVisit["id"].(string)+"/substitute", map[string]any{"employeeId": claudia})

		wantVisitTimes(t, w.visitOf(t, clientID, claudia), "Claudia", "10:00", "12:00")
		if got := w.visitOf(t, clientID, sandra); got != nil {
			t.Fatalf("Sandra still has the visit %v", got)
		}
		kept := w.visitOf(t, clientID, petra)
		if kept["id"] != petraVisit["id"] || kept["plannedStart"] != petraVisit["plannedStart"] || kept["originalEmployeeId"] != nil {
			t.Fatalf("Petra's visit %v, want it unchanged from %v", kept, petraVisit)
		}
		if partner, _ := kept["partner"].(map[string]any); partner["employeeId"] != claudia {
			t.Fatalf("Petra's partner %v, want Claudia", kept["partner"])
		}
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz verschieben
	t.Run("Doppelbesetzten Einsatz verschieben", func(t *testing.T) {
		w := newPlanWorld(t)
		d := newDoubleWorld(t, w.office, w.day, 120, true, 10)
		moved := w.office.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+d.petraVisits[10].id+"/reschedule", map[string]any{
			"date": day(w.day), "startTime": "14:00", "endTime": "16:00",
		}).object(t)["visit"].(map[string]any)

		wantVisitTimes(t, moved, "Petra", "14:00", "16:00")
		wantVisitTimes(t, d.visit(t, d.sandraVisits[10]), "Sandra", "14:00", "16:00")
		want := fmt.Sprintf("Einsatz bei %s am %s verschoben: 10:00 Uhr auf 14:00 Uhr", d.f.clientName, weekdayDe(w.day))
		wantNotice(t, "Petra", d.petra, want)
		wantNotice(t, "Sandra", d.sandra, want)

		// The other carer must be free too: a move onto Sandra's other visit is refused for both.
		busy := w.plan(t, w.client(t)["id"].(string), d.sandraID, "18:00", "19:00")
		refused := w.office.send(t, "PUT", "/api/v1/visits/"+d.petraVisits[10].id+"/reschedule", map[string]any{
			"date": day(w.day), "startTime": "18:00", "endTime": "20:00",
		}, nil).expectStatus(t, http.StatusConflict)
		if msg, _ := refused.object(t)["error"].(string); !strings.Contains(msg, "überschneidet") {
			t.Fatalf("refusal %v, want an overlap", refused.object(t))
		}
		wantVisitTimes(t, d.visit(t, d.petraVisits[10]), "Petra", "14:00", "16:00")
		wantVisitTimes(t, d.visit(t, d.sandraVisits[10]), "Sandra", "14:00", "16:00")
		_ = busy
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz absagen
	t.Run("Doppelbesetzten Einsatz absagen", func(t *testing.T) {
		w := newPlanWorld(t)
		d := newDoubleWorld(t, w.office, w.day, 120, true, 10)

		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+d.petraVisits[10].id+"/cancel",
			cancelBody("client", e2ePrefix+" Absage", time.Time{}))

		for who, v := range map[string]feldVisit{"Petra": d.petraVisits[10], "Sandra": d.sandraVisits[10]} {
			if got := d.visit(t, v); got["status"] != "cancelled" || got["cancelledBy"] != "client" {
				t.Fatalf("%s's visit = %v, want it cancelled by the client", who, got)
			}
		}
		want := fmt.Sprintf("Einsatz bei %s am %s, wurde vom Kunden abgesagt", d.f.clientName, localWhen(d.petraVisits[10].start))
		wantNotice(t, "Petra", d.petra, want)
		wantNotice(t, "Sandra", d.sandra, want)
	})

	// Story: doppelbesetzung: Kollegin in der Feld-App
	t.Run("Kollegin in der Feld-App", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		d := newDoubleWorld(t, office, time.Time{}, 120, true, 10, 14)
		petra, sandra := d.nameOf(t, d.f.employeeID), d.nameOf(t, d.sandraID)
		partnerOf := func(carer *session, v feldVisit) map[string]any {
			t.Helper()
			p, _ := carer.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v.id, nil).object(t)["partner"].(map[string]any)
			return p
		}

		for who, c := range map[string]struct {
			carer   *session
			visit   feldVisit
			partner string
			other   string
		}{
			"Petra":  {d.petra, d.petraVisits[10], sandra, d.sandraID},
			"Sandra": {d.sandra, d.sandraVisits[10], petra, d.f.employeeID},
		} {
			p := partnerOf(c.carer, c.visit)
			if got := fmt.Sprintf("%s %s", p["firstName"], p["lastName"]); got != c.partner || p["employeeId"] != c.other {
				t.Fatalf("%s sees partner %v, want %q", who, p, c.partner)
			}
			if len(p) != 3 {
				t.Fatalf("%s sees %v of the colleague, want the id and the name only", who, p)
			}
		}

		// The day list carries the colleague too.
		day := d.petra.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(d.f.day), nil).items(t)
		if len(day) != 2 || day[0]["partner"] == nil || day[1]["partner"] == nil {
			t.Fatalf("Petra's day = %v, want both visits with their colleague", day)
		}
	})

	// Story: doppelbesetzung: Jede Kraft checkt selbst ein
	t.Run("Jede Kraft checkt selbst ein", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		d := newDoubleWorld(t, office, time.Time{}, 120, true, 10)
		desk := feldSpot{51.22, 6.78}
		petraVisit, sandraVisit := d.petraVisits[10], d.sandraVisits[10]
		started := func(v feldVisit) any { return d.visit(t, v)["actualStart"] }

		in := petraVisit.start.Add(2 * time.Minute)
		feldSend(t, d.petra, petraVisit, "checkin", "", feldBody(in, desk)).expectStatus(t, http.StatusOK)

		if started(sandraVisit) != nil || d.visit(t, sandraVisit)["status"] != "planned" {
			t.Fatalf("Sandra's visit = %v, want it not started while only Petra checked in", d.visit(t, sandraVisit))
		}
		feldSend(t, d.sandra, petraVisit, "checkin", "", feldBody(in, desk)).expectStatus(t, http.StatusForbidden)
		later := sandraVisit.start.Add(10 * time.Minute)
		feldSend(t, d.sandra, sandraVisit, "checkin", "", feldBody(later, desk)).expectStatus(t, http.StatusOK)

		for who, want := range map[string]struct {
			v  feldVisit
			at time.Time
		}{"Petra": {petraVisit, in}, "Sandra": {sandraVisit, later}} {
			got, err := time.Parse(time.RFC3339, d.visit(t, want.v)["actualStart"].(string))
			if err != nil || !got.Equal(want.at) {
				t.Fatalf("%s checked in at %v, want %v", who, got, want.at)
			}
		}
	})

	// Story: doppelbesetzung: Doppelte Zeit auf der Rechnung
	t.Run("Doppelte Zeit auf der Rechnung", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		d := newDoubleWorld(t, office, lastMonthDay(), 120, true, 10)
		single := d.addSingle(t, 14, 120)
		d.f.publish(t)
		d.work(t, d.petra, d.petraVisits[10], 120)
		d.work(t, d.sandra, d.sandraVisits[10], 120)
		d.work(t, d.petra, single, 120)

		preview := d.billable(t)

		lines, _ := preview["lines"].([]any)
		if len(lines) != 2 {
			t.Fatalf("preview = %v, want one line for the single and one for the double staffing", preview)
		}
		alone, pair := lines[0].(map[string]any), lines[1].(map[string]any)
		price := alone["unitPriceCents"].(float64)
		service := strings.TrimSuffix(pair["description"].(string), ", 2 Kräfte")
		if alone["description"] != service || pair["description"] != service+", 2 Kräfte" {
			t.Fatalf("lines %v / %v, want the service and the same service with \", 2 Kräfte\"", alone, pair)
		}
		if alone["quantityMinutes"] != 120.0 || alone["amountCents"] != price*2 || alone["visitCount"] != 1.0 {
			t.Fatalf("single line = %v, want 120 minutes costing two hours at %v", alone, price)
		}
		if pair["quantityMinutes"] != 240.0 || pair["amountCents"] != price*4 || pair["unitPriceCents"] != price || pair["visitCount"] != 2.0 {
			t.Fatalf("double line = %v, want 240 minutes costing four hours at %v, twice the single line", pair, price)
		}
		if preview["totalCents"] != price*6 {
			t.Fatalf("total = %v, want %v for six hours", preview["totalCents"], price*6)
		}
	})

	// Story: doppelbesetzung: Leistungsnachweis mit zwei Kräften
	t.Run("Leistungsnachweis mit zwei Kräften", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		d := newDoubleWorld(t, office, lastMonthDay(), 120, true, 10)
		d.work(t, d.petra, d.petraVisits[10], 120)
		d.work(t, d.sandra, d.sandraVisits[10], 120)
		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": d.f.clientID, "periodStart": day(d.f.day), "periodEnd": day(d.f.day),
		}).object(t)
		id := invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+id+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})

		// The cell wraps a long name onto a second line.
		text := strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id+"/proof.pdf", nil).body)), " ")

		for _, want := range []string{d.nameOf(t, d.f.employeeID), d.nameOf(t, d.sandraID), "10:00", "12:00", "2 Einsätze", "4:00"} {
			if !strings.Contains(text, want) {
				t.Errorf("proof lacks %q:\n%s", want, text)
			}
		}
		if n := strings.Count(text, "Doppelbesetzung"); n != 2 {
			t.Errorf("proof says Doppelbesetzung %d times, want once per carer:\n%s", n, text)
		}
	})

	// Story: doppelbesetzung: Fahrten beider Kräfte
	t.Run("Fahrten beider Kräfte", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		d := newDoubleWorld(t, office, lastMonthDay(), 120, true, 10)
		d.work(t, d.petra, d.petraVisits[10], 120)
		d.work(t, d.sandra, d.sandraVisits[10], 120)

		month := d.f.day.Format("2006-01")
		for who, carer := range map[string]string{"Petra": d.f.employeeID, "Sandra": d.sandraID} {
			var toClient []map[string]any
			for _, trip := range office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/trips?employeeId=%s&month=%s", carer, month), nil).items(t) {
				if trip["toLabel"] == d.f.clientName {
					toClient = append(toClient, trip)
				}
			}
			if len(toClient) != 1 {
				t.Fatalf("%s has %d trips to the client, want one: %v", who, len(toClient), toClient)
			}
			if km, _ := toClient[0]["distanceKm"].(float64); km <= 0 || toClient[0]["amountCents"].(float64) <= 0 {
				t.Fatalf("%s's trip = %v, want kilometres and mileage money of their own", who, toClient[0])
			}
			statement := office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate",
				map[string]any{"employeeId": carer, "month": month}).object(t)
			if cents, _ := statement["totalCents"].(float64); cents < toClient[0]["amountCents"].(float64) || statement["employeeId"] != carer {
				t.Fatalf("%s's statement = %v, want it to carry their own trip %v", who, statement, toClient[0])
			}
		}
	})
}

// A double staffing continues for both carers from the day of a split, as a new pair.
func TestDoppelbesetzungSplit(t *testing.T) {
	w := newPlanWorld(t)
	clientID := w.client(t)["id"].(string)
	petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
	body := w.doubleBody(clientID, petra, sandra, "10:00", "12:00")
	body["validFrom"], body["validTo"] = day(mondayOf(w.day)), day(mondayOf(w.day).AddDate(0, 0, 35))
	body["weekday"] = 1
	pair := w.pairOfAnswer(t, clientID, w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", body))
	from := day(mondayOf(w.day).AddDate(0, 0, 14))

	next := w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments/"+pair[0]["id"].(string)+"/split",
		map[string]any{"from": from, "startTime": "14:00", "endTime": "16:00"}).object(t)
	w.removeSeriesLater(t, clientID, next["id"].(string))

	oldPair := pair[0]["staffingPairId"]
	newPair := next["staffingPairId"]
	if newPair == nil || newPair == oldPair || next["partnerEmployeeId"] != sandra || next["startTime"] != "14:00" {
		t.Fatalf("new half %v, want a new pair with Sandra as partner from 14:00", next)
	}
	halves := map[string]int{}
	for _, series := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID, nil).items(t) {
		w.removeSeriesLater(t, clientID, series["id"].(string))
		halves[fmt.Sprint(series["staffingPairId"])]++
		if series["staffingPairId"] == newPair && (series["validFrom"] != from || series["startTime"] != "14:00") {
			t.Fatalf("new half %v, want it to start on %s at 14:00", series, from)
		}
		if series["staffingPairId"] == oldPair && series["validTo"] != day(mondayOf(w.day).AddDate(0, 0, 13)) {
			t.Fatalf("old half %v, want it to end the day before the split", series)
		}
	}
	if halves[fmt.Sprint(oldPair)] != 2 || halves[fmt.Sprint(newPair)] != 2 {
		t.Fatalf("halves per pair %v, want two series each", halves)
	}
}

// A carer who leaves ends their seat; the partner's series turns into "2. Kraft fehlt".
func TestDoppelbesetzungAustritt(t *testing.T) {
	w := newPlanWorld(t)
	clientID := w.staffedClient(t, 1, 1, 120, 2)
	petra := w.employee(t, "E2E Team")
	sandra, sandraBody := createStoryEmployee(t, w.office)
	pair := w.planDouble(t, clientID, petra, sandra, "10:00", "12:00")

	// Sandra leaves before the week of the visit starts, whatever weekday w.day is.
	sandraBody["exitDate"] = day(mondayOf(w.day).AddDate(0, 0, -1))
	w.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+sandra, sandraBody)

	wantPartner(t, w.seriesOf(t, clientID, pair[0]["id"].(string)), pair[0]["staffingPairId"], nil, nil, true)
	entry := openEntry(t, w.office, w.demandWeek(), clientID)
	wantCoverage(t, entry, 0, 1, 0, 120.0)
	if entry["incompletePairs"] != 1.0 {
		t.Fatalf("entry %v, want one incomplete pair", entry)
	}
}
