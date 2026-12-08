package api

import (
	"context"
	"testing"
	"time"
)

// TestCheckInWaitsForConcurrentReassignment hands a visit to a substitute in
// an open transaction while the original employee checks in or out. The
// request must wait for the handover and then refuse, instead of authorising
// from the stale assignment and writing after it.
// Story: feldapp: Übergabe während des Check-ins
func TestCheckInWaitsForConcurrentReassignment(t *testing.T) {
	for _, tc := range []struct{ action, status, wantStatus string }{
		{"checkin", "planned", "planned"},
		{"checkout", "in_progress", "in_progress"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			e := newEnv(t)
			fx := e.newTenant(t)
			substitute := e.addEmployee(t, fx.ID, "Team A")
			visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
			e.exec(t, `UPDATE visits SET status=$2, actual_start=CASE WHEN $2='in_progress' THEN planned_start END WHERE id=$1`,
				visit, tc.status)

			ctx := context.Background()
			handover, err := e.owner.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = handover.Rollback(ctx) }()
			if _, err := handover.Exec(ctx, `UPDATE visits SET employee_id=$2, original_employee_id=employee_id WHERE id=$1`,
				visit, substitute); err != nil {
				t.Fatal(err)
			}

			type answer struct {
				code int
				body map[string]any
			}
			done := make(chan answer, 1)
			go func() {
				code, body := e.call(t, "POST", "/api/v1/visits/"+visit+"/"+tc.action, fx.Tokens["field"], nil)
				done <- answer{code, body}
			}()
			e.waitForLockWait(t)
			if err := handover.Commit(ctx); err != nil {
				t.Fatal(err)
			}

			got := <-done
			if got.code != 409 || got.body["reason"] != "reassigned" {
				t.Fatalf("%s after handover: %d %v, want 409 reassigned", tc.action, got.code, got.body)
			}
			if s := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, visit); s != tc.wantStatus {
				t.Fatalf("visit status %s, want %s", s, tc.wantStatus)
			}
		})
	}
}

// waitForLockWait blocks until an application-role query waits for a row lock.
func (e *itEnv) waitForLockWait(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if e.scalar(t, `SELECT count(*)::text FROM pg_stat_activity
			WHERE usename='matthias_app' AND wait_event_type='Lock' AND datname=current_database()`) != "0" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("request never waited for the visit row lock")
}

// TestAttachmentUploadWaitsForConcurrentReassignment hands a running visit to
// a substitute in an open transaction while the original employee uploads a
// photo. The upload must wait for the handover and then refuse.
// Story: feldapp: Übergabe während eines Uploads
func TestAttachmentUploadWaitsForConcurrentReassignment(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	substitute := e.addEmployee(t, fx.ID, "Team A")
	visit := e.startedVisit(t, fx)

	ctx := context.Background()
	handover, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handover.Rollback(ctx) }()
	if _, err := handover.Exec(ctx, `UPDATE visits SET employee_id=$2, original_employee_id=employee_id WHERE id=$1`,
		visit, substitute); err != nil {
		t.Fatal(err)
	}

	type answer struct {
		code int
		body map[string]any
	}
	done := make(chan answer, 1)
	go func() {
		code, body, _ := e.upload(t, visit, fx.Tokens["field"], "", "a.jpg", jpegBytes)
		done <- answer{code, body}
	}()
	e.waitForLockWait(t)
	if err := handover.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	got := <-done
	if got.code != 409 || got.body["reason"] != "reassigned" {
		t.Fatalf("upload after handover: %d %v, want 409 reassigned", got.code, got.body)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM visit_attachments WHERE visit_id=$1`, visit); n != "0" {
		t.Fatalf("%s attachments stored after handover, want 0", n)
	}
}

// TestHandoverWaitsForConcurrentCheckIn is the reverse order: the visit row is
// locked and started in an open transaction, as a check-in does. The handover
// must wait for it and then see the started visit instead of reassigning it.
// Story: feldapp: Übergabe während des Check-ins
// Story: feldapp: Übergabe während eines Uploads
func TestHandoverWaitsForConcurrentCheckIn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	substitute := e.addEmployee(t, fx.ID, "Team A")
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")

	ctx := context.Background()
	checkIn, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = checkIn.Rollback(ctx) }()
	if _, err := checkIn.Exec(ctx, `UPDATE visits SET status='in_progress', actual_start=planned_start WHERE id=$1`, visit); err != nil {
		t.Fatal(err)
	}

	type answer struct {
		code int
		body map[string]any
	}
	done := make(chan answer, 1)
	go func() {
		code, body := e.call(t, "POST", "/api/v1/visits/"+visit+"/substitute", fx.Tokens["office"],
			map[string]any{"employeeId": substitute})
		done <- answer{code, body}
	}()
	e.waitForLockWait(t)
	if err := checkIn.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	got := <-done
	if got.code != 409 {
		t.Fatalf("handover after check-in: %d %v, want 409", got.code, got.body)
	}
	if owner := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit); owner != fx.EmployeeID {
		t.Fatalf("visit moved to %s although it was started first", owner)
	}
}
