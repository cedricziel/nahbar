package api

import (
	"strconv"
	"testing"
	"time"

	"matthias/api/internal/zone"
)

// Story: mitarbeiterverwaltung: Austrittsdatum beendet bestehende Planung
func TestExitDateEndsSeriesAndFlagsLaterVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	day := func(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }
	exit := day(10)

	// Two series run past the exit, one ends before it and stays as it is.
	openEnded := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil))["id"].(string)
	endsLater := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 3, "09:00", "10:00", map[string]any{"validTo": day(60)}))["id"].(string)
	endsBefore := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 5, "09:00", "10:00", map[string]any{"validTo": day(5)}))["id"].(string)

	after := `tenant_id=$1 AND employee_id=$2 AND planned_start >= ($3::date + 1)::timestamp AT TIME ZONE '` + zone.Name() + `'`
	// A visit already checked in and one already invoiced keep their state and need no substitute.
	e.exec(t, `UPDATE visits SET actual_start=planned_start WHERE id=(SELECT id FROM visits WHERE `+after+` AND assignment_id=$4 ORDER BY planned_start LIMIT 1)`,
		fx.ID, fx.EmployeeID, exit, openEnded)
	invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,CURRENT_DATE,CURRENT_DATE,'draft',0,0) RETURNING id::text`, fx.ID, fx.ClientID)
	e.exec(t, `UPDATE visits SET invoice_id=$5 WHERE id=(SELECT id FROM visits WHERE `+after+` AND assignment_id=$4 ORDER BY planned_start LIMIT 1)`,
		fx.ID, fx.EmployeeID, exit, endsLater, invoice)
	want, _ := strconv.Atoi(e.scalar(t, `SELECT count(*)::text FROM visits WHERE `+after+` AND status='planned' AND actual_start IS NULL AND invoice_id IS NULL`,
		fx.ID, fx.EmployeeID, exit))
	if want == 0 {
		t.Fatal("fixture has no planned visits after the exit")
	}

	out := e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"exitDate": exit})
	summary, _ := out["exitPlanning"].(map[string]any)
	if summary["seriesEnded"] != 2.0 || summary["visitsNeedingSubstitute"] != float64(want) {
		t.Fatalf("exitPlanning = %v, want 2 series and %d visits", summary, want)
	}

	validTo := func(id string) string {
		return e.scalar(t, `SELECT COALESCE(to_char(valid_to,'YYYY-MM-DD'),'') FROM assignments WHERE id=$1`, id)
	}
	if validTo(openEnded) != exit || validTo(endsLater) != exit {
		t.Errorf("series not ended at the exit: %s, %s", validTo(openEnded), validTo(endsLater))
	}
	if validTo(endsBefore) != day(5) {
		t.Errorf("series ending before the exit changed to %s", validTo(endsBefore))
	}
	if left := e.scalar(t, `SELECT count(*)::text FROM visits WHERE `+after+` AND status='planned'`, fx.ID, fx.EmployeeID, exit); left == "0" {
		t.Error("visits after the exit were removed")
	}

	// Story: dienstplanung: Einsätze nach dem Austritt
	t.Run("week view flags the visits for a substitute", func(t *testing.T) {
		visit := e.scalar(t, `SELECT id::text FROM visits WHERE `+after+` AND assignment_id=$4 AND actual_start IS NULL ORDER BY planned_start LIMIT 1`,
			fx.ID, fx.EmployeeID, exit, openEnded)
		week := func() map[string]any {
			start := e.scalar(t, `SELECT to_char(date_trunc('week', planned_start AT TIME ZONE '`+zone.Name()+`'),'YYYY-MM-DD') FROM visits WHERE id=$1`, visit)
			for _, raw := range e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+start, office, nil)["assignments"].([]any) {
				if a := raw.(map[string]any); a["visitId"] == visit {
					return a
				}
			}
			t.Fatalf("visit %s missing from its week", visit)
			return nil
		}
		if slot := week(); slot["needsSubstitute"] != true || slot["employeeId"] != fx.EmployeeID {
			t.Errorf("slot after the exit = %v, want needsSubstitute for the leaver", slot)
		}
		other := e.addEmployee(t, fx.ID, "Team A")
		e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": other})
		if slot := week(); slot["needsSubstitute"] != false || slot["employeeId"] != other {
			t.Errorf("substituted slot = %v", slot)
		}
	})

	t.Run("saving without moving the exit reports nothing", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"team": "Team A"})
		if _, ok := out["exitPlanning"]; ok {
			t.Errorf("unchanged exit reported %v", out["exitPlanning"])
		}
	})
}
