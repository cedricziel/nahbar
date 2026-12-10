//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change doppelbesetzung (task
// 6.1), walked as one story through the public API: Nicole plans Herrn Krause,
// who needs two carers, from the open demand with Petra and Sandra, a
// substitute takes Sandra's visit on one day, and the following month the two
// carers check in and out on their own, the invoice bills twice the time, the
// proof shows two rows and each carer has their own trip. It carries no
// "Story:" tag: every scenario it touches is tagged on the finer tests of
// story_doppelbesetzung_test.go.
func TestJourneyDoppelbesetzung(t *testing.T) {
	journey := t
	w := newPlanWorld(t)
	office := w.office
	// The billing half of the journey: Frau Meier, whom Petra and Sandra served
	// together last month, and the two carers' logins.
	d := newDoubleWorld(t, office, lastMonthDay(t), 120, true, 10)
	petra, sandra := d.f.employeeID, d.sandraID
	claudia := w.employee(t, "E2E Team")
	krause := w.staffedClient(t, 1, 1, 120, 1)
	week := w.demandWeek()

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	step("Matthias setzt Herrn Krause auf 2 Kräfte", func(t *testing.T) {
		office.must(t, http.StatusOK, "PUT", careDemandPath(krause), staffedDemand(1, 1, 120, 2))

		if got := storedDemand(t, office, krause); got.(map[string]any)["staff"] != 2.0 {
			t.Fatalf("care demand of Herr Krause = %v, want two carers", got)
		}
	})

	step("Der offene Bedarf nennt ihn mit zwei Kräften und ohne Deckung", func(t *testing.T) {
		entry := openEntry(t, office, week, krause)
		if entry == nil || entry["staff"] != 2.0 {
			t.Fatalf("open demand = %v, want Herr Krause with two carers", entry)
		}
		wantCoverage(t, entry, 0, 1, 0, 120.0)
	})

	var pair []map[string]any
	step("Nicole plant Petra und Sandra aus dem offenen Bedarf ein", func(t *testing.T) {
		suggestions := office.must(t, http.StatusOK, "GET", careDemandPath(krause)+"/candidates?weekdays="+
			fmt.Sprint(isoWeekday(w.day))+"&start=10:00&validFrom="+day(week)+"&excludeEmployeeId="+petra, nil).items(t)
		if ids := candidateIDs(suggestions); contains(ids, petra) || !contains(ids, sandra) {
			t.Fatalf("suggestions for the second seat = %v, want Sandra but not Petra", ids)
		}
		body := w.careSeriesBody(petra, "10:00", isoWeekday(w.day))
		body["secondEmployeeId"] = sandra

		res := office.send(t, "POST", careSeriesPath(krause), body, nil).expectStatus(t, http.StatusCreated)

		pair = res.items(t)
		// The series outlive this step: they are removed when the journey ends.
		for _, series := range pair {
			w.removeSeriesLater(journey, krause, series["id"].(string))
		}
		if len(pair) != 2 || pair[0]["staffingPairId"] == nil || pair[0]["staffingPairId"] != pair[1]["staffingPairId"] {
			t.Fatalf("answer %s, want two series of one pair", res.body)
		}
		if entry := openEntry(t, office, week, krause); entry != nil {
			t.Fatalf("both seats are planned, the demand is still open: %v", entry)
		}
	})

	step("Die Serien stehen mit der jeweils anderen Kraft im Dienstplan", func(t *testing.T) {
		for _, series := range pair {
			row := w.scheduleRow(t, series["id"].(string))
			other, name := sandra, w.nameOf(t, sandra)
			if row["employeeId"] == sandra {
				other, name = petra, w.nameOf(t, petra)
			}
			wantPartner(t, row, series["staffingPairId"], other, name, false)
		}
	})

	step("Claudia vertritt Sandra an einem Tag", func(t *testing.T) {
		petrasVisit, sandrasVisit := w.visitOf(t, krause, petra), w.visitOf(t, krause, sandra)
		if petrasVisit == nil || sandrasVisit == nil || petrasVisit["staffingPairKey"] != sandrasVisit["staffingPairKey"] {
			t.Fatalf("visits %v / %v, want one visit per carer of the same pair", petrasVisit, sandrasVisit)
		}

		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+sandrasVisit["id"].(string)+"/substitute", map[string]any{"employeeId": claudia})

		wantVisitTimes(t, w.visitOf(t, krause, claudia), "Claudia", "10:00", "12:00")
		if kept := w.visitOf(t, krause, petra); kept["id"] != petrasVisit["id"] ||
			kept["partner"].(map[string]any)["employeeId"] != claudia {
			t.Fatalf("Petra's visit = %v, want it unchanged next to Claudia", kept)
		}
	})

	// The month before: Frau Meier's visit of Petra and Sandra.
	step("Beide Kräfte checken getrennt ein und aus", func(t *testing.T) {
		desk := feldSpot{51.22, 6.78}
		petrasIn := d.petraVisits[10].start.Add(2 * time.Minute)
		sandrasIn := d.sandraVisits[10].start.Add(10 * time.Minute)
		feldSend(t, d.petra, d.petraVisits[10], "checkin", "", feldBody(petrasIn, desk)).expectStatus(t, http.StatusOK)
		if d.visit(t, d.sandraVisits[10])["actualStart"] != nil {
			t.Fatalf("Sandra's visit started with Petra's check-in")
		}
		feldSend(t, d.sandra, d.sandraVisits[10], "checkin", "", feldBody(sandrasIn, desk)).expectStatus(t, http.StatusOK)
		feldSend(t, d.petra, d.petraVisits[10], "checkout", "", feldBody(d.petraVisits[10].start.Add(2*time.Hour), desk)).expectStatus(t, http.StatusOK)
		feldSend(t, d.sandra, d.sandraVisits[10], "checkout", "", feldBody(d.sandraVisits[10].start.Add(2*time.Hour), desk)).expectStatus(t, http.StatusOK)

		for who, v := range map[string]feldVisit{"Petra": d.petraVisits[10], "Sandra": d.sandraVisits[10]} {
			if got := d.visit(t, v); got["status"] != "completed" {
				t.Fatalf("%s's visit = %v, want it completed", who, got)
			}
		}
	})

	var invoiceID string
	step("Die Rechnung zeigt die doppelte Zeit", func(t *testing.T) {
		preview := d.billable(t)
		lines, _ := preview["lines"].([]any)
		if len(lines) != 1 {
			t.Fatalf("preview = %v, want one line", preview)
		}
		line := lines[0].(map[string]any)
		price := line["unitPriceCents"].(float64)
		// Petra works 118 minutes and Sandra 110: each rounds up to quarter hours on their own.
		if !strings.HasSuffix(line["description"].(string), ", 2 Kräfte") || line["quantityMinutes"] != 120.0+120.0 ||
			line["amountCents"] != price*4 || preview["totalCents"] != price*4 {
			t.Fatalf("line = %v, want 240 minutes at %v cents an hour, named \", 2 Kräfte\"", line, price)
		}

		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": d.f.clientID, "periodStart": day(d.f.day), "periodEnd": day(d.f.day),
		}).object(t)
		invoiceID = invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
	})

	step("Der Leistungsnachweis hat zwei Zeilen mit Doppelbesetzung", func(t *testing.T) {
		text := strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/proof.pdf", nil).body)), " ")

		for _, want := range []string{d.nameOf(t, petra), d.nameOf(t, sandra), "2 Einsätze"} {
			if !strings.Contains(text, want) {
				t.Errorf("proof lacks %q:\n%s", want, text)
			}
		}
		if n := strings.Count(text, "Doppelbesetzung"); n != 2 {
			t.Errorf("proof says Doppelbesetzung %d times, want once per carer:\n%s", n, text)
		}
	})

	step("Jede Kraft hat ihre eigene Fahrt", func(t *testing.T) {
		month := d.f.day.Format("2006-01")
		for who, carer := range map[string]string{"Petra": petra, "Sandra": sandra} {
			var toClient []map[string]any
			for _, trip := range office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/trips?employeeId=%s&month=%s", carer, month), nil).items(t) {
				if trip["toLabel"] == d.f.clientName {
					toClient = append(toClient, trip)
				}
			}
			if len(toClient) != 1 || toClient[0]["amountCents"].(float64) <= 0 {
				t.Fatalf("%s has trips %v to the client, want one with mileage money", who, toClient)
			}
		}
	})
}
