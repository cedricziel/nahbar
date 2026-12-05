package api

import (
	"strings"
	"testing"
	"time"
)

// yesterdayAt is a clock time of yesterday in local time, safely in the past.
func yesterdayAt(hour, minute int) time.Time {
	d := time.Now().In(time.Local).AddDate(0, 0, -1)
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, time.Local)
}

func rfc(t time.Time) string { return t.Format(time.RFC3339) }

func previewMinutes(t *testing.T, e *itEnv, fx tenantFx, day time.Time) (visits, minutes float64) {
	t.Helper()
	d := day.Format("2006-01-02")
	out := e.expect(t, 200, "GET", "/api/v1/invoices/billable?clientId="+fx.ClientID+"&periodStart="+d+"&periodEnd="+d, fx.Tokens["office"], nil)
	for _, l := range out["lines"].([]any) {
		minutes += l.(map[string]any)["quantityMinutes"].(float64)
	}
	return out["visitCount"].(float64), minutes
}

func TestCancelVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(9, 0)

	t.Run("a client cancellation keeps reason and short notice and is audited", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "planned", start, 60)
		e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL WHERE id=$1`, visit)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", office,
			map[string]any{"status": "cancelled", "reason": "Arzttermin", "shortNotice": true})
		if out["status"] != "cancelled" || out["statusReason"] != "Arzttermin" || out["shortNotice"] != true {
			t.Fatalf("visit after cancel: %v", out)
		}
		if got := e.auditCount(t, "cancel", visit); got != "1" {
			t.Fatalf("audit entries: %s", got)
		}
		if n, _ := previewMinutes(t, e, fx, start); n != 0 {
			t.Fatalf("a cancelled visit is billable: %v", n)
		}
	})

	t.Run("a visit in progress can be marked missed", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "in_progress", start, 60)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", fx.Tokens["pdl"],
			map[string]any{"status": "missed", "reason": "Niemand öffnete"})
		if out["status"] != "missed" || out["shortNotice"] != false {
			t.Fatalf("visit after miss: %v", out)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		planned := e.addVisit(t, fx, fx.ClientID, "planned", start, 60)
		path := "/api/v1/visits/" + planned + "/cancel"
		e.expect(t, 400, "POST", path, office, map[string]any{"status": "cancelled", "reason": "  "})
		e.expect(t, 400, "POST", path, office, map[string]any{"status": "completed", "reason": "x"})
		for _, role := range []string{"field", "teamlead", "client"} {
			e.expect(t, 403, "POST", path, fx.Tokens[role], map[string]any{"status": "cancelled", "reason": "x"})
		}
		done := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
		e.expect(t, 409, "POST", "/api/v1/visits/"+done+"/cancel", office, map[string]any{"status": "cancelled", "reason": "x"})
	})
}

func TestCorrectVisitTimes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(9, 0)
	times := func(from, to time.Time, reason string) map[string]any {
		return map[string]any{"actualStart": rfc(from), "actualEnd": rfc(to), "reason": reason}
	}

	t.Run("a forgotten check-out completes the visit and makes it billable", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "in_progress", start, 60)
		e.exec(t, `UPDATE visits SET actual_end=NULL, price_cents=0 WHERE id=$1`, visit)
		out := e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/actual-times", office,
			times(start, start.Add(90*time.Minute), "Check-out vergessen"))
		if out["status"] != "completed" || out["correctionReason"] != "Check-out vergessen" || out["priceCents"] != 3000.0 {
			t.Fatalf("visit after correction: %v", out)
		}
		if n, m := previewMinutes(t, e, fx, start); n != 1 || m != 90 {
			t.Fatalf("preview: %v visits, %v minutes", n, m)
		}
		if got := e.auditCount(t, "correct_times", visit); got != "1" {
			t.Fatalf("audit entries: %s", got)
		}
		e.exec(t, `UPDATE visits SET status='cancelled' WHERE id=$1`, visit) // keep later previews clean
	})

	t.Run("completed times are replaced and the history shows both", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
		e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/actual-times", office,
			times(start.Add(15*time.Minute), start.Add(45*time.Minute), "Zeiten laut Kundin"))
		if got := e.scalar(t, `SELECT (extract(epoch FROM actual_end-actual_start)/60)::int::text FROM visits WHERE id=$1`, visit); got != "30" {
			t.Fatalf("minutes after correction: %s", got)
		}
		changed := e.scalar(t, `SELECT array_to_string(changed_fields, ',') FROM entity_changes
			WHERE entity='visit' AND entity_id=$1 ORDER BY seq DESC LIMIT 1`, visit)
		if !strings.Contains(changed, "actual_start") || !strings.Contains(changed, "actual_end") {
			t.Fatalf("history fields: %s", changed)
		}
		e.exec(t, `UPDATE visits SET status='cancelled' WHERE id=$1`, visit)
	})

	t.Run("refusals", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
		path := "/api/v1/visits/" + visit + "/actual-times"
		e.expect(t, 400, "PUT", path, office, times(start, start.Add(time.Hour), ""))
		e.expect(t, 400, "PUT", path, office, times(start, start, "x"))
		e.expect(t, 400, "PUT", path, office, times(start, time.Now().Add(time.Hour), "x"))
		e.expect(t, 400, "PUT", path, office, times(start.Add(-48*time.Hour), start, "x"))
		e.expect(t, 403, "PUT", path, fx.Tokens["field"], times(start, start.Add(time.Hour), "x"))

		cancelled := e.addVisit(t, fx, fx.ClientID, "cancelled", start, 60)
		e.expect(t, 409, "PUT", "/api/v1/visits/"+cancelled+"/actual-times", office, times(start, start.Add(time.Hour), "x"))

		e.invoice(t, fx, visit)
		out := e.expect(t, 409, "PUT", path, office, times(start, start.Add(time.Hour), "x"))
		if out["reason"] != "invoiced" || out["message"] == "" {
			t.Fatalf("invoiced refusal: %v", out)
		}
		e.expect(t, 409, "POST", "/api/v1/visits/"+visit+"/cancel", office, map[string]any{"status": "missed", "reason": "x"})
	})
}

func TestManualVisitEntry(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(14, 0)
	body := func(from, to time.Time) map[string]any {
		return map[string]any{
			"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
			"actualStart": rfc(from), "actualEnd": rfc(to), "reason": "Handy leer",
		}
	}

	out := e.expect(t, 201, "POST", "/api/v1/visits", office, body(start, start.Add(time.Hour)))
	if out["status"] != "completed" || out["manualEntry"] != true || out["publishState"] != "published" {
		t.Fatalf("manual visit: %v", out)
	}
	id := out["id"].(string)
	if got := e.auditCount(t, "manual_entry", id); got != "1" {
		t.Fatalf("audit entries: %s", got)
	}
	if n, m := previewMinutes(t, e, fx, start); n != 1 || m != 60 {
		t.Fatalf("preview: %v visits, %v minutes", n, m)
	}

	e.expect(t, 400, "POST", "/api/v1/visits", office, body(start, start.Add(-time.Minute)))
	e.expect(t, 400, "POST", "/api/v1/visits", office, map[string]any{"actualStart": rfc(start), "actualEnd": rfc(start.Add(time.Hour)), "reason": "x"})
	e.expect(t, 403, "POST", "/api/v1/visits", fx.Tokens["field"], body(start, start.Add(time.Hour)))
	e.expect(t, 404, "POST", "/api/v1/visits", office, map[string]any{
		"clientId": fx.ClientID, "employeeId": e.newTenant(t).EmployeeID, "serviceTypeId": fx.ServiceID,
		"actualStart": rfc(start), "actualEnd": rfc(start.Add(time.Hour)), "reason": "x",
	})
}

func TestProofMarksCorrectedAndManualVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	corrected := e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 60)
	e.exec(t, `UPDATE visits SET correction_reason='Zeiten laut Kundin' WHERE id=$1`, corrected)
	manual := e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 2), 60)
	e.exec(t, `UPDATE visits SET manual_entry=true, correction_reason='Handy leer' WHERE id=$1`, manual)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)

	text := e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", office)
	if strings.Count(text, "korrigiert") != 1 || strings.Count(text, "nachgetragen") != 1 {
		t.Fatalf("proof does not mark the corrections:\n%s", text)
	}
}
