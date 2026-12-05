package api

import (
	"testing"
	"time"
)

// A series edit over 200 visits deletes the untouched visits and generates the
// series again, so the history trigger records 200 deletes while the request
// runs (task 6.1). The edit must stay within the budget of every other endpoint.
//
// The relative cost is not asserted: the trigger adds roughly 80 µs per row to
// deleting rows that cost about 15 µs without it, so an edit that takes 14 ms
// without the history takes about 30 ms with it. The measured numbers are in the
// log. The fastest of several runs is the one least disturbed by other load.
func TestSeriesEditStaysWithinBudgetWithHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	body := assignmentBody(fx, fx.EmployeeID, 1, "08:00", "09:00", nil)
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)

	var fastest time.Duration
	for i := 0; i < 9; i++ {
		e.exec(t, `DELETE FROM visits WHERE assignment_id=$1`, series)
		e.exec(t, `INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id,
				planned_start, planned_end, status, price_cents)
			SELECT $1, $2, $3, $4, $5, d, d + interval '1 hour', 'planned', 4200
			FROM generate_series(now() + interval '1 day', now() + interval '200 weeks', interval '1 week') d`,
			fx.ID, series, fx.ClientID, fx.EmployeeID, fx.ServiceID)
		if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1`, series); got != "200" {
			t.Fatalf("series holds %s visits before the edit, want 200", got)
		}
		body["startTime"], body["endTime"] = []string{"08:30", "09:00"}[i%2], []string{"09:30", "10:00"}[i%2]

		start := time.Now()
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		if d := time.Since(start); fastest == 0 || d < fastest {
			fastest = d
		}
	}
	changes := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='visit' AND op='delete'`, fx.ID)
	t.Logf("PERF series edit over 200 visits with history: %.1f ms, %s visit deletes recorded", float64(fastest.Microseconds())/1000, changes)
	if fastest >= perfBudget {
		t.Errorf("series edit took %v, budget %v", fastest, perfBudget)
	}
	if changes == "0" {
		t.Error("the edit recorded no visit deletes, so the test measures nothing")
	}
	// The access log is on for every request above (task 4.5); the budget
	// includes its buffering. Prove the entries exist, so it is not measured off.
	edits := e.accessRows(t, `tenant_id = $1 AND method = 'PUT' AND route = '/api/v1/assignments/{id}'`, fx.ID)
	if len(edits) != 9 {
		t.Errorf("%d access log entries for the series edits, want 9", len(edits))
	}
}
