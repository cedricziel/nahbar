package api

import (
	"sync"
	"testing"
	"time"
)

// lockedMonthFx is a tenant whose last month is released for billing: a
// reviewed, signed, completed visit and a planned one of the client, and a
// second employee of the same team to hand the planned one to.
type lockedMonthFx struct {
	tenantFx
	month                time.Time
	done, planned, other string
}

func (e *itEnv) lockedMonth(t *testing.T) lockedMonthFx {
	t.Helper()
	fx := lockedMonthFx{tenantFx: e.newTenant(t), month: careMonth()}
	fx.done = e.addVisit(t, fx.tenantFx, fx.ClientID, "completed", fx.month.AddDate(0, 0, 2).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET reviewed_at=now(), published_at=now() WHERE id=$1`, fx.done)
	fx.planned = e.addVisit(t, fx.tenantFx, fx.ClientID, "planned", fx.month.AddDate(0, 0, 9).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=now() WHERE id=$1`, fx.planned)
	fx.other = e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at) VALUES ($1,$2,$3,now())`,
		fx.ID, fx.ClientID, fx.month.Format(dayLayout))
	return fx
}

// auditedNote is the justification the latest audit entry of the action on the
// record carries.
func (e *itEnv) auditedNote(t *testing.T, tenantID, entityID, action string) string {
	t.Helper()
	return e.scalar(t, `SELECT COALESCE(after->>'lockedMonthReason', '') FROM audit_log
		WHERE tenant_id=$1 AND entity_id=$2 AND action=$3 ORDER BY created_at DESC LIMIT 1`, tenantID, entityID, action)
}

func TestLockedMonthNeedsAJustificationForEveryOfficeChange(t *testing.T) {
	e := newEnv(t)
	fx := e.lockedMonth(t)
	office := fx.Tokens["office"]
	const justification = "Kundin hat den Fehler nach der Freigabe gemeldet"
	changed := func(visit, action string) {
		t.Helper()
		if got := e.auditedNote(t, fx.ID, visit, action); got != justification {
			t.Fatalf("audit entry %s of the visit carries %q, want the justification", action, got)
		}
	}
	refused := func(method, path string, body map[string]any) {
		t.Helper()
		got := e.expect(t, 409, method, path, office, body)
		if got["reason"] != "locked_justification_required" || got["message"] == nil {
			t.Fatalf("%s %s without justification: %v", method, path, got)
		}
	}
	with := func(body map[string]any) map[string]any {
		body["lockedMonthReason"] = justification
		return body
	}

	times := map[string]any{
		"actualStart": fx.month.AddDate(0, 0, 2).Add(9 * time.Hour), "actualEnd": fx.month.AddDate(0, 0, 2).Add(10*time.Hour + 10*time.Minute),
		"reason": "Uhrzeit falsch erfasst"}
	refused("PUT", "/api/v1/visits/"+fx.done+"/actual-times", times)
	e.expect(t, 200, "PUT", "/api/v1/visits/"+fx.done+"/actual-times", office, with(times))
	changed(fx.done, "correct_times")

	cancel := map[string]any{"status": "missed", "reason": "Kundin nicht angetroffen"}
	refused("POST", "/api/v1/visits/"+fx.planned+"/cancel", cancel)

	move := map[string]any{"date": fx.month.AddDate(0, 0, 9).Format(dayLayout), "startTime": "10:00", "endTime": "11:00"}
	refused("PUT", "/api/v1/visits/"+fx.planned+"/reschedule", move)
	e.expect(t, 200, "PUT", "/api/v1/visits/"+fx.planned+"/reschedule", office, with(move))
	changed(fx.planned, "reschedule")

	handover := map[string]any{"employeeId": fx.other}
	refused("POST", "/api/v1/visits/"+fx.planned+"/substitute", handover)
	e.expect(t, 200, "POST", "/api/v1/visits/"+fx.planned+"/substitute", office, with(handover))
	changed(fx.planned, "substitute")

	e.expect(t, 200, "POST", "/api/v1/visits/"+fx.planned+"/cancel", office, with(cancel))
	changed(fx.planned, "miss")

	manual := map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
		"actualStart": fx.month.AddDate(0, 0, 4).Add(9 * time.Hour), "actualEnd": fx.month.AddDate(0, 0, 4).Add(10 * time.Hour),
		"reason": "Zettel nachgereicht"}
	refused("POST", "/api/v1/visits", manual)
	added := e.expect(t, 201, "POST", "/api/v1/visits", office, with(manual))
	changed(added["id"].(string), "manual_entry")

	if got := e.scalar(t, `SELECT (locked_at IS NOT NULL)::text FROM care_proofs WHERE tenant_id=$1`, fx.ID); got != "true" {
		t.Fatal("the month is no longer locked after the changes")
	}
}

func TestLockedMonthIsClosedToCarersAndClients(t *testing.T) {
	e := newEnv(t)
	fx := e.lockedMonth(t)
	field := fx.Tokens["field"]
	e.exec(t, `UPDATE visits SET signature_data='' WHERE id=$1`, fx.done)

	for name, run := range map[string]func() (int, map[string]any){
		"check-in": func() (int, map[string]any) {
			return e.call(t, "POST", "/api/v1/visits/"+fx.planned+"/checkin", field, nil)
		},
		"check-out": func() (int, map[string]any) {
			return e.call(t, "POST", "/api/v1/visits/"+fx.done+"/checkout", field, nil)
		},
		"signature": func() (int, map[string]any) {
			return e.call(t, "POST", "/api/v1/visits/"+fx.done+"/client-signature", fx.Tokens["client"], signBody())
		},
		"attachment": func() (int, map[string]any) {
			status, body, _ := e.upload(t, fx.done, field, "lock-1", "foto.jpg", jpegBytes)
			return status, body
		},
	} {
		if status, body := run(); status != 409 || body["reason"] != "locked" || body["message"] == nil {
			t.Fatalf("%s in a locked month: status %d: %v, want 409 locked with a German message", name, status, body)
		}
	}
}

func TestTeamLeadOfAnotherTeamCannotChangeALockedMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.lockedMonth(t)
	e.exec(t, `UPDATE employees SET team='Team B' WHERE id=$1`, fx.EmployeeID)

	e.expect(t, 404, "POST", "/api/v1/visits/"+fx.done+"/review", fx.Tokens["teamlead"], nil)
	e.expect(t, 403, "PUT", "/api/v1/visits/"+fx.done+"/review-times", fx.Tokens["teamlead"], map[string]any{
		"actualStart": fx.month.Add(9 * time.Hour), "actualEnd": fx.month.Add(10 * time.Hour),
		"reason": "Uhrzeit", "lockedMonthReason": "Begründung"})
}

// TestReleaseAgainstALateEntryNeverLocksAnUnreviewedVisit races the release of
// a month against a visit entered after the fact, the way a late offline
// capture arrives. Whichever wins, a locked month holds no unreviewed visit.
func TestReleaseAgainstALateEntryNeverLocksAnUnreviewedVisit(t *testing.T) {
	e := newEnv(t)
	month := careMonth()
	for round := 0; round < 12; round++ {
		fx := e.newTenant(t)
		done := e.addVisit(t, fx, fx.ClientID, "completed", month.AddDate(0, 0, 2).Add(9*time.Hour), 60)
		e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, done)
		manual := map[string]any{
			"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
			"actualStart": month.AddDate(0, 0, 4).Add(9 * time.Hour), "actualEnd": month.AddDate(0, 0, 4).Add(10 * time.Hour),
			"reason": "Zettel nachgereicht"}

		var wg sync.WaitGroup
		var releaseStatus, entryStatus int
		wg.Add(2)
		go func() {
			defer wg.Done()
			releaseStatus, _ = e.call(t, "POST", "/api/v1/care-proofs/release", fx.Tokens["pdl"], map[string]any{"month": monthKey(month)})
		}()
		go func() {
			defer wg.Done()
			entryStatus, _ = e.call(t, "POST", "/api/v1/visits", fx.Tokens["office"], manual)
		}()
		wg.Wait()

		locked := e.scalar(t, `SELECT count(*)::text FROM care_proofs WHERE tenant_id=$1 AND locked_at IS NOT NULL`, fx.ID) == "1"
		unreviewed := e.scalar(t, `SELECT count(*)::text FROM visits WHERE tenant_id=$1 AND reviewed_at IS NULL`, fx.ID) != "0"
		if locked && unreviewed {
			t.Fatalf("round %d: the month is locked with an unreviewed visit (release %d, entry %d)", round, releaseStatus, entryStatus)
		}
		if locked && entryStatus != 409 || !locked && entryStatus != 201 {
			t.Fatalf("round %d: locked=%v but the entry answered %d", round, locked, entryStatus)
		}
	}
}

func TestReleaseLocksAClientWhoseVisitsAllFellThrough(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	missed := e.addVisit(t, fx, fx.ClientID, "missed", month.AddDate(0, 0, 5).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, missed)

	released := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", fx.Tokens["teamlead"], map[string]any{"month": monthKey(month)})
	if released["lockedCount"] != 1.0 {
		t.Fatalf("release answer = %v, want the client locked: an invoice for her failed visit needs it", released)
	}
}

func TestReleaseLeavesAClientToTheTeamThatStillHasOpenVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	month := careMonth()
	own := e.addVisit(t, fx, fx.ClientID, "completed", month.AddDate(0, 0, 3).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, own)
	foreign := e.addVisit(t, fx, fx.ClientID, "completed", month.AddDate(0, 0, 4).Add(9*time.Hour), 60)
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, foreign, e.addEmployee(t, fx.ID, "Team B"))
	body := map[string]any{"month": monthKey(month)}

	waiting := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", fx.Tokens["teamlead"], body)
	if waiting["lockedCount"] != 0.0 || waiting["waitingCount"] != 1.0 {
		t.Fatalf("release by Team A = %v, want the client to wait for Team B", waiting)
	}
	if got := e.careProof(t, fx.Tokens["office"], fx.ClientID, month); got["status"] == "gesperrt" {
		t.Fatalf("proof = %v, want it unlocked while Team B has an unreviewed visit", got)
	}

	e.exec(t, `UPDATE visits SET reviewed_at=now() WHERE id=$1`, foreign)
	if released := e.expect(t, 200, "POST", "/api/v1/care-proofs/release", fx.Tokens["office"], body); released["lockedCount"] != 1.0 {
		t.Fatalf("release by the office = %v, want the client locked", released)
	}
}

// TestSeriesGenerationLeavesALockedMonthAlone creates a series that reaches
// back into a released month, the way the visits of the last two weeks are
// filled in, and checks that the month gets no new planned visit.
func TestSeriesGenerationLeavesALockedMonthAlone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	from := truncateDay(time.Now()).AddDate(0, 0, -14)
	locked := monthStart(from)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at) VALUES ($1,$2,$3,now())`,
		fx.ID, fx.ClientID, locked.Format(dayLayout))
	weekday := int(from.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	series := e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"],
		assignmentBody(fx, fx.EmployeeID, weekday, "09:00", "10:00", map[string]any{"validFrom": from.Format(dayLayout)}))["id"].(string)

	count := func(where string) string {
		return e.scalar(t, `SELECT count(*)::text FROM visits WHERE tenant_id=$1 AND assignment_id=$2 AND `+where,
			fx.ID, series, locked, locked.AddDate(0, 1, 0))
	}
	if got := count(`planned_start >= $3 AND planned_start < $4`); got != "0" {
		t.Fatalf("%s visits were planned into the released month, want none", got)
	}
	if got := count(`NOT (planned_start >= $3 AND planned_start < $4)`); got == "0" {
		t.Fatal("the series planned no visit in the open months")
	}
}
