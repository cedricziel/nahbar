package api

import (
	"strconv"
	"testing"
	"time"

	"matthias/api/internal/zone"
)

// Story: kundenverwaltung: Vertrag beenden
// Story: kundenverwaltung: Planung zum Vertragsende beenden
// Story: kundenverwaltung: Beendeter Kunde ohne Datum
func TestContractEndEndsSeriesAndRemovesLaterVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	day := func(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }
	end := day(10)

	openEnded := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil))["id"].(string)
	endsLater := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 3, "09:00", "10:00", map[string]any{"validTo": day(60)}))["id"].(string)
	startsLater := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 5, "09:00", "10:00", map[string]any{"validFrom": day(14)}))["id"].(string)
	endsBefore := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 2, "09:00", "10:00", map[string]any{"validTo": day(5)}))["id"].(string)

	after := `tenant_id=$1 AND client_id=$2 AND planned_start >= ($3::date + 1)::timestamp AT TIME ZONE '` + zone.Name() + `'`
	pick := func(series string) string {
		return e.scalar(t, `SELECT id::text FROM visits WHERE `+after+` AND assignment_id=$4 ORDER BY planned_start LIMIT 1`,
			fx.ID, fx.ClientID, end, series)
	}
	// Visits already started, invoiced or changed one by one are history or
	// someone's decision; the contract end must not wipe them.
	checkedIn := pick(openEnded)
	e.exec(t, `UPDATE visits SET actual_start=planned_start, status='in_progress' WHERE id=$1`, checkedIn)
	invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,CURRENT_DATE,CURRENT_DATE,'draft',0,0) RETURNING id::text`, fx.ID, fx.ClientID)
	invoiced := pick(endsLater)
	e.exec(t, `UPDATE visits SET invoice_id=$2 WHERE id=$1`, invoiced, invoice)
	substituted := pick(startsLater)
	other := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `UPDATE visits SET original_employee_id=employee_id, employee_id=$2 WHERE id=$1`, substituted, other)

	untouched, _ := strconv.Atoi(e.scalar(t, `SELECT count(*)::text FROM visits WHERE `+after+` AND status='planned'
		AND actual_start IS NULL AND invoice_id IS NULL AND original_employee_id IS NULL AND rescheduled_from IS NULL`,
		fx.ID, fx.ClientID, end))
	if untouched == 0 {
		t.Fatal("fixture has no untouched visits after the contract end")
	}
	path := "/api/v1/clients/" + fx.ClientID

	check := func(t *testing.T, summary map[string]any) {
		t.Helper()
		removed, _ := summary["removedVisits"].([]any)
		review, _ := summary["visitsToReview"].([]any)
		if summary["seriesEnded"] != 3.0 || len(removed) != untouched || len(review) != 1 {
			t.Fatalf("contract end = %v, want 3 series, %d removed and 1 to review", summary, untouched)
		}
		if v := review[0].(map[string]any); v["id"] != substituted || v["employeeName"] == "" {
			t.Errorf("visit to review = %v, want the substituted visit with its employee", v)
		}
	}

	t.Run("preview reports without changing anything", func(t *testing.T) {
		check(t, e.expect(t, 200, "GET", path+"/contract-end?endDate="+end, office, nil))
		if e.scalar(t, `SELECT COALESCE(valid_to::text,'') FROM assignments WHERE id=$1`, openEnded) != "" {
			t.Error("preview ended a series")
		}
		e.expect(t, 400, "GET", path+"/contract-end?endDate=10.12.2026", office, nil)
		e.expect(t, 403, "GET", path+"/contract-end?endDate="+end, fx.Tokens["teamlead"], nil)
	})

	out := e.expect(t, 200, "PUT", path, office, map[string]any{"endDate": end})
	summary, _ := out["contractEnd"].(map[string]any)
	check(t, summary)
	if out["status"] != "active" {
		t.Errorf("status = %v, a future contract end keeps the client active", out["status"])
	}

	validTo := func(id string) string {
		return e.scalar(t, `SELECT COALESCE(valid_to::text,'') FROM assignments WHERE id=$1`, id)
	}
	if validTo(openEnded) != end || validTo(endsLater) != end || validTo(endsBefore) != day(5) {
		t.Errorf("series ends: %s, %s, %s", validTo(openEnded), validTo(endsLater), validTo(endsBefore))
	}
	if e.scalar(t, `SELECT active::text FROM assignments WHERE id=$1`, startsLater) != "false" {
		t.Error("series starting after the contract end still active")
	}
	if left := e.scalar(t, `SELECT count(*)::text FROM visits WHERE `+after+` AND id NOT IN ($4,$5,$6)`,
		fx.ID, fx.ClientID, end, checkedIn, invoiced, substituted); left != "0" {
		t.Errorf("%s untouched visits after the contract end left", left)
	}
	status := func(id string) string { return e.scalar(t, `SELECT status FROM visits WHERE id=$1`, id) }
	if status(checkedIn) != "in_progress" || status(invoiced) != "planned" || status(substituted) != "planned" {
		t.Errorf("kept visits: checked in %s, invoiced %s, substituted %s",
			status(checkedIn), status(invoiced), status(substituted))
	}

	t.Run("saving without moving the end reports nothing", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", path, office, map[string]any{"notes": "x"})
		if _, ok := out["contractEnd"]; ok {
			t.Errorf("unchanged end reported %v", out["contractEnd"])
		}
	})

	t.Run("an end today or earlier ends the client", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", path, office, map[string]any{"endDate": day(0)})
		if out["status"] != "ended" {
			t.Errorf("status = %v, want ended", out["status"])
		}
	})

	t.Run("ending a client without a date ends the contract today", func(t *testing.T) {
		client := e.addClient(t, fx)
		out := e.expect(t, 200, "PUT", "/api/v1/clients/"+client, office, map[string]any{"status": "ended"})
		if got, _ := out["endDate"].(string); len(got) < 10 || got[:10] != day(0) {
			t.Errorf("endDate = %v, want today", out["endDate"])
		}
		if _, ok := out["contractEnd"]; !ok {
			t.Error("ending the client did not end its planning")
		}
	})
}
