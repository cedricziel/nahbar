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
	return previewQuery(t, e, fx, day, "")
}

// previewQuery previews the invoice of the day with more query parameters.
func previewQuery(t *testing.T, e *itEnv, fx tenantFx, day time.Time, extra string) (visits, minutes float64) {
	t.Helper()
	d := day.Format("2006-01-02")
	out := e.expect(t, 200, "GET", "/api/v1/invoices/billable?clientId="+fx.ClientID+"&periodStart="+d+"&periodEnd="+d+extra, fx.Tokens["office"], nil)
	for _, l := range out["lines"].([]any) {
		minutes += l.(map[string]any)["quantityMinutes"].(float64)
	}
	return out["visitCount"].(float64), minutes
}

// cancelBody is the cancellation of a visit by who, reached the service at the
// given time ("" leaves the time to the server).
func cancelBody(by, reason string, at time.Time) map[string]any {
	body := map[string]any{"status": "cancelled", "cancelledBy": by, "reason": reason}
	if !at.IsZero() {
		body["cancelledAt"] = rfc(at)
	}
	return body
}

func TestCancelVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(10, 0)
	cancelPath := func(visit string) string { return "/api/v1/visits/" + visit + "/cancel" }
	plannedVisit := func(minutes int) string {
		visit := e.addVisit(t, fx, fx.ClientID, "planned", start, minutes)
		e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, price_cents=3000 WHERE id=$1`, visit)
		return visit
	}

	t.Run("a client cancellation on the day is an outage billed with its planned duration", func(t *testing.T) {
		visit := plannedVisit(30)
		at := yesterdayAt(8, 15)
		out := e.expect(t, 200, "POST", cancelPath(visit), office, cancelBody("client", "Arzttermin", at))
		if out["status"] != "cancelled" || out["statusReason"] != "Arzttermin" || out["cancelledBy"] != "client" ||
			out["shortNotice"] != true || out["cancelledAt"] == nil {
			t.Fatalf("visit after cancel: %v", out)
		}
		if got := e.scalar(t, `SELECT after->>'cancelledBy' || '/' || (after->>'reason') FROM audit_log
			WHERE tenant_id=$1 AND action='cancel' AND entity_id=$2`, fx.ID, visit); got != "client/Arzttermin" {
			t.Fatalf("audit entry: %s", got)
		}
		if n, m := previewQuery(t, e, fx, start, "&outagesOnly=true"); n != 1 || m != 30 {
			t.Fatalf("preview: %v visits, %v minutes, want one outage of 30 minutes", n, m)
		}
		if n, _ := previewMinutes(t, e, fx, start); n != 0 {
			t.Fatalf("an outage is on the invoice to the payer: %v", n)
		}
		e.exec(t, `UPDATE visits SET short_notice=false WHERE id=$1`, visit) // keep later previews clean
	})

	t.Run("a client cancellation on an earlier day strikes the visit", func(t *testing.T) {
		visit := plannedVisit(60)
		out := e.expect(t, 200, "POST", cancelPath(visit), office, cancelBody("client", "Urlaub", start.Add(-18*time.Hour)))
		if out["shortNotice"] != false {
			t.Fatalf("visit after cancel: %v", out)
		}
		if n, _ := previewMinutes(t, e, fx, start); n != 0 {
			t.Fatalf("a struck visit is billable: %v", n)
		}
	})

	t.Run("a service cancellation on the day is no outage", func(t *testing.T) {
		visit := plannedVisit(60)
		out := e.expect(t, 200, "POST", cancelPath(visit), office, cancelBody("service", "Keine Vertretung", yesterdayAt(8, 0)))
		if out["shortNotice"] != false || out["cancelledBy"] != "service" {
			t.Fatalf("visit after cancel: %v", out)
		}
		if n, _ := previewMinutes(t, e, fx, start); n != 0 {
			t.Fatalf("a service cancellation is billable: %v", n)
		}
	})

	t.Run("the time defaults to now", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().Add(72*time.Hour), 60)
		out := e.expect(t, 200, "POST", cancelPath(visit), office, cancelBody("client", "Besuch", time.Time{}))
		at, err := time.Parse(time.RFC3339, out["cancelledAt"].(string))
		if err != nil || time.Since(at) > time.Minute || out["shortNotice"] != false {
			t.Fatalf("visit after cancel: %v (%v)", out, err)
		}
	})

	t.Run("an outage is billed on the invoice without a signature", func(t *testing.T) {
		client := e.addClient(t, fx)
		visit := e.addVisit(t, fx, client, "planned", start, 30)
		e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, signature_data='' WHERE id=$1`, visit)
		e.expect(t, 200, "POST", cancelPath(visit), office, cancelBody("client", "Arzttermin", yesterdayAt(8, 15)))
		d := start.Format("2006-01-02")
		draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
			map[string]any{"clientId": client, "periodStart": d, "periodEnd": d, "outagesOnly": true})
		lines := draft["lines"].([]any)
		if len(lines) != 1 || lines[0].(map[string]any)["quantityMinutes"] != 30.0 || draft["totalCents"] != 1500.0 {
			t.Fatalf("draft invoice: %v", draft)
		}
		if got := e.scalar(t, `SELECT billed_minutes::text FROM visits WHERE id=$1`, visit); got != "30" {
			t.Fatalf("billed_minutes: %s", got)
		}
		if draft["unsignedVisitCount"] != 0.0 {
			t.Fatalf("an outage counts as unsigned: %v", draft["unsignedVisitCount"])
		}
		e.expect(t, 409, "POST", cancelPath(visit), office, cancelBody("client", "nochmal", yesterdayAt(8, 15)))
	})

	t.Run("a cancellation recorded before the caller was stored is not billed", func(t *testing.T) {
		visit := plannedVisit(60)
		e.exec(t, `UPDATE visits SET status='cancelled', short_notice=true WHERE id=$1`, visit)
		if n, _ := previewMinutes(t, e, fx, start); n != 0 {
			t.Fatalf("a legacy cancellation is billable: %v", n)
		}
	})

	t.Run("a visit in progress can be marked missed", func(t *testing.T) {
		visit := e.addVisit(t, fx, fx.ClientID, "in_progress", start, 60)
		out := e.expect(t, 200, "POST", cancelPath(visit), fx.Tokens["pdl"],
			map[string]any{"status": "missed", "reason": "Niemand öffnete"})
		if out["status"] != "missed" || out["shortNotice"] != false || out["cancelledBy"] != "" {
			t.Fatalf("visit after miss: %v", out)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		planned := plannedVisit(60)
		path := cancelPath(planned)
		e.expect(t, 400, "POST", path, office, cancelBody("client", "  ", yesterdayAt(8, 0)))
		e.expect(t, 400, "POST", path, office, cancelBody("", "Arzttermin", yesterdayAt(8, 0)))
		e.expect(t, 400, "POST", path, office, cancelBody("neighbour", "Arzttermin", yesterdayAt(8, 0)))
		e.expect(t, 400, "POST", path, office, cancelBody("client", "Arzttermin", time.Now().Add(time.Hour)))
		e.expect(t, 400, "POST", path, office, cancelBody("client", "Arzttermin", yesterdayAt(11, 30)))
		e.expect(t, 400, "POST", path, office, map[string]any{"status": "completed", "reason": "x"})
		if got := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, planned); got != "planned" {
			t.Fatalf("status after refusals: %s", got)
		}
		for _, role := range []string{"field", "teamlead", "client"} {
			e.expect(t, 403, "POST", path, fx.Tokens[role], cancelBody("client", "x", yesterdayAt(8, 0)))
		}
		done := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
		e.expect(t, 409, "POST", cancelPath(done), office, cancelBody("client", "x", yesterdayAt(8, 0)))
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

	// Story: einsatzkorrekturen: Vergessener Check-out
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

// Story: einsatzkorrekturen: Nachgetragener Einsatz im Nachweis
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
