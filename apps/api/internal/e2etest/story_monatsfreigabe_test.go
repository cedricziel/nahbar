//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// ownTeamWorld is a proof world whose Petra and Nicole belong to a team that
// exists only for this test, so that releasing its month covers nothing else.
func ownTeamWorld(t *testing.T, done int) *proofWorld {
	t.Helper()
	return newProofWorldIn(t, done, 0, e2ePrefix+" Team "+strings.ToLower(rand.Text()[:6]))
}

// reviewAll has Nicole release every visit of the world in the day review.
func (w *proofWorld) reviewAll(t *testing.T) {
	t.Helper()
	ids := make([]string, 0, len(w.hours))
	for _, hour := range w.hours {
		ids = append(ids, w.visit(hour).id)
	}
	result := w.nicole.must(t, http.StatusOK, "POST", "/api/v1/visit-review/release", map[string]any{"visitIds": ids}).object(t)
	if refused := result["refused"].([]any); len(refused) != 0 {
		t.Fatalf("day review refused visits: %v", refused)
	}
}

// release has Nicole release the world's month for billing.
func (w *proofWorld) release(t *testing.T) response {
	t.Helper()
	return w.nicole.send(t, "POST", "/api/v1/care-proofs/release", map[string]any{"month": w.month}, nil)
}

// lockedWorld is a world whose visits are reviewed and signed and whose month
// Nicole has released.
func lockedWorld(t *testing.T, done int) *proofWorld {
	t.Helper()
	w := ownTeamWorld(t, done)
	w.reviewAll(t)
	w.signAll(t, w.hours...)
	if got := w.release(t); got.status != http.StatusOK {
		t.Fatalf("release: status %d: %s", got.status, got.body)
	}
	return w
}

// monthOverview is the overview of the world's month as s sees it.
func (w *proofWorld) monthOverview(t *testing.T, s *session) map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/care-proofs/overview?month="+w.month, nil).object(t)
}

// changeBody is a correction of the visit's end to 50 minutes after its start.
func (w *proofWorld) changeBody(hour int, extra map[string]any) map[string]any {
	v := w.visit(hour)
	body := map[string]any{
		"actualStart": v.start.Add(2 * time.Minute).Format(time.RFC3339),
		"actualEnd":   v.start.Add(50 * time.Minute).Format(time.RFC3339),
		"reason":      "Uhrzeit falsch erfasst",
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func TestStoriesMonatsfreigabe(t *testing.T) {
	// Story: leistungsfreigabe: Übersicht Anfang Dezember
	t.Run("Übersicht Anfang Dezember", func(t *testing.T) {
		w := ownTeamWorld(t, 4)
		for _, hour := range w.hours[:2] {
			w.nicole.must(t, http.StatusOK, "POST", reviewPath(w.visit(hour)), nil)
		}
		w.signAll(t, 8, 9)

		got := w.monthOverview(t, w.nicole)
		if got["visitCount"] != 4.0 || got["reviewedCount"] != 2.0 || got["unreviewedCount"] != 2.0 || got["unsignedCount"] != 2.0 {
			t.Fatalf("overview = %v, want 4 visits, 2 reviewed, 2 unreviewed and 2 unsigned", got)
		}
		proofs := got["proofs"].([]any)
		if len(proofs) != 1 || proofs[0].(map[string]any)["clientName"] != w.f.clientName || proofs[0].(map[string]any)["status"] != "offen" {
			t.Fatalf("proofs in the overview = %v, want Frau Meier with an open proof", proofs)
		}
		if got["locked"] != false {
			t.Fatalf("overview of an open month = %v, want it not locked", got)
		}
		w.meier.must(t, http.StatusForbidden, "GET", "/api/v1/care-proofs/overview?month="+w.month, nil)
	})

	// Story: leistungsfreigabe: Alles geprüft und unterschrieben
	t.Run("Alles geprüft und unterschrieben", func(t *testing.T) {
		w := ownTeamWorld(t, 3)
		w.reviewAll(t)
		w.signAll(t, w.hours...)

		released := w.release(t)
		if released.status != http.StatusOK || released.object(t)["lockedCount"] != 1.0 {
			t.Fatalf("release: status %d: %s, want one locked proof", released.status, released.body)
		}
		if got := w.proof(t, w.nicole); got["status"] != "gesperrt" || got["lockedAt"] == nil {
			t.Fatalf("service proof after the release = %v, want it locked", got)
		}
		if got := w.monthOverview(t, w.nicole); got["locked"] != true {
			t.Fatalf("overview after the release = %v, want it locked", got)
		}
		found := false
		for _, e := range w.f.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=care_proof&limit=200", nil).items(t) {
			found = found || e["kind"] == "event" && e["action"] == "release_month" &&
				strings.Contains(fmt.Sprint(e["after"]), w.f.clientID)
		}
		if !found {
			t.Fatal("audit log lacks the month release naming Frau Meier")
		}
	})

	// Story: leistungsfreigabe: Änderung ohne Begründung
	t.Run("Änderung ohne Begründung", func(t *testing.T) {
		w := lockedWorld(t, 2)
		v := w.visit(8)

		refused := w.nicole.must(t, http.StatusConflict, "PUT", "/api/v1/visits/"+v.id+"/review-times", w.changeBody(8, nil)).object(t)
		if message, _ := refused["message"].(string); !strings.Contains(message, "gesperrt") || refused["reason"] != "locked_justification_required" {
			t.Fatalf("change without justification = %v, want 409 saying the month is locked", refused)
		}
		if got := parseTime(t, w.visitAsOffice(t, v)["actualEnd"]); !got.Equal(v.start.Add(58 * time.Minute)) {
			t.Fatalf("actual end = %s, want it unchanged", got)
		}
	})

	// Story: leistungsfreigabe: Änderung mit Begründung
	t.Run("Änderung mit Begründung", func(t *testing.T) {
		w := lockedWorld(t, 2)
		v := w.visit(8)
		const justification = "Kundin hat den Fehler nach der Freigabe gemeldet"

		w.nicole.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v.id+"/review-times",
			w.changeBody(8, map[string]any{"lockedMonthReason": justification}))
		if got := parseTime(t, w.visitAsOffice(t, v)["actualEnd"]); !got.Equal(v.start.Add(50 * time.Minute)) {
			t.Fatalf("actual end = %s, want the correction", got)
		}
		if got := w.proof(t, w.nicole); got["status"] != "gesperrt" {
			t.Fatalf("service proof after the change = %v, want it still locked", got)
		}
		event := w.event(t, v.id, "correct_times")
		after, _ := event["after"].(map[string]any)
		if event == nil || after["lockedMonthReason"] != justification || after["reason"] != "Uhrzeit falsch erfasst" {
			t.Fatalf("audit entry = %v, want both the reason and the justification", event)
		}
	})

	// Story: leistungsfreigabe: Kundin und Betreuungskraft im gesperrten Monat
	t.Run("Kundin und Betreuungskraft im gesperrten Monat", func(t *testing.T) {
		w := ownTeamWorld(t, 3)
		w.reviewAll(t)
		w.signAll(t, 8, 9)
		w.meier.must(t, http.StatusOK, "POST", w.proofPath()+"/signature", map[string]any{"month": w.month, "signatureData": proofSignature})
		if got := w.release(t); got.status != http.StatusOK {
			t.Fatalf("release: status %d: %s", got.status, got.body)
		}

		signing := signVisit(t, w.meier, w.visit(10))
		if body := signing.object(t); signing.status != http.StatusConflict || body["reason"] != "locked" {
			t.Fatalf("Frau Meier signing in a locked month: status %d: %s, want 409 locked", signing.status, signing.body)
		}
		v := w.visit(8)
		replay := feldSend(t, w.petra, v, "checkout", "", feldBody(v.start.Add(58*time.Minute), w.desk))
		if body := replay.object(t); replay.status != http.StatusConflict || body["reason"] != "locked" {
			t.Fatalf("Petra sending a late check-out: status %d: %s, want 409 locked", replay.status, replay.body)
		}
		if got := w.visitAsOffice(t, w.visit(10)); got["signatureSource"] != "" {
			t.Fatalf("visit after the refusals = %v, want it unsigned", got)
		}
	})

	// Story: leistungsfreigabe: Rechnung nach der Monatsfreigabe
	t.Run("Rechnung nach der Monatsfreigabe", func(t *testing.T) {
		w := ownTeamWorld(t, 2)
		first, last := monthBounds(w.f.day)
		draft := w.f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": w.f.clientID, "periodStart": day(first), "periodEnd": day(last),
		}).object(t)["id"].(string)
		w.reviewAll(t)
		w.signAll(t, w.hours...)
		if got := w.release(t); got.status != http.StatusOK {
			t.Fatalf("release: status %d: %s", got.status, got.body)
		}

		issued := w.f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+draft+"/issue", map[string]any{}).object(t)
		t.Cleanup(func() {
			w.f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+draft+"/cancel",
				map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		if issued["status"] != "issued" {
			t.Fatalf("invoice after the release = %v, want it issued", issued)
		}
	})

	// Story: leistungsfreigabe: Monat vor der Einführung
	t.Run("Monat vor der Einführung", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 2, 40})
		first, last := monthBounds(f.day)
		draft := f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": f.clientID, "periodStart": day(first), "periodEnd": day(last),
		}).object(t)["id"].(string)

		issued := f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+draft+"/issue", map[string]any{"confirmUnsigned": true}).object(t)
		t.Cleanup(func() {
			f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+draft+"/cancel",
				map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		if issued["status"] != "issued" {
			t.Fatalf("invoice for a month before the introduction = %v, want it issued without a release", issued)
		}
	})
}
