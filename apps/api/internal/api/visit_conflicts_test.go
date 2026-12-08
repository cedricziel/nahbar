package api

import (
	"net/http"
	"testing"
)

// Story: feldapp: Einsatz ohne GPS-Signal
// Story: feldapp: Unvollständige Position
func TestMissingGPSIsRecordedAndHalfAPositionIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	field := fx.Tokens["field"]

	status, _, _ := e.keyed(t, "/api/v1/visits/"+visit+"/checkin", field, "", map[string]any{"lat": 51.2})
	if status != http.StatusBadRequest {
		t.Fatalf("latitude without longitude: %d", status)
	}
	status, _, _ = e.keyed(t, "/api/v1/visits/"+visit+"/checkin", field, "", map[string]any{"lat": 95.0, "lng": 6.8})
	if status != http.StatusBadRequest {
		t.Fatalf("latitude out of range: %d", status)
	}

	status, in, _ := e.keyed(t, "/api/v1/visits/"+visit+"/checkin", field, "", map[string]any{"timestamp": syncDay + "T06:00:00Z"})
	if status != 200 || in["startPositionMissing"] != true || in["endPositionMissing"] != false {
		t.Fatalf("check-in without GPS: %d %v", status, in)
	}
	status, out, _ := e.keyed(t, "/api/v1/visits/"+visit+"/checkout", field, "", map[string]any{"timestamp": syncDay + "T07:00:00Z", "lat": 51.2, "lng": 6.8, "accuracy": 9})
	if status != 200 || out["startPositionMissing"] != true || out["endPositionMissing"] != false {
		t.Fatalf("check-out with GPS: %d %v", status, out)
	}
}

func TestCheckOutBeforeCheckInIsClampedToTheStart(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	field := fx.Tokens["field"]
	e.keyed(t, "/api/v1/visits/"+visit+"/checkin", field, "", map[string]any{"timestamp": syncDay + "T06:30:00Z"})
	e.keyed(t, "/api/v1/visits/"+visit+"/checkout", field, "", map[string]any{"timestamp": syncDay + "T06:10:00Z", "deviationComment": "Fehlbedienung"})
	if got := e.scalar(t, `SELECT (actual_end = actual_start)::text FROM visits WHERE id=$1`, visit); got != "true" {
		t.Fatal("an end before the start must not produce a negative duration")
	}
}

// Story: feldapp: Konflikt nach Rechnungsstellung
func TestQueuedChangesAgainstChangedVisitsAreRejectedWithAReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	other := e.addEmployee(t, fx.ID, "Team A")

	invoiced := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.invoice(t, fx, invoiced)
	cancelled := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T07:00:00Z")
	e.exec(t, `UPDATE visits SET status='cancelled' WHERE id=$1`, cancelled)
	reassigned := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T08:00:00Z")
	e.exec(t, `UPDATE visits SET employee_id=$2, original_employee_id=$3 WHERE id=$1`, reassigned, other, fx.EmployeeID)
	notStarted := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T09:00:00Z")
	foreign := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T10:00:00Z")
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, foreign, other)

	cases := []struct {
		name, visit, action string
		status              int
		reason              string
	}{
		{"invoiced check-out", invoiced, "checkout", 409, "invoiced"},
		{"invoiced check-in", invoiced, "checkin", 409, "invoiced"},
		{"cancelled check-in", cancelled, "checkin", 409, "cancelled"},
		{"cancelled check-out", cancelled, "checkout", 409, "cancelled"},
		{"reassigned check-in", reassigned, "checkin", 409, "reassigned"},
		{"check-out without check-in", notStarted, "checkout", 409, "not_started"},
		{"visit that never was mine", foreign, "checkin", 403, ""},
	}
	for _, tc := range cases {
		status, out, _ := e.keyed(t, "/api/v1/visits/"+tc.visit+"/"+tc.action, field, "k-"+tc.name, map[string]any{})
		if status != tc.status || (tc.reason != "" && out["reason"] != tc.reason) {
			t.Errorf("%s: got %d %v, want %d reason %q", tc.name, status, out, tc.status, tc.reason)
		}
		if tc.status == 409 && (out["error"] == nil || out["error"] == "") {
			t.Errorf("%s: no human readable message", tc.name)
		}
	}
}
