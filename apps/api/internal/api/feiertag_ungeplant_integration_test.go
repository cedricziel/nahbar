package api

import (
	"strings"
	"testing"
)

// The change feiertag-ungeplanter-einsatz: a series "Nicht an Feiertagen"
// creates its visit on a holiday as unplanned instead of dropping it.

const easterWeek = "2027-03-29" // Monday: Ostermontag

// holidayFixture is a tenant with Petra (the field login's employee) and a
// Monday series at Frau Meier that skips holidays, planned on 25 March 2027, so
// the visits of 22 March, 29 March (Ostermontag) and 5 April 2027 exist.
type holidayFixture struct {
	e      *itEnv
	fx     tenantFx
	series string
}

func newHolidayFixture(t *testing.T) holidayFixture {
	t.Helper()
	e := newEnv(t)
	fx := e.newTenant(t)
	e.at("2027-03-25T10:00:00+01:00")
	series := e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"],
		assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00",
			map[string]any{"validFrom": "2027-03-22", "pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true}))["id"].(string)
	return holidayFixture{e: e, fx: fx, series: series}
}

// visitOn is the id and replan reason of the visit of the series on the day.
func (h holidayFixture) visitOn(t *testing.T, day string) (id, reason string) {
	t.Helper()
	got := h.e.scalar(t, `SELECT COALESCE((SELECT id::text || '|' || COALESCE(replan_reason, '') FROM visits
		WHERE assignment_id=$1 AND planned_start::date=$2::date ORDER BY planned_start LIMIT 1), '')`, h.series, day)
	id, reason, _ = strings.Cut(got, "|")
	return id, reason
}

func (h holidayFixture) unplanned(t *testing.T) string {
	t.Helper()
	id, reason := h.visitOn(t, easterWeek)
	if id == "" || reason != "holiday" {
		t.Fatalf("visit on Ostermontag = %q with reason %q, want an unplanned visit", id, reason)
	}
	return id
}

func TestHolidayVisitIsCreatedUnplannedAndOnlyOnTheHoliday(t *testing.T) {
	h := newHolidayFixture(t)
	for day, wantReason := range map[string]string{"2027-03-22": "", "2027-03-29": "holiday", "2027-04-05": ""} {
		id, reason := h.visitOn(t, day)
		if id == "" || reason != wantReason {
			t.Errorf("visit on %s: id %q reason %q, want a visit with reason %q", day, id, reason, wantReason)
		}
	}
	if id, _ := h.visitOn(t, "2027-03-30"); id != "" {
		t.Errorf("a replacement visit exists on 30 March: %s", id)
	}
	if got := h.e.scalar(t, `SELECT price_cents::text FROM visits WHERE id=$1`, h.unplanned(t)); got == "0" {
		t.Errorf("the unplanned visit carries no price, want the price of the service")
	}
}

func TestUnplannedVisitShowsInTheWeekAndIsCounted(t *testing.T) {
	h := newHolidayFixture(t)
	out := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+easterWeek, h.fx.Tokens["office"], nil)
	var slot map[string]any
	for _, a := range out["assignments"].([]any) {
		if s := a.(map[string]any); s["id"] == h.series {
			slot = s
		}
	}
	if slot == nil || slot["replanReason"] != "holiday" || slot["visitId"] != h.unplanned(t) || out["unplannedCount"] != 1.0 {
		t.Fatalf("week of Ostermontag: slot %v, unplannedCount %v, want the visit marked holiday and counted once", slot, out["unplannedCount"])
	}
	next := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart=2027-04-05", h.fx.Tokens["office"], nil)
	if next["unplannedCount"] != 0.0 {
		t.Errorf("week after Ostermontag counts %v unplanned visits, want 0", next["unplannedCount"])
	}
}

func TestUnplannedVisitIsNotPublishedAndStaysHiddenFromTheCarer(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	out := h.e.expect(t, 200, "POST", "/api/v1/schedule/publish", h.fx.Tokens["office"], map[string]string{"weekStart": easterWeek})
	if out["published"] != 0.0 {
		t.Errorf("publishing the week of Ostermontag published %v visits, want none", out["published"])
	}
	if got := h.e.scalar(t, `SELECT COALESCE(published_at::text, '-') FROM visits WHERE id=$1`, id); got != "-" {
		t.Errorf("unplanned visit published at %s", got)
	}
	day := h.e.expect(t, 200, "GET", "/api/v1/visits?date="+easterWeek, h.fx.Tokens["field"], nil)
	if items := day["items"].([]any); len(items) != 0 {
		t.Errorf("Petra's day plan shows %v, want nothing", items)
	}
	// Even with a publish date forced, the carer does not get it.
	h.e.exec(t, `UPDATE visits SET published_at=now() WHERE id=$1`, id)
	day = h.e.expect(t, 200, "GET", "/api/v1/visits?date="+easterWeek, h.fx.Tokens["field"], nil)
	if items := day["items"].([]any); len(items) != 0 {
		t.Errorf("Petra sees an unplanned visit once it carries a publish date: %v", items)
	}
	h.e.expect(t, 404, "GET", "/api/v1/visits/"+id, h.fx.Tokens["field"], nil)
}

func TestUnplannedVisitCountsNeitherInUtilizationNorInConflicts(t *testing.T) {
	h := newHolidayFixture(t)
	h.unplanned(t)
	items := utilizationItems(t, h.e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-03", h.fx.Tokens["pdl"], nil))
	assertNumber(t, "planned hours in March (22 March only)", items["Erika Muster"]["plannedHours"], 1)

	// A visit of the same carer may move onto the unplanned slot.
	other := h.e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end)
		VALUES ($1,$2,$3,$4,'2027-03-30 09:00','2027-03-30 10:00') RETURNING id::text`, h.fx.ID, h.fx.ClientID, h.fx.EmployeeID, h.fx.ServiceID)
	h.e.expect(t, 200, "PUT", "/api/v1/visits/"+other+"/reschedule", h.fx.Tokens["office"],
		map[string]any{"date": "2027-03-29", "startTime": "09:30", "endTime": "10:30"})
}

func TestOfficeKeepsAnUnplannedVisitOnTheHoliday(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	out := h.e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["teamlead"], map[string]string{"action": "keep"})
	if out["status"] != "planned" || out["replanReason"] != nil {
		t.Fatalf("kept visit = %v, want a normal planned visit", out)
	}
	h.e.expect(t, 200, "POST", "/api/v1/schedule/publish", h.fx.Tokens["office"], map[string]string{"weekStart": easterWeek})
	day := h.e.expect(t, 200, "GET", "/api/v1/visits?date="+easterWeek, h.fx.Tokens["field"], nil)
	if items := day["items"].([]any); len(items) != 1 {
		t.Fatalf("Petra's day plan after keep and publish = %v, want the visit", items)
	}
	items := utilizationItems(t, h.e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-03", h.fx.Tokens["pdl"], nil))
	assertNumber(t, "planned hours in March after keep", items["Erika Muster"]["plannedHours"], 2)
	if got := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+easterWeek, h.fx.Tokens["office"], nil); got["unplannedCount"] != 0.0 {
		t.Errorf("unplannedCount after keep = %v, want 0", got["unplannedCount"])
	}
}

func TestOfficeMovesAnUnplannedVisitToTuesday(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	h.e.expect(t, 200, "PUT", "/api/v1/visits/"+id+"/reschedule", h.fx.Tokens["teamlead"],
		map[string]any{"date": "2027-03-30", "startTime": "14:00", "endTime": "15:00"})
	if got := h.e.scalar(t, `SELECT COALESCE(replan_reason, '-') || ' ' || to_char(planned_start, 'YYYY-MM-DD HH24:MI') FROM visits WHERE id=$1`, id); got != "- 2027-03-30 14:00" {
		t.Errorf("moved visit = %q, want a normal visit on 30 March 14:00", got)
	}
	out := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+easterWeek, h.fx.Tokens["office"], nil)
	if out["unplannedCount"] != 0.0 {
		t.Errorf("unplannedCount after the move = %v, want 0", out["unplannedCount"])
	}
	if got := weekDays(t, h.e, h.fx.Tokens["office"], easterWeek, h.series); !sameList(stringsOfInts(got), []string{"2"}) {
		t.Errorf("series shows on weekdays %v, want only Tuesday", got)
	}
}

func TestOfficeCancelsAnUnplannedVisitWithoutAFee(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	h.e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["office"], map[string]string{"action": "cancel"})
	if got := h.e.scalar(t, `SELECT status || '|' || status_reason || '|' || short_notice::text || '|' || COALESCE(replan_reason, '-') FROM visits WHERE id=$1`, id); got != "cancelled|Feiertag|false|-" {
		t.Errorf("cancelled visit = %q, want cancelled with reason Feiertag, no short notice, no replan reason", got)
	}
	// Billing sees no outage for it.
	if got := h.e.scalar(t, `SELECT count(*)::text FROM visits v WHERE v.id=$1 AND `+billableVisit, id); got != "0" {
		t.Errorf("cancelled holiday visit is billable")
	}
	// The visit is gone from the week, not shown again as an unplanned series entry.
	out := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+easterWeek, h.fx.Tokens["office"], nil)
	if out["unplannedCount"] != 0.0 || len(weekDays(t, h.e, h.fx.Tokens["office"], easterWeek, h.series)) != 0 {
		t.Errorf("week after cancel: unplannedCount %v, series on %v, want neither", out["unplannedCount"], weekDays(t, h.e, h.fx.Tokens["office"], easterWeek, h.series))
	}
	// A later ensureVisits does not bring the visit back.
	h.e.expect(t, 200, "PUT", "/api/v1/assignments/"+h.series, h.fx.Tokens["office"],
		assignmentBody(h.fx, h.fx.EmployeeID, 1, "09:00", "10:00", map[string]any{"validFrom": "2027-03-22", "pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true, "notes": "x"}))
	if got := h.e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date='2027-03-29' AND status <> 'cancelled'`, h.series); got != "0" {
		t.Errorf("visits on Ostermontag after a series edit = %s, want none: the office cancelled it", got)
	}
}

// The office decided that the holiday visit takes place; editing the series
// later regenerates its visits, but that date stays decided: the visit is a
// normal one at the new time, not unplanned again.
// Story: planungsrhythmus: Entscheidung überlebt die Serienänderung
func TestAKeptHolidayVisitStaysDecidedWhenTheSeriesIsEdited(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	h.e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["office"], map[string]string{"action": "keep"})

	h.e.expect(t, 200, "PUT", "/api/v1/assignments/"+h.series, h.fx.Tokens["office"],
		assignmentBody(h.fx, h.fx.EmployeeID, 1, "10:00", "11:00", map[string]any{"validFrom": "2027-03-22", "pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true}))

	got := h.e.scalar(t, `SELECT status || '|' || COALESCE(replan_reason, '-') || '|' || to_char(planned_start, 'HH24:MI') FROM visits
		WHERE assignment_id=$1 AND planned_start::date=$2::date`, h.series, easterWeek)
	if got != "planned|-|10:00" {
		t.Errorf("Ostermontag after the series edit = %q, want a normal planned visit at the new time", got)
	}
	if out := h.e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+easterWeek, h.fx.Tokens["office"], nil); out["unplannedCount"] != 0.0 {
		t.Errorf("unplannedCount after the edit = %v, want 0", out["unplannedCount"])
	}
}

func TestResolvingChecksTheRoleAndTheState(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	h.e.expect(t, 403, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["field"], map[string]string{"action": "keep"})
	if _, reason := h.visitOn(t, easterWeek); reason != "holiday" {
		t.Errorf("the visit is %q after Petra's refused attempt, want it still unplanned", reason)
	}
	h.e.expect(t, 400, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["office"], map[string]string{"action": "later"})

	normal, _ := h.visitOn(t, "2027-04-05")
	out := h.e.expect(t, 409, "POST", "/api/v1/visits/"+normal+"/resolve-unplanned", h.fx.Tokens["office"], map[string]string{"action": "keep"})
	if out["message"] != "Dieser Einsatz ist bereits geplant." {
		t.Errorf("refusal = %v, want %q", out, "Dieser Einsatz ist bereits geplant.")
	}
}

func TestResolvingAnUnplannedVisitIsInTheChangeHistory(t *testing.T) {
	h := newHolidayFixture(t)
	id := h.unplanned(t)
	h.e.expect(t, 200, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", h.fx.Tokens["teamlead"], map[string]string{"action": "cancel"})
	var created, resolved bool
	for _, entry := range items(t, h.e.expect(t, 200, "GET", "/api/v1/changes?entityId="+id, h.fx.Tokens["office"], nil)) {
		if entry["action"] == "unplanned_cancel" && entry["actorName"] == "teamlead" {
			resolved = true
		}
		for _, c := range append([]any{entry}, asList(entry["changes"])...) {
			change := c.(map[string]any)
			if change["op"] == "create" && change["entityId"] == id {
				created = true
			}
		}
	}
	if !created || !resolved {
		t.Errorf("history of the visit: created %v, resolved %v, want the creation and the cancel by teamlead", created, resolved)
	}
}

func asList(v any) []any { l, _ := v.([]any); return l }
