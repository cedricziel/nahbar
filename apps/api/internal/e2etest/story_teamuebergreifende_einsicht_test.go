//go:build e2e

package e2etest

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// insightWorld is two teams of the E2E tenant: Nicole leads Team Nord, Sandra
// works in Team Süd. Sandra has a visit for Frau Lange, who nobody else serves.
// The team names are new for every run, so no demo or earlier E2E employee
// shares a team with them.
type insightWorld struct {
	*planWorld
	nord, sued      string
	nicole          *session
	nicoleEmployee  string
	sandra          string
	sandraName      string
	lange           map[string]any
	sandrasVisit    map[string]any
	ownClient       map[string]any
	nicolesOwnVisit map[string]any
}

func newInsightWorld(t *testing.T) *insightWorld {
	t.Helper()
	w := &insightWorld{planWorld: newPlanWorld(t)}
	run := strings.ToLower(rand.Text()[:8])
	w.nord, w.sued = e2ePrefix+" Nord "+run, e2ePrefix+" Süd "+run
	w.nicoleEmployee, w.sandra = w.employee(t, w.nord), w.employee(t, w.sued)
	w.nicole = storyLoginAs(t, w.office, "teamlead", w.nicoleEmployee, "")
	w.sandraName = w.employeeName(t, w.sandra)
	w.lange, w.ownClient = w.client(t), w.client(t)
	w.sandrasVisit = w.plan(t, w.lange["id"].(string), w.sandra, "09:00", "10:00")
	w.nicolesOwnVisit = w.plan(t, w.ownClient["id"].(string), w.nicoleEmployee, "11:00", "12:00")
	return w
}

func (w *insightWorld) employeeName(t *testing.T, id string) string {
	t.Helper()
	e := w.office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)
	return e["firstName"].(string) + " " + e["lastName"].(string)
}

func (w *insightWorld) week() string { return day(mondayOf(w.day)) }

func (w *insightWorld) month() string { return w.day.Format("2006-01") }

// absence files an absence of the employee on w.day and cancels it when the test ends.
func (w *insightWorld) absence(t *testing.T, employeeID, kind string) map[string]any {
	t.Helper()
	absence := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
		"employeeId": employeeID, "type": kind, "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
	}).object(t)
	t.Cleanup(func() {
		w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absence["id"].(string)+"/cancel", map[string]any{})
	})
	return absence
}

// ids collects the id field of the items.
func idsOfItems(items []map[string]any, key string) map[string]bool {
	out := map[string]bool{}
	for _, item := range items {
		if v, ok := item[key].(string); ok {
			out[v] = true
		}
	}
	return out
}

// Scenarios of openspec/changes/teamuebergreifende-einsicht: the team lead reads all teams and changes only their own.
func TestStoriesTeamuebergreifendeEinsicht(t *testing.T) {
	// Story: teamuebergreifende-einsicht: Dienstplan eines anderen Teams ansehen
	t.Run("Dienstplan eines anderen Teams ansehen", func(t *testing.T) {
		w := newInsightWorld(t)

		week := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+w.week(), nil).object(t)

		var sandra map[string]any
		for _, e := range week["employees"].([]any) {
			if e.(map[string]any)["id"] == w.sandra {
				sandra = e.(map[string]any)
			}
		}
		if sandra == nil || sandra["team"] != w.sued {
			t.Fatalf("schedule employees lack Sandra of %s: %v", w.sued, week["employees"])
		}
		for _, a := range week["assignments"].([]any) {
			a := a.(map[string]any)
			if a["employeeId"] == w.sandra {
				if a["startTime"] != "09:00" || a["clientName"] == "" || a["serviceName"] == "" || a["clientId"] != w.lange["id"] {
					t.Fatalf("Sandra's entry lacks time, client or service: %v", a)
				}
				return
			}
		}
		t.Fatalf("schedule of the week shows no entry of Sandra: %v", week["assignments"])
	})

	// Story: teamuebergreifende-einsicht: Einsatz eines anderen Teams öffnen
	t.Run("Einsatz eines anderen Teams öffnen", func(t *testing.T) {
		w := newInsightWorld(t)

		listed := idsOfItems(w.visits(t, w.nicole), "id")
		visit := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/visits/"+w.sandrasVisit["id"].(string), nil).object(t)

		if !listed[w.sandrasVisit["id"].(string)] || !listed[w.nicolesOwnVisit["id"].(string)] {
			t.Fatalf("visit list %v lacks a visit of one of the two teams", listed)
		}
		if visit["employeeId"] != w.sandra || visit["status"] != "planned" || visit["plannedStart"] == "" ||
			visit["clientName"] != w.lange["firstName"].(string)+" "+w.lange["lastName"].(string) || visit["serviceName"] == "" {
			t.Fatalf("visit of Team Süd = %v, want time, client, service and status", visit)
		}
	})

	// Story: teamuebergreifende-einsicht: Urlaubskalender aller Teams
	t.Run("Urlaubskalender aller Teams", func(t *testing.T) {
		w := newInsightWorld(t)
		vacation := w.absence(t, w.sandra, "vacation")
		w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+vacation["id"].(string)+"/approve", map[string]any{})

		calendar := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t)
		affected := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/absences/"+vacation["id"].(string)+"/affected-visits", nil).items(t)

		if got := idsOfItems(calendar, "id"); !got[vacation["id"].(string)] {
			t.Fatalf("calendar of %s lacks Sandra's vacation", w.month())
		}
		if got := idsOfItems(affected, "id"); !got[w.sandrasVisit["id"].(string)] {
			t.Fatalf("affected visits %v lack Sandra's visit", affected)
		}
	})

	// Story: teamuebergreifende-einsicht: Mitarbeitende und Kunden aller Teams
	t.Run("Mitarbeitende und Kunden aller Teams", func(t *testing.T) {
		w := newInsightWorld(t)

		employees := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/employees?team="+url.QueryEscape(w.sued), nil).items(t)
		query := url.Values{"query": {w.lange["lastName"].(string)}}.Encode()
		clients := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/clients?"+query, nil).items(t)

		if got := idsOfItems(employees, "id"); !got[w.sandra] {
			t.Fatalf("employees of %s: %v, want Sandra", w.sued, employees)
		}
		if got := idsOfItems(clients, "id"); !got[w.lange["id"].(string)] {
			t.Fatalf("clients matching Frau Lange: %v", clients)
		}
		w.nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+w.sandra, nil)
		w.nicole.must(t, http.StatusOK, "GET", "/api/v1/clients/"+w.lange["id"].(string), nil)
	})

	// Story: teamuebergreifende-einsicht: Offener Bedarf aller Teams
	t.Run("Offener Bedarf aller Teams", func(t *testing.T) {
		w := newInsightWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.sandra, start: "13:00", end: "14:30", weekday: isoWeekday(w.day)})

		entry := openEntry(t, w.nicole, w.demandWeek(), id)

		wantCoverage(t, entry, 1, 2, 90, 180.0)
	})

	// Story: teamuebergreifende-einsicht: Übersicht und Auslastung eines anderen Teams
	t.Run("Übersicht und Auslastung eines anderen Teams", func(t *testing.T) {
		w := newInsightWorld(t)
		w.absence(t, w.sandra, "sick")
		team := url.QueryEscape(w.sued)

		dashboard := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/dashboard?month="+w.month()+"&team="+team, nil).object(t)
		utilization := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/utilization?month="+w.month()+"&team="+team, nil).object(t)
		drilldown := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/utilization/"+w.sandra+"?month="+w.month(), nil).object(t)

		if dashboard["activeEmployees"] != 1.0 {
			t.Fatalf("dashboard of %s: %v, want Sandra only", w.sued, dashboard)
		}
		if teams := dashboard["teams"].([]any); !containsAny(teams, w.sued) || !containsAny(teams, w.nord) {
			t.Fatalf("team options %v lack %s or %s", teams, w.nord, w.sued)
		}
		items := utilization["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["name"] != w.sandraName {
			t.Fatalf("utilization of %s: %v, want Sandra only", w.sued, items)
		}
		if got := idsOfItems(asMaps(drilldown["visits"]), "id"); !got[w.sandrasVisit["id"].(string)] || len(drilldown["absences"].([]any)) != 1 {
			t.Fatalf("drilldown of Sandra: %v, want her visit and her absence", drilldown)
		}
	})

	// "Eigenes Team ist vorausgewählt" is an app scenario: apps/app/test/team_insight_test.dart.

	// Story: teamuebergreifende-einsicht: Fremde Serie nur lesen
	t.Run("Fremde Serie nur lesen", func(t *testing.T) {
		w := newInsightWorld(t)
		var foreign map[string]any
		for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
			if a["employeeId"] == w.sandra && a["clientId"] == w.lange["id"] {
				foreign = a
			}
		}
		if foreign == nil {
			t.Fatal("the series of Sandra is missing")
		}
		path := "/api/v1/assignments/" + foreign["id"].(string)
		body := map[string]any{
			"clientId": foreign["clientId"], "employeeId": foreign["employeeId"], "serviceTypeId": foreign["serviceTypeId"],
			"weekday": foreign["weekday"], "startTime": "13:00", "endTime": "14:00",
			"validFrom": foreign["validFrom"], "validTo": foreign["validTo"], "active": true,
		}

		if res := w.nicole.send(t, "PUT", path, body, nil); !denied(res.status) {
			t.Fatalf("PUT of Sandra's series by Nicole: status %d, want 403 or 404: %s", res.status, res.body)
		}
		if res := w.nicole.send(t, "DELETE", path, nil, nil); !denied(res.status) {
			t.Fatalf("DELETE of Sandra's series by Nicole: status %d, want 403 or 404: %s", res.status, res.body)
		}
		if res := w.nicole.send(t, "POST", path+"/split", map[string]any{"from": day(w.day)}, nil); !denied(res.status) {
			t.Fatalf("split of Sandra's series by Nicole: status %d, want 403 or 404: %s", res.status, res.body)
		}
		demandClient := w.demandClient(t, "active", 1, 1, 60)
		if res := w.nicole.send(t, "POST", careSeriesPath(demandClient), w.careSeriesBody(w.sandra, "08:00", 2), nil); !denied(res.status) {
			t.Fatalf("care series for Sandra by Nicole: status %d, want 403 or 404: %s", res.status, res.body)
		}

		var after map[string]any
		for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
			if a["id"] == foreign["id"] {
				after = a
			}
		}
		if after == nil || after["startTime"] != "09:00" || after["endTime"] != "10:00" || after["active"] != true {
			t.Fatalf("Sandra's series after Nicole's attempts: %v, want 09:00-10:00 and active", after)
		}
		if got := idsOfItems(w.visits(t, w.office), "id"); !got[w.sandrasVisit["id"].(string)] {
			t.Fatal("Sandra's visit disappeared after Nicole's attempts")
		}
		// Planning for the own team still works.
		own := w.nicole.send(t, "POST", "/api/v1/assignments", map[string]any{
			"clientId": w.ownClient["id"], "employeeId": w.nicoleEmployee, "serviceTypeId": w.serviceID,
			"weekday": isoWeekday(w.day), "startTime": "14:00", "endTime": "15:00",
			"validFrom": day(w.day), "validTo": day(w.day), "active": true, "notes": e2ePrefix,
		}, nil)
		if own.status != http.StatusCreated {
			t.Fatalf("Nicole plans in her own team: status %d: %s", own.status, own.body)
		}
		t.Cleanup(func() {
			w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+own.object(t)["id"].(string), nil)
		})
	})

	// Story: teamuebergreifende-einsicht: Keine Vertretung in einem anderen Team
	t.Run("Keine Vertretung in einem anderen Team", func(t *testing.T) {
		w := newInsightWorld(t)
		visit := w.sandrasVisit["id"].(string)

		res := w.nicole.send(t, "POST", "/api/v1/visits/"+visit+"/substitute", map[string]any{"employeeId": w.nicoleEmployee}, nil)
		if !denied(res.status) {
			t.Fatalf("Nicole substitutes Sandra's visit: status %d, want 403 or 404: %s", res.status, res.body)
		}
		resched := w.nicole.send(t, "PUT", "/api/v1/visits/"+visit+"/reschedule",
			map[string]any{"date": day(w.day), "startTime": "15:00", "endTime": "16:00"}, nil)
		if !denied(resched.status) {
			t.Fatalf("Nicole reschedules Sandra's visit: status %d, want 403 or 404: %s", resched.status, resched.body)
		}
		got := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visit, nil).object(t)
		if got["employeeId"] != w.sandra || got["status"] != "planned" {
			t.Fatalf("Sandra's visit after Nicole's attempts: %v, want Sandra and planned", got)
		}
		// Reading the visit stays possible.
		w.nicole.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visit, nil)
	})

	// Story: teamuebergreifende-einsicht: Fremden Urlaubsantrag sehen, nicht freigeben
	t.Run("Fremden Urlaubsantrag sehen, nicht freigeben", func(t *testing.T) {
		w := newInsightWorld(t)
		vacation := w.absence(t, w.sandra, "vacation")
		id := vacation["id"].(string)
		suedLead := storyLoginAs(t, w.office, "teamlead", w.employee(t, w.sued), "")

		if got := idsOfItems(w.nicole.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t), "id"); !got[id] {
			t.Fatalf("Nicole does not see Sandra's request in %s", w.month())
		}
		for _, action := range []string{"approve", "reject"} {
			if res := w.nicole.send(t, "POST", "/api/v1/absences/"+id+"/"+action, map[string]any{"reason": "nein"}, nil); !denied(res.status) {
				t.Fatalf("Nicole %ss Sandra's request: status %d, want 403 or 404: %s", action, res.status, res.body)
			}
		}
		for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t) {
			if a["id"] == id && a["status"] != "requested" {
				t.Fatalf("Sandra's request is %v after Nicole's attempts, want requested", a["status"])
			}
		}
		suedLead.must(t, http.StatusOK, "POST", "/api/v1/absences/"+id+"/approve", map[string]any{})
	})

	// Story: mitarbeiterverwaltung: Teamleitung sieht fremdes Team
	t.Run("Teamleitung sieht fremdes Team", func(t *testing.T) {
		w := newInsightWorld(t)
		vacation := w.absence(t, w.sandra, "vacation")
		id := vacation["id"].(string)

		opened := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/employees/"+w.sandra, nil).object(t)
		if opened["id"] != w.sandra || opened["team"] != w.sued {
			t.Fatalf("Nicole opened %v, want Sandra of %s", opened, w.sued)
		}
		if res := w.nicole.send(t, "POST", "/api/v1/absences/"+id+"/approve", map[string]any{}, nil); res.status != http.StatusForbidden {
			t.Fatalf("Nicole approves Sandra's vacation: status %d: %s, want 403", res.status, res.body)
		}

		// The same goes for Sandra's travel statement, once it is submitted.
		owner, ctx, me := ownerPool(t), context.Background(), w.office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		var trip string
		if err := owner.QueryRow(ctx, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, distance_source, rate_cents, amount_cents, status)
			VALUES ($1,$2,$3,'Büro','Kunde',4.2,'routing',30,126,'complete') RETURNING id::text`, me["tenantId"], w.sandra, day(w.day)).Scan(&trip); err != nil {
			t.Fatal(err)
		}
		statement := w.office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate", map[string]any{"employeeId": w.sandra, "month": w.month()}).object(t)["id"].(string)
		t.Cleanup(func() {
			_, _ = owner.Exec(ctx, `DELETE FROM trips WHERE id = $1`, trip)
			_, _ = owner.Exec(ctx, `DELETE FROM travel_statements WHERE id = $1`, statement)
			deleteHistory(t, owner, trip)
			deleteHistory(t, owner, statement)
		})
		w.office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+statement+"/submit", nil)
		if res := w.nicole.send(t, "POST", "/api/v1/travel-statements/"+statement+"/approve", nil, nil); res.status != http.StatusForbidden {
			t.Fatalf("Nicole approves Sandra's travel statement: status %d: %s, want 403", res.status, res.body)
		}
		for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t) {
			if a["id"] == id && a["status"] != "requested" {
				t.Fatalf("Sandra's vacation is %v after Nicole's attempt, want requested", a["status"])
			}
		}
	})

	// Story: teamuebergreifende-einsicht: Fahrten bleiben im eigenen Team
	// Story: teamuebergreifende-einsicht: Anhänge fremder Einsätze bleiben verborgen
	t.Run("Fahrten und Anhänge bleiben im eigenen Team", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		desk := feldSpot{51.22, 6.78}
		suffix := strings.ToLower(rand.Text()[:8])
		f := newFeldFixtureIn(t, office, desk, feldSpot{51.20, 6.75}, e2ePrefix+" Süd "+suffix)
		f.plan(t, 9)
		visit := f.visits[9]
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+visit.id+"/checkin", feldBody(visit.start, desk))
		wav := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 28)...)
		if up := feldUpload(t, office, visit, "sprachmemo.wav", wav, "e2e-"+f.run+"-voice"); up.status != http.StatusCreated {
			t.Fatalf("upload to the visit of Team Süd: status %d: %s", up.status, up.body)
		}
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+visit.id+"/checkout", feldBody(visit.start.Add(time.Hour), desk))
		month := f.day.Format("2006-01")
		trips := office.must(t, http.StatusOK, "GET", "/api/v1/trips?employeeId="+f.employeeID+"&month="+month, nil).items(t)
		if len(trips) == 0 {
			t.Fatal("the check-in of the visit created no trip to hide")
		}
		office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate", map[string]any{"employeeId": f.employeeID, "month": month})
		nicoleEmployee := newPlanWorldEmployee(t, office, e2ePrefix+" Nord "+suffix, f.day)
		nicole := storyLoginAs(t, office, "teamlead", nicoleEmployee, "")

		openedVisit := nicole.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visit.id, nil).object(t)
		attachments := nicole.send(t, "GET", "/api/v1/visits/"+visit.id+"/attachments", nil, nil)
		ownTrips := nicole.must(t, http.StatusOK, "GET", "/api/v1/trips?month="+month, nil).items(t)
		statements := nicole.must(t, http.StatusOK, "GET", "/api/v1/travel-statements", nil).items(t)
		corrections := nicole.send(t, "GET", "/api/v1/trips/"+trips[0]["id"].(string)+"/corrections", nil, nil)

		if openedVisit["status"] == "" || openedVisit["plannedStart"] == "" || openedVisit["clientName"] != f.clientName || openedVisit["serviceName"] == "" {
			t.Fatalf("visit of Team Süd = %v, want time, client, service and status", openedVisit)
		}
		if !denied(attachments.status) {
			t.Fatalf("attachment list of a visit of Team Süd: status %d: %s, want 403 or 404", attachments.status, attachments.body)
		}
		for _, trip := range ownTrips {
			if trip["employeeId"] == f.employeeID {
				t.Fatalf("Nicole's trips show Sandra's: %v", trip)
			}
		}
		for _, statement := range statements {
			if statement["employeeId"] == f.employeeID {
				t.Fatalf("Nicole's travel statements show Sandra's: %v", statement)
			}
		}
		if !denied(corrections.status) {
			t.Fatalf("trip of Team Süd: status %d, want 403 or 404", corrections.status)
		}
	})

	// Story: teamuebergreifende-einsicht: PDL sieht und plant alle Teams
	t.Run("PDL sieht und plant alle Teams", func(t *testing.T) {
		w := newInsightWorld(t)
		pdl := storyLoginAs(t, w.office, "pdl", w.employee(t, w.nord), "")
		body := map[string]any{
			"clientId": w.ownClient["id"], "employeeId": w.sandra, "serviceTypeId": w.serviceID,
			"weekday": isoWeekday(w.day), "startTime": "14:00", "endTime": "15:00",
			"validFrom": day(w.day), "validTo": day(w.day), "active": true, "notes": e2ePrefix,
		}

		created := pdl.must(t, http.StatusCreated, "POST", "/api/v1/assignments", body).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+created["id"].(string), nil)
			for _, v := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+w.ownClient["id"].(string), nil).items(t) {
				if v["status"] == "planned" {
					w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
		})
		week := pdl.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+w.week(), nil).object(t)

		if created["employeeId"] != w.sandra {
			t.Fatalf("series of the PDL = %v, want Sandra's", created)
		}
		nord := false
		for _, e := range week["employees"].([]any) {
			nord = nord || e.(map[string]any)["team"] == w.nord
		}
		if !nord {
			t.Fatalf("the PDL's schedule lacks Team Nord: %v", week["employees"])
		}
	})

	// Story: teamuebergreifende-einsicht: Betreuungskraft sieht nur Eigenes
	t.Run("Betreuungskraft sieht nur Eigenes", func(t *testing.T) {
		w := newInsightWorld(t)
		petraID := w.employee(t, w.sued)
		petrasVisit := w.plan(t, w.ownClient["id"].(string), petraID, "15:00", "16:00")
		petra := storyLoginAs(t, w.office, "field", petraID, "")
		ownAbsence, foreignAbsence := w.absence(t, petraID, "vacation"), w.absence(t, w.sandra, "vacation")
		w.publish(t, w.office)

		visits := idsOfItems(w.visits(t, petra), "id")
		absences := idsOfItems(petra.must(t, http.StatusOK, "GET", "/api/v1/absences?month="+w.month(), nil).items(t), "id")

		if len(visits) != 1 || !visits[petrasVisit["id"].(string)] {
			t.Fatalf("Petra's visits %v, want only %v", visits, petrasVisit["id"])
		}
		if len(absences) != 1 || !absences[ownAbsence["id"].(string)] || absences[foreignAbsence["id"].(string)] {
			t.Fatalf("Petra's absences %v, want only her own %v", absences, ownAbsence["id"])
		}
		petra.must(t, http.StatusForbidden, "GET", "/api/v1/schedule?weekStart="+w.week(), nil)
		petra.must(t, http.StatusForbidden, "GET", "/api/v1/visits/"+w.sandrasVisit["id"].(string), nil)
	})
}

func denied(status int) bool { return status == http.StatusForbidden || status == http.StatusNotFound }

func containsAny(values []any, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func asMaps(raw any) []map[string]any {
	list, _ := raw.([]any)
	out := make([]map[string]any, 0, len(list))
	for _, v := range list {
		out = append(out, v.(map[string]any))
	}
	return out
}

// newPlanWorldEmployee creates an E2E employee of the team and deactivates them
// when the test finishes.
func newPlanWorldEmployee(t *testing.T, office *session, team string, start time.Time) string {
	t.Helper()
	w := &planWorld{office: office, day: start}
	return w.employee(t, team)
}
