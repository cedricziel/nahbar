package api

import (
	"testing"
	"time"
)

func visitIDs(out map[string]any) map[string]bool {
	ids := map[string]bool{}
	for _, item := range out["items"].([]any) {
		ids[item.(map[string]any)["id"].(string)] = true
	}
	return ids
}

func TestAbsenceAffectedVisitsListsLivePlannedVisitsInThePeriod(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, field := fx.Tokens["office"], fx.Tokens["field"]
	day := func(d int) time.Time { return time.Date(2028, 7, d, 9, 0, 0, 0, time.UTC) }

	planned := e.addVisit(t, fx, fx.ClientID, "planned", day(4), 60)
	inLastDay := e.addVisit(t, fx, fx.ClientID, "planned", day(7).Add(7*time.Hour), 60)
	e.addVisit(t, fx, fx.ClientID, "cancelled", day(5), 60)
	e.addVisit(t, fx, fx.ClientID, "completed", day(5), 60)
	e.addVisit(t, fx, fx.ClientID, "planned", day(3), 60)  // day before
	e.addVisit(t, fx, fx.ClientID, "planned", day(10), 60) // day after
	other := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `UPDATE visits SET employee_id=$1 WHERE id=$2`, other, e.addVisit(t, fx, fx.ClientID, "planned", day(4), 60))

	req := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-04", "2028-07-07"))
	path := "/api/v1/absences/" + req["id"].(string) + "/affected-visits"

	out := e.expect(t, 200, "GET", path, office, nil)
	ids := visitIDs(out)
	if out["total"] != 2.0 || !ids[planned] || !ids[inLastDay] {
		t.Fatalf("affected visits %v, want %s and %s", out, planned, inLastDay)
	}
	first := out["items"].([]any)[0].(map[string]any)
	if first["id"] != planned || first["clientName"] != "Karl Kunde" || first["serviceName"] != "Einzelbetreuung" ||
		first["status"] != "planned" || first["plannedStart"] == nil || first["plannedEnd"] == nil {
		t.Fatalf("visit lacks the fields the planner needs: %v", first)
	}

	// Field staff only know visits that were published to them, like in the visit list.
	if own := e.expect(t, 200, "GET", path, field, nil); own["total"] != 0.0 {
		t.Fatalf("draft visits leak to the requester: %v", own)
	}
	e.exec(t, `UPDATE visits SET published_at=now() WHERE id=$1`, planned)
	own := e.expect(t, 200, "GET", path, field, nil)
	if ids := visitIDs(own); own["total"] != 1.0 || !ids[planned] {
		t.Fatalf("own request %v, want only the published %s", own, planned)
	}

	// A decided absence that no longer blocks the employee affects nothing.
	e.expect(t, 200, "POST", "/api/v1/absences/"+req["id"].(string)+"/reject", office, nil)
	if out := e.expect(t, 200, "GET", path, office, nil); out["total"] != 0.0 {
		t.Fatalf("rejected absence still reports %v", out)
	}
}

// The planned day is the calendar day of the service's time zone, whatever the database session zone.
func TestAbsenceAffectedVisitsUseServiceDays(t *testing.T) {
	for _, name := range serviceZones {
		t.Run(name, func(t *testing.T) {
			useZone(t, name)
			e := newEnv(t)
			fx := e.newTenant(t)
			atLocal := func(day, hour, minute int) time.Time {
				return time.Date(2028, 7, day, hour, minute, 0, 0, time.Local)
			}
			earlyFirstDay := e.addVisit(t, fx, fx.ClientID, "planned", atLocal(4, 0, 30), 30)
			lateLastDay := e.addVisit(t, fx, fx.ClientID, "planned", atLocal(5, 23, 30), 30)
			e.addVisit(t, fx, fx.ClientID, "planned", atLocal(3, 23, 30), 30)
			e.addVisit(t, fx, fx.ClientID, "planned", atLocal(6, 0, 30), 30)

			req := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["field"], vac("2028-07-04", "2028-07-05"))
			out := e.expect(t, 200, "GET", "/api/v1/absences/"+req["id"].(string)+"/affected-visits", fx.Tokens["office"], nil)
			if ids := visitIDs(out); out["total"] != 2.0 || !ids[earlyFirstDay] || !ids[lateLastDay] {
				t.Fatalf("affected visits %v, want the first and last day of the service zone only", out)
			}
		})
	}
}

// Story: urlaubsplanung: Konflikte einer anderen Teamleitung
func TestAbsenceAffectedVisitsAccessRules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	teamB := e.addEmployee(t, fx.ID, "Team B")
	e.addVisit(t, fx, fx.ClientID, "planned", time.Date(2028, 7, 4, 9, 0, 0, 0, time.UTC), 60)

	own := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["field"], vac("2028-07-04", "2028-07-05"))
	foreign := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["office"],
		absenceBody{"type": "vacation", "employeeId": teamB, "startDate": "2028-07-04", "endDate": "2028-07-05"})
	ownPath := "/api/v1/absences/" + own["id"].(string) + "/affected-visits"
	foreignPath := "/api/v1/absences/" + foreign["id"].(string) + "/affected-visits"

	e.expect(t, 200, "GET", ownPath, fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "GET", foreignPath, fx.Tokens["pdl"], nil)
	// A team lead reads the conflicts of every team but decides only for the own
	// team; field staff stay within their own absences.
	e.expect(t, 200, "GET", foreignPath, fx.Tokens["teamlead"], nil)
	e.expect(t, 403, "POST", "/api/v1/absences/"+foreign["id"].(string)+"/approve", fx.Tokens["teamlead"], nil)
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, foreign["id"].(string)); got != "requested" {
		t.Fatalf("the absence of another team is %s after the team lead's approval", got)
	}
	e.expect(t, 403, "GET", foreignPath, fx.Tokens["field"], nil)
	e.expect(t, 403, "GET", ownPath, fx.Tokens["client"], nil)
	e.expect(t, 400, "GET", "/api/v1/absences/not-an-id/affected-visits", fx.Tokens["office"], nil)
	e.expect(t, 404, "GET", "/api/v1/absences/00000000-0000-0000-0000-000000000000/affected-visits", fx.Tokens["office"], nil)

	// Another tenant cannot see the absence at all.
	stranger := e.newTenant(t)
	e.expect(t, 404, "GET", ownPath, stranger.Tokens["office"], nil)
}
