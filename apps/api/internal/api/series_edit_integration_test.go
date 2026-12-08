package api

import (
	"testing"
	"time"
)

// changedSeries is a weekly Monday series starting next week whose first three
// visits were changed one by one: substituted, moved and checked in.
type changedSeries struct {
	monday                      time.Time
	body                        map[string]any
	series, substitute          string
	substituted, moved, started string
}

func (cs changedSeries) week(n int) time.Time { return cs.monday.AddDate(0, 0, 7*n) }
func (cs changedSeries) day(n int) string     { return cs.week(n).Format("2006-01-02") }

func newChangedSeries(t *testing.T, e *itEnv, fx tenantFx) changedSeries {
	t.Helper()
	office := fx.Tokens["office"]
	cs := changedSeries{monday: mondayOf(time.Now()).AddDate(0, 0, 7)}
	cs.body = assignmentBody(fx, fx.EmployeeID, 1, "08:00", "09:00", map[string]any{"validFrom": cs.day(0)})
	cs.series = e.expect(t, 201, "POST", "/api/v1/assignments", office, cs.body)["id"].(string)
	visit := func(n int) string { return scheduleSlot(t, e, office, cs.week(n), cs.series)["visitId"].(string) }
	cs.substituted, cs.moved, cs.started = visit(0), visit(1), visit(2)

	cs.substitute = e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 200, "POST", "/api/v1/visits/"+cs.substituted+"/substitute", office, map[string]string{"employeeId": cs.substitute})
	e.expect(t, 200, "PUT", "/api/v1/visits/"+cs.moved+"/reschedule", office,
		map[string]any{"date": cs.week(1).AddDate(0, 0, 3).Format("2006-01-02"), "startTime": "10:00", "endTime": "11:00"})
	e.exec(t, `UPDATE visits SET actual_start=planned_start WHERE id=$1`, cs.started)
	return cs
}

// assertKept checks that the three changed visits still carry their changes.
func (cs changedSeries) assertKept(t *testing.T, e *itEnv) {
	t.Helper()
	if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, cs.substituted); got != cs.substitute {
		t.Errorf("substituted visit now with %s, want %s", got, cs.substitute)
	}
	if got := e.scalar(t, `SELECT to_char(planned_start,'HH24:MI') || ' ' || rescheduled_from::text FROM visits WHERE id=$1`, cs.moved); got != "10:00 "+cs.day(1) {
		t.Errorf("moved visit = %s", got)
	}
	if got := e.scalar(t, `SELECT (actual_start IS NOT NULL)::text FROM visits WHERE id=$1`, cs.started); got != "true" {
		t.Errorf("started visit lost its check-in: %s", got)
	}
}

// Saving a series regenerates its untouched planned visits only; a visit that
// was substituted, moved or started keeps its state, also when the series ends
// before it.
// Story: dienstplanung: Serie beenden
// Story: dienstplanung: Serie mit einzeln geänderten Terminen bearbeiten
func TestSeriesEditKeepsIndividuallyChangedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	cs := newChangedSeries(t, e, fx)
	body, series, substitute, substituted, day := cs.body, cs.series, cs.substitute, cs.substituted, cs.day

	kept := func(t *testing.T) {
		t.Helper()
		cs.assertKept(t, e)
		if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date < $2::date`, series, day(3)); got != "3" {
			t.Errorf("visits in the first three weeks: %s, want 3", got)
		}
	}

	t.Run("a new time regenerates only untouched visits", func(t *testing.T) {
		body["startTime"], body["endTime"] = "08:30", "09:30"
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if slot := scheduleSlot(t, e, office, cs.week(0), series); slot["visitId"] != substituted || slot["employeeId"] != substitute {
			t.Errorf("week slot of the substituted visit = %v", slot)
		}
		if got := e.scalar(t, `SELECT COALESCE(string_agg(to_char(planned_start,'HH24:MI'), ','), '') FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`,
			series, day(3)); got != "08:30" {
			t.Errorf("untouched visit starts at %s, want 08:30", got)
		}
	})

	t.Run("a billed visit keeps its time", func(t *testing.T) {
		invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
			VALUES ($1,$2,CURRENT_DATE,CURRENT_DATE,'draft',0,0) RETURNING id::text`, fx.ID, fx.ClientID)
		billed := e.scalar(t, `SELECT id::text FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`, series, day(3))
		e.exec(t, `UPDATE visits SET invoice_id=$2 WHERE id=$1`, billed, invoice)
		body["startTime"], body["endTime"] = "09:00", "10:00"
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		if got := e.scalar(t, `SELECT to_char(planned_start,'HH24:MI') || ' ' || (invoice_id IS NOT NULL)::text FROM visits WHERE id=$1`, billed); got != "08:30 true" {
			t.Errorf("billed visit = %q, want it kept at 08:30", got)
		}
		kept(t)
	})

	t.Run("a new weekday leaves weeks with a kept visit alone", func(t *testing.T) {
		body["weekday"] = 4
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if slot := scheduleSlot(t, e, office, cs.week(0), series); slot["visitId"] != substituted || slot["weekday"] != 1.0 {
			t.Errorf("week slot of the substituted visit = %v", slot)
		}
	})

	t.Run("ending the series keeps the changed visits after its end", func(t *testing.T) {
		body["validTo"] = day(0)
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND invoice_id IS NULL AND planned_start::date >= $2::date`, series, day(3)); got != "0" {
			t.Errorf("untouched visits after the new end: %s, want 0", got)
		}
	})
}

// After an exit the series ends on the exit day and its later visits wait for a
// substitute; saving the series again must not remove them.
func TestSeriesEditAfterExitKeepsVisitsNeedingSubstitute(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	exit := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	body := assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil)
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)
	afterExit := func() string {
		return e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND status='planned' AND `+afterExitSQL("planned_start", "$2::date"), series, exit)
	}
	want := afterExit()
	if want == "0" {
		t.Fatal("fixture has no planned visits after the exit")
	}

	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"exitDate": exit})
	body["validTo"], body["notes"] = exit, "Schlüssel beim Nachbarn"
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)

	if got := afterExit(); got != want {
		t.Errorf("planned visits after the exit: %s, want %s", got, want)
	}
}

// Removing or deactivating a series drops its untouched future visits but keeps
// the ones changed one by one, and the week plan still shows them.
// Story: dienstplanung: Serie löschen oder deaktivieren
func TestSeriesRemovalKeepsIndividuallyChangedVisits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove func(t *testing.T, e *itEnv, office string, cs changedSeries)
	}{
		{"delete", func(t *testing.T, e *itEnv, office string, cs changedSeries) {
			e.expect(t, 204, "DELETE", "/api/v1/assignments/"+cs.series, office, nil)
		}},
		{"deactivate", func(t *testing.T, e *itEnv, office string, cs changedSeries) {
			cs.body["active"] = false
			e.expect(t, 200, "PUT", "/api/v1/assignments/"+cs.series, office, cs.body)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			fx := e.newTenant(t)
			office := fx.Tokens["office"]
			cs := newChangedSeries(t, e, fx)

			tc.remove(t, e, office, cs)

			cs.assertKept(t, e)
			if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1`, cs.series); got != "3" {
				t.Errorf("visits left: %s, want the 3 changed ones", got)
			}
			if slot := scheduleSlot(t, e, office, cs.week(0), cs.series); slot["visitId"] != cs.substituted {
				t.Errorf("week slot of the substituted visit = %v", slot)
			}
		})
	}
}

// Splitting a series from a date ends it the day before and continues with a
// new series that takes over the later visits: untouched ones follow the new
// rhythm, changed ones keep their change.
// Story: dienstplanung: Serie ab einem Datum ändern
func TestSplitSeries(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	cs := newChangedSeries(t, e, fx)
	split := func(body map[string]any) (int, map[string]any) {
		return e.call(t, "POST", "/api/v1/assignments/"+cs.series+"/split", office, body)
	}

	t.Run("refuses a date outside the series", func(t *testing.T) {
		for _, from := range []string{cs.day(0), time.Now().AddDate(0, 0, -1).Format("2006-01-02"), "morgen"} {
			if status, out := split(map[string]any{"from": from}); status != 400 {
				t.Errorf("split from %s = %d %v, want 400", from, status, out)
			}
		}
	})

	t.Run("refuses a conflicting new series", func(t *testing.T) {
		if status, out := split(map[string]any{"from": cs.day(1), "startTime": "10:00", "endTime": "09:00"}); status != 409 {
			t.Errorf("split with end before start = %d %v, want 409", status, out)
		}
	})

	from := cs.day(1)
	out := e.expect(t, 201, "POST", "/api/v1/assignments/"+cs.series+"/split", office,
		map[string]any{"from": from, "startTime": "14:00", "endTime": "15:00", "notes": "Nachmittags"})
	next := out["id"].(string)

	if out["validFrom"] != from || out["startTime"] != "14:00" || out["employeeId"] != fx.EmployeeID || out["notes"] != "Nachmittags" {
		t.Errorf("new series = %v", out)
	}
	if got := e.scalar(t, `SELECT to_char(valid_to,'YYYY-MM-DD') FROM assignments WHERE id=$1`, cs.series); got != cs.week(1).AddDate(0, 0, -1).Format("2006-01-02") {
		t.Errorf("old series ends %s, want the day before %s", got, from)
	}
	cs.assertKept(t, e)
	if got := e.scalar(t, `SELECT assignment_id::text FROM visits WHERE id=$1`, cs.substituted); got != cs.series {
		t.Errorf("visit before the split moved to %s", got)
	}
	for _, id := range []string{cs.moved, cs.started} {
		if got := e.scalar(t, `SELECT assignment_id::text FROM visits WHERE id=$1`, id); got != next {
			t.Errorf("changed visit %s stays with series %s, want %s", id, got, next)
		}
	}
	if got := e.scalar(t, `SELECT to_char(planned_start,'HH24:MI') FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`, next, cs.day(3)); got != "14:00" {
		t.Errorf("untouched visit after the split starts at %s, want 14:00", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date >= $2::date`, cs.series, from); got != "0" {
		t.Errorf("old series keeps %s visits after the split", got)
	}
	if slot := scheduleSlot(t, e, office, cs.week(1), next); slot["visitId"] != cs.moved {
		t.Errorf("week slot of the moved visit = %v", slot)
	}
}

// A published visit stays published when the split moves it to another weekday.
func TestSplitSeriesKeepsPublicationOnNewWeekday(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	// Next week stays inside the visit generation window on every weekday.
	monday := mondayOf(time.Now()).AddDate(0, 0, 7)
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 1, "08:00", "09:00", nil))["id"].(string)
	e.exec(t, `UPDATE visits SET published_at=now() WHERE assignment_id=$1 AND planned_start::date=$2::date`, series, monday.Format(dayLayout))

	next := e.expect(t, 201, "POST", "/api/v1/assignments/"+series+"/split", office,
		map[string]any{"from": monday.Format(dayLayout), "weekday": 4})["id"].(string)

	if got := e.scalar(t, `SELECT COALESCE(string_agg((published_at IS NOT NULL)::text, ','), '') FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`,
		next, monday.AddDate(0, 0, 3).Format(dayLayout)); got != "true" {
		t.Errorf("Thursday visit published = %q, want true", got)
	}
}

// A team lead splits only series of their own team.
func TestSplitSeriesTeamScope(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.addEmployee(t, fx.ID, "Team B")
	series := e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"],
		assignmentBody(fx, other, 2, "08:00", "09:00", nil))["id"].(string)
	from := time.Now().AddDate(0, 0, 14).Format("2006-01-02")
	e.expect(t, 403, "POST", "/api/v1/assignments/"+series+"/split", fx.Tokens["teamlead"], map[string]any{"from": from})
	e.expect(t, 403, "POST", "/api/v1/assignments/"+series+"/split", fx.Tokens["field"], map[string]any{"from": from})
}

func TestSeriesEditPreservesVisitHintForSameClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	week := mondayOf(time.Now()).AddDate(0, 0, 7)
	body := assignmentBody(fx, fx.EmployeeID, 1, "08:00", "09:00", map[string]any{"validFrom": week.Format(dayLayout)})
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)
	slot := func() map[string]any { return scheduleSlot(t, e, office, week, series) }

	visitID := slot()["visitId"].(string)
	e.expect(t, 204, "PUT", "/api/v1/visits/"+visitID+"/hint", office, map[string]string{"hint": "Einkauf"})
	body["startTime"], body["endTime"] = "08:30", "09:30"
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
	if got := slot(); got["teamHint"] != "Einkauf" || got["publishState"] != "draft" {
		t.Fatalf("Neu geplanter Entwurf: %v", got)
	}

	body["clientId"] = e.addClient(t, fx)
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
	if got := slot()["teamHint"]; got != nil {
		t.Fatalf("Hinweis für einen anderen Kunden: %v", got)
	}
}
