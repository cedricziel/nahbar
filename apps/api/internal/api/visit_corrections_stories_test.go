package api

import (
	"strings"
	"testing"
	"time"
)

func (e *itEnv) visitTimes(t *testing.T, id string) string {
	t.Helper()
	return e.scalar(t, `SELECT status || '|' || coalesce(actual_start::text,'') || '|' || coalesce(actual_end::text,'')
		|| '|' || coalesce(correction_reason,'') FROM visits WHERE id=$1`, id)
}

// Story: einsatzkorrekturen: Betreuungskraft darf nicht korrigieren
func TestACarerCannotCorrectTheTimesOfTheirOwnVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	start := yesterdayAt(9, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
	before := e.visitTimes(t, visit)

	e.expect(t, 403, "PUT", "/api/v1/visits/"+visit+"/actual-times", fx.Tokens["field"], map[string]any{
		"actualStart": rfc(start), "actualEnd": rfc(start.Add(3 * time.Hour)), "reason": "Länger geblieben"})

	if after := e.visitTimes(t, visit); after != before {
		t.Fatalf("the refused correction changed the visit: %s -> %s", before, after)
	}
}

// Story: einsatzkorrekturen: Büro darf korrigieren
func TestTheOfficeCorrectsTheTimesOfAVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	start := yesterdayAt(9, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)

	out := e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/actual-times", fx.Tokens["office"], map[string]any{
		"actualStart": rfc(start.Add(10 * time.Minute)), "actualEnd": rfc(start.Add(100 * time.Minute)), "reason": "Zeiten laut Kundin"})

	if out["correctionReason"] != "Zeiten laut Kundin" {
		t.Fatalf("visit after correction: %v", out)
	}
	if got := e.scalar(t, `SELECT (extract(epoch FROM actual_end-actual_start)/60)::int::text FROM visits WHERE id=$1`, visit); got != "90" {
		t.Fatalf("stored minutes = %s, want the corrected 90", got)
	}
}

// Story: einsatzkorrekturen: Abgesagt wird nicht abgerechnet
func TestCancelledVisitsThatAreNoOutageAreNotInvoiced(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(10, 0)
	done := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
	earlier := e.addVisit(t, fx, fx.ClientID, "planned", start.Add(time.Hour), 60)
	byService := e.addVisit(t, fx, fx.ClientID, "planned", start.Add(2*time.Hour), 60)
	missed := e.addVisit(t, fx, fx.ClientID, "planned", start.Add(3*time.Hour), 60)
	for _, v := range []string{earlier, byService, missed} {
		e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL WHERE id=$1`, v)
	}
	e.expect(t, 200, "POST", "/api/v1/visits/"+earlier+"/cancel", office, cancelBody("client", "Urlaub", start.Add(-30*time.Hour)))
	e.expect(t, 200, "POST", "/api/v1/visits/"+byService+"/cancel", office, cancelBody("service", "Keine Vertretung", start.Add(-90*time.Minute)))
	e.expect(t, 200, "POST", "/api/v1/visits/"+missed+"/cancel", office, map[string]any{"status": "missed", "reason": "Niemand öffnete"})
	d := start.Format(dayLayout)

	invoice := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]any{"clientId": fx.ClientID, "periodStart": d, "periodEnd": d})

	if got := lineTexts(invoice); len(got) != 1 || invoice["totalCents"] != 3000.0 {
		t.Fatalf("invoice lines %v, total %v, want the completed visit only", got, invoice["totalCents"])
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE invoice_id IS NOT NULL AND id <> $1 AND client_id=$2`, done, fx.ClientID); got != "0" {
		t.Fatalf("%s cancelled visits were linked to the invoice", got)
	}
}

// Story: einsatzkorrekturen: Ausfall im Leistungsnachweis
func TestTheProofMarksAnOutageWithItsPlannedDuration(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	client := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL WHERE id=$1`, client)
	start := yesterdayAt(14, 0)
	e.outageOfMinutes(t, fx, client, start, 90)
	d := start.Format(dayLayout)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]any{"clientId": client, "periodStart": d, "periodEnd": d})["id"].(string)

	text := strings.Join(strings.Fields(e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", office)), " ")

	if !strings.Contains(text, "Ausfall (90 Minuten)") {
		t.Fatalf("proof does not mark the outage:\n%s", text)
	}
}

// Story: einsatzkorrekturen: Ende in der Zukunft
func TestACorrectionEndingInTheFutureChangesNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	start := yesterdayAt(9, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
	before := e.visitTimes(t, visit)

	out := e.expect(t, 400, "PUT", "/api/v1/visits/"+visit+"/actual-times", fx.Tokens["office"], map[string]any{
		"actualStart": rfc(start), "actualEnd": rfc(time.Now().Add(2 * time.Hour)), "reason": "Später gegangen"})

	if out["error"] == nil || out["error"] == "" {
		t.Fatalf("refusal lacks a message: %v", out)
	}
	if after := e.visitTimes(t, visit); after != before {
		t.Fatalf("the refused correction changed the visit: %s -> %s", before, after)
	}
}

// Story: einsatzkorrekturen: Einsatz auf ausgestellter Rechnung
func TestAVisitOnAnIssuedInvoiceCannotBeCorrected(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	start := yesterdayAt(9, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)
	e.invoice(t, fx, visit)
	before := e.visitTimes(t, visit)

	out := e.expect(t, 409, "PUT", "/api/v1/visits/"+visit+"/actual-times", fx.Tokens["office"], map[string]any{
		"actualStart": rfc(start), "actualEnd": rfc(start.Add(2 * time.Hour)), "reason": "Länger geblieben"})

	if msg, _ := out["message"].(string); !strings.Contains(msg, "abgerechnet") {
		t.Fatalf("refusal = %v, want the message that the visit is already invoiced", out)
	}
	if after := e.visitTimes(t, visit); after != before {
		t.Fatalf("the refused correction changed the visit: %s -> %s", before, after)
	}
}

// Story: einsatzkorrekturen: Nachtrag wird abgerechnet
func TestABackfilledVisitIsOnTheInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(14, 0)
	e.expect(t, 201, "POST", "/api/v1/visits", office, map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
		"actualStart": rfc(start), "actualEnd": rfc(start.Add(time.Hour)), "reason": "Handy leer"})
	d := start.Format(dayLayout)

	invoice := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]any{"clientId": fx.ClientID, "periodStart": d, "periodEnd": d})

	lines := invoice["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["quantityMinutes"] != 60.0 || lines[0].(map[string]any)["description"] != "Einzelbetreuung" {
		t.Fatalf("invoice lines: %v, want 60 minutes of the chosen service", lines)
	}
}

// Story: einsatzkorrekturen: Zeiten eines abgeschlossenen Einsatzes
func TestCorrectedTimesCountForTheInvoiceAndTheHistoryKeepsBoth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	start := yesterdayAt(9, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", start, 60)

	e.expect(t, 200, "PUT", "/api/v1/visits/"+visit+"/actual-times", office, map[string]any{
		"actualStart": rfc(start), "actualEnd": rfc(start.Add(30 * time.Minute)), "reason": "Zeiten laut Kundin"})

	if n, m := previewMinutes(t, e, fx, start); n != 1 || m != 30 {
		t.Fatalf("preview: %v visits, %v minutes, want the corrected 30", n, m)
	}
	d := start.Format(dayLayout)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]any{"clientId": fx.ClientID, "periodStart": d, "periodEnd": d})["id"].(string)
	if text := e.pdfText(t, "/api/v1/invoices/"+id+"/proof.pdf", office); !strings.Contains(text, "30") || !strings.Contains(text, "korrigiert") {
		t.Fatalf("proof lacks the corrected duration:\n%s", text)
	}
	oldEnd := e.scalar(t, `SELECT before->>'actual_end' FROM entity_changes WHERE entity='visit' AND entity_id=$1
		AND 'actual_end' = ANY(changed_fields) ORDER BY seq DESC LIMIT 1`, visit)
	newEnd := e.scalar(t, `SELECT after->>'actual_end' FROM entity_changes WHERE entity='visit' AND entity_id=$1
		AND 'actual_end' = ANY(changed_fields) ORDER BY seq DESC LIMIT 1`, visit)
	if oldEnd == "" || newEnd == "" || oldEnd == newEnd {
		t.Fatalf("history holds old end %q and new end %q, want both and different", oldEnd, newEnd)
	}
}
