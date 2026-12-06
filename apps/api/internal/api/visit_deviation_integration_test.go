package api

import (
	"net/http"
	"testing"
)

// deviationVisit plans 06:00-07:00 and checks in on time.
func (e *itEnv) deviationVisit(t *testing.T, fx tenantFx) string {
	t.Helper()
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/checkin", fx.Tokens["field"], map[string]any{"timestamp": syncDay + "T06:00:00Z"})
	return visit
}

func TestCheckOutBeyondThirtyMinutesNeedsADeviationComment(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]

	for _, tc := range []struct {
		name, out string
		needs     bool
	}{
		{"31 minutes over", "T07:31:00Z", true},
		{"31 minutes under", "T06:29:00Z", true},
		{"30 minutes and some seconds over", "T07:30:30Z", false},
		{"exactly 30 minutes over", "T07:30:00Z", false},
		{"exactly 30 minutes under", "T06:30:00Z", false},
		{"on time", "T07:00:00Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visit := e.deviationVisit(t, fx)
			path := "/api/v1/visits/" + visit + "/checkout"
			status, body, _ := e.keyed(t, path, field, "", map[string]any{"timestamp": syncDay + tc.out})
			if !tc.needs {
				if status != 200 || body["status"] != "completed" || body["deviationComment"] != "" {
					t.Fatalf("check-out within 30 minutes: %d %v", status, body)
				}
				return
			}
			fields, _ := body["fields"].(map[string]any)
			if status != http.StatusUnprocessableEntity || fields["deviationComment"] != "required" || body["message"] == "" {
				t.Fatalf("check-out without comment: %d %v", status, body)
			}
			if got := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, visit); got != "in_progress" {
				t.Fatalf("a refused check-out left the visit %s", got)
			}

			status, body, _ = e.keyed(t, path, field, "", map[string]any{"timestamp": syncDay + tc.out, "deviationComment": "  "})
			if status != http.StatusUnprocessableEntity {
				t.Fatalf("a blank comment must not count: %d %v", status, body)
			}

			status, body, _ = e.keyed(t, path, field, "", map[string]any{
				"timestamp": syncDay + tc.out, "deviationComment": " Frau Meier wollte spazieren gehen ", "notes": "Bericht"})
			if status != 200 || body["status"] != "completed" || body["deviationComment"] != "Frau Meier wollte spazieren gehen" || body["notes"] != "Bericht" {
				t.Fatalf("check-out with comment: %d %v", status, body)
			}
		})
	}
}

func TestOfflineCheckOutWithADeviationCommentIsProcessedOnce(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	visit := e.deviationVisit(t, fx)
	path := "/api/v1/visits/" + visit + "/checkout"
	body := map[string]any{"timestamp": syncDay + "T08:00:00Z", "deviationComment": "Hausarzt kam vorbei"}

	if status, out, _ := e.keyed(t, path, field, "dev-out", map[string]any{"timestamp": syncDay + "T08:00:00Z"}); status != http.StatusUnprocessableEntity {
		t.Fatalf("queued check-out without comment: %d %v", status, out)
	}
	status, first, _ := e.keyed(t, path, field, "dev-out", body)
	if status != 200 || first["deviationComment"] != "Hausarzt kam vorbei" {
		t.Fatalf("queued check-out with comment: %d %v", status, first)
	}
	status, replay, header := e.keyed(t, path, field, "dev-out", body)
	if status != 200 || replay["deviationComment"] != first["deviationComment"] || header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("retry not replayed: %d %v %v", status, replay, header)
	}
	if got := e.auditCount(t, "checkout", visit); got != "1" {
		t.Fatalf("check-out processed %s times", got)
	}
}
