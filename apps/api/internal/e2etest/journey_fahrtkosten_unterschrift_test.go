//go:build e2e

package e2etest

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change
// fahrtkostenabrechnung-unterschrift (task 1.6), walked as one story through
// the public API: two employees drive to a client, the office submits and
// approves their travel statements, both are told to sign, the office cannot
// sign for them, Petra signs and Peter does not, and the PDF, the single CSV
// and the payroll export of the month carry exactly that difference (the
// export holds Petra only). It
// carries no "Story:" tag: every scenario it touches is tagged on the finer
// tests of travel_signature_integration_test.go.
func TestJourneyFahrtkostenUnterschrift(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	tenant := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
	lat, _ := tenant["officeLat"].(float64)
	lng, _ := tenant["officeLng"].(float64)
	clientAt := feldSpot{lat + 0.01, lng}
	home := feldSpot{lat + 0.25, lng + 0.05}

	// Each employee drives to a client; the check-in records the trip.
	petra := newFeldFixtureIn(t, office, clientAt, home, e2ePrefix)
	peter := newFeldFixtureIn(t, office, clientAt, home, e2ePrefix)
	month := petra.day.Format("2006-01")
	statements := map[string]string{}
	for _, f := range []*feldFixture{petra, peter} {
		f.plan(t, 9)
		v := f.visits[9]
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkin", feldBody(v.start, clientAt))
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/checkout", feldBody(v.start.Add(time.Hour), clientAt))
		if trips := office.must(t, http.StatusOK, "GET", "/api/v1/trips?employeeId="+f.employeeID+"&month="+month, nil).items(t); len(trips) == 0 {
			t.Fatalf("the visit of %s created no trip", f.employeeID)
		}
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/travel-statements/generate",
			map[string]any{"employeeId": f.employeeID, "month": month}).object(t)["id"].(string)
		statements[f.employeeID] = id
		office.must(t, http.StatusOK, "POST", "/api/v1/travel-statements/"+id+"/submit", nil)
	}
	petraSession, peterSession := petra.login(t), peter.login(t)
	petraPath := "/api/v1/travel-statements/" + statements[petra.employeeID]
	peterPath := "/api/v1/travel-statements/" + statements[peter.employeeID]

	// Submitted statements do not wait for a signature and cannot be signed.
	if got := statementOf(t, petraSession, statements[petra.employeeID])["signatureState"]; got != "not_required" {
		t.Fatalf("submitted statement: signatureState %v, want not_required", got)
	}
	if res := petraSession.send(t, "POST", petraPath+"/sign", map[string]any{"signature": proofSignature}, nil); res.status != http.StatusConflict {
		t.Fatalf("signing a submitted statement: status %d: %s, want 409", res.status, res.body)
	}

	// The approval tells both employees to sign.
	office.must(t, http.StatusOK, "POST", petraPath+"/approve", nil)
	office.must(t, http.StatusOK, "POST", peterPath+"/approve", nil)
	germanMonth := fmt.Sprintf("%s %d", []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August",
		"September", "Oktober", "November", "Dezember"}[petra.day.Month()-1], petra.day.Year())
	want := "Deine Fahrtkostenabrechnung " + germanMonth + " ist genehmigt und wartet auf deine Unterschrift."
	for name, s := range map[string]*session{"Petra": petraSession, "Peter": peterSession} {
		var texts []string
		for _, n := range s.must(t, http.StatusOK, "GET", "/api/v1/notices", nil).items(t) {
			texts = append(texts, n["text"].(string))
		}
		if len(texts) != 1 || texts[0] != want {
			t.Fatalf("%s's notices = %q, want [%q]", name, texts, want)
		}
	}
	if got := statementOf(t, petraSession, statements[petra.employeeID])["signatureState"]; got != "open" {
		t.Fatalf("approved statement: signatureState %v, want open", got)
	}

	// The PDF before the signature carries the sentence and no image.
	const sentence = "Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe."
	before := office.must(t, http.StatusOK, "GET", petraPath+"/export.pdf", nil)
	if text := strings.Join(strings.Fields(pdftest.Text(before.body)), " "); !strings.Contains(text, sentence) || bytes.Contains(before.body, []byte("/Subtype /Image")) {
		t.Fatalf("pdf before the signature: sentence %v, image %v", strings.Contains(text, sentence), bytes.Contains(before.body, []byte("/Subtype /Image")))
	}

	// Matthias cannot sign for Petra, Peter cannot either; Petra can, once.
	for name, s := range map[string]*session{"office": office, "Peter": peterSession} {
		if res := s.send(t, "POST", petraPath+"/sign", map[string]any{"signature": proofSignature}, nil); res.status != http.StatusForbidden {
			t.Fatalf("%s signs for Petra: status %d: %s, want 403", name, res.status, res.body)
		}
	}
	if res := petraSession.send(t, "POST", petraPath+"/sign", map[string]any{"signature": ""}, nil); res.status != http.StatusUnprocessableEntity {
		t.Fatalf("empty signature: status %d: %s, want 422", res.status, res.body)
	}
	signed := petraSession.must(t, http.StatusOK, "POST", petraPath+"/sign", map[string]any{"signature": proofSignature}).object(t)
	if signed["signatureState"] != "signed" || !strings.HasPrefix(signed["signedAt"].(string), day(localToday())) {
		t.Fatalf("signed statement = %v, want signed today", signed)
	}
	if res := petraSession.send(t, "POST", petraPath+"/sign", map[string]any{"signature": proofSignature}, nil); res.status != http.StatusConflict {
		t.Fatalf("second signature: status %d: %s, want 409", res.status, res.body)
	}

	// The office finds Peter among the open signatures, not Petra.
	open := map[string]bool{}
	for _, s := range office.must(t, http.StatusOK, "GET", "/api/v1/travel-statements?signature=open&month="+month, nil).items(t) {
		open[s["employeeId"].(string)] = true
	}
	if open[petra.employeeID] || !open[peter.employeeID] {
		t.Fatalf("open signatures of %s: Petra %v, Peter %v, want only Peter", month, open[petra.employeeID], open[peter.employeeID])
	}
	if res := office.send(t, "GET", "/api/v1/travel-statements?signature=vielleicht", nil, nil); res.status != http.StatusBadRequest {
		t.Fatalf("signature=vielleicht: status %d: %s, want 400", res.status, res.body)
	}

	// The PDF of the signed statement shows sentence, name, date and image.
	after := office.must(t, http.StatusOK, "GET", petraPath+"/export.pdf", nil)
	text := strings.Join(strings.Fields(pdftest.Text(after.body)), " ")
	for _, w := range []string{sentence, e2ePrefix + " Feld " + petra.run, localToday().Format("02.01.2006")} {
		if !strings.Contains(text, w) {
			t.Errorf("signed pdf is missing %q\n%s", w, text)
		}
	}
	if !bytes.Contains(after.body, []byte("/Subtype /Image")) {
		t.Error("the signed pdf carries no signature image")
	}

	// The payroll export names the day for Petra and leaves Peter out.
	payroll := office.must(t, http.StatusOK, "GET", "/api/v1/travel-statements/export.csv?month="+month, nil)
	header, found := "", map[string]string{}
	for i, line := range strings.Split(strings.TrimSpace(strings.TrimPrefix(string(payroll.body), "\ufeff")), "\n") {
		cols := strings.Split(strings.TrimSpace(line), ";")
		if i == 0 {
			header = line
		}
		for _, f := range []*feldFixture{petra, peter} {
			if strings.HasPrefix(line, e2ePrefix+" Feld "+f.run) {
				if len(cols) != 8 {
					t.Fatalf("payroll row %q has %d columns, want 8", line, len(cols))
				}
				found[f.run] = cols[7]
			}
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(header), ";Unterschrieben am") {
		t.Fatalf("payroll header = %q, want a last column Unterschrieben am", header)
	}
	if got, ok := found[petra.run]; !ok || got != localToday().Format("02.01.2006") {
		t.Errorf("Petra's signing date = %q (found %v), want today", got, ok)
	}
	if got, ok := found[peter.run]; ok {
		t.Errorf("the payroll export holds Peter's unsigned statement (signing date %q)", got)
	}
	single := office.must(t, http.StatusOK, "GET", petraPath+"/export.csv", nil)
	lines := strings.Split(strings.TrimPrefix(string(single.body), "\ufeff"), "\n")
	if !strings.HasSuffix(lines[0], ";Unterschrieben am") || !strings.HasSuffix(strings.TrimSpace(lines[1]), ";"+localToday().Format("02.01.2006")) {
		t.Errorf("single csv = %q, want the signing date as last column", lines[:2])
	}
}

// statementOf reads one statement from the caller's list.
func statementOf(t *testing.T, s *session, id string) map[string]any {
	t.Helper()
	for _, item := range s.must(t, http.StatusOK, "GET", "/api/v1/travel-statements", nil).items(t) {
		if item["id"] == id {
			return item
		}
	}
	t.Fatalf("statement %s is not in the list", id)
	return nil
}
