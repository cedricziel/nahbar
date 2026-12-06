//go:build e2e

package e2etest

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// proofSignature is a 1×1 PNG as the apps send a drawn signature.
const proofSignature = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII="

// proofWorld is what the service-proof stories share: Frau Meier, an E2E client
// with her own login, Petra's visits for her, and Nicole, a team lead of
// Petra's team. Everything is named "E2E " and ended when the test finishes.
type proofWorld struct {
	f      *feldFixture
	meier  *session
	nicole *session
	petra  *session
	month  string
	hours  []int
}

// newProofWorld plans one visit per hour for Frau Meier on the fixture's day,
// publishes them and has Petra check in and out of the first done visits
// without a signature. The remaining open visits stay planned.
func newProofWorld(t *testing.T, done, open int) *proofWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	desk := feldSpot{51.22, 6.78}
	f := newFeldFixture(t, office, desk, feldSpot{51.20, 6.75})
	w := &proofWorld{f: f, month: f.day.Format("2006-01")}
	for hour := 8; hour < 8+done+open; hour++ {
		w.hours = append(w.hours, hour)
	}
	f.plan(t, w.hours...)
	f.publish(t)
	w.petra = f.login(t)
	for _, hour := range w.hours[:done] {
		v := f.visits[hour]
		for _, step := range []struct {
			action string
			after  int
		}{{"checkin", 2}, {"checkout", 58}} {
			at := v.start.Add(time.Duration(step.after) * time.Minute)
			if got := feldSend(t, w.petra, v, step.action, "", feldBody(at, desk)); got.status != http.StatusOK {
				t.Fatalf("%s: status %d: %s", step.action, got.status, got.body)
			}
		}
	}
	w.meier = f.loginAs(t, "client", map[string]any{"clientId": f.clientID})
	w.nicole = f.teamLead(t)
	return w
}

// teamLead logs in a team lead of the fixture's team, who is not its employee.
func (f *feldFixture) teamLead(t *testing.T) *session {
	t.Helper()
	today := time.Now().In(time.Local)
	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Teamleitung " + rand.Text()[:8], "email": "",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": e2ePrefix, "location": "Düsseldorf", "homeAddress": f.homeLabel,
		"startDate": day(today.AddDate(0, -3, 0)), "active": true,
	}
	id := f.office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		f.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	})
	return f.loginAs(t, "teamlead", map[string]any{"employeeId": id})
}

// visit is the visit planned at the given hour.
func (w *proofWorld) visit(hour int) feldVisit { return w.f.visits[hour] }

// signVisit has s sign the visit the way the client app does.
func signVisit(t *testing.T, s *session, v feldVisit) response {
	t.Helper()
	return s.send(t, "POST", "/api/v1/visits/"+v.id+"/client-signature", map[string]any{"signatureData": proofSignature}, nil)
}

// signAll has Frau Meier sign the visits planned at the hours.
func (w *proofWorld) signAll(t *testing.T, hours ...int) {
	t.Helper()
	for _, hour := range hours {
		if got := signVisit(t, w.meier, w.visit(hour)); got.status != http.StatusOK {
			t.Fatalf("signing the visit at %d: status %d: %s", hour, got.status, got.body)
		}
	}
}

func (w *proofWorld) proofPath() string {
	return "/api/v1/clients/" + w.f.clientID + "/care-proof"
}

// proof is Frau Meier's service proof for the world's month as s sees it.
func (w *proofWorld) proof(t *testing.T, s *session) map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", w.proofPath()+"?month="+w.month, nil).object(t)
}

// missing is the overview of missing signatures as s sees it.
func (w *proofWorld) missing(t *testing.T, s *session) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/care-proofs?month="+w.month, nil).items(t)
}

// listed returns the overview entry of Frau Meier, or nil when she is not in it.
func (w *proofWorld) listed(t *testing.T, s *session) map[string]any {
	t.Helper()
	for _, item := range w.missing(t, s) {
		if item["clientId"] == w.f.clientID {
			return item
		}
	}
	return nil
}

// visitAsOffice is the visit as the office sees it, signature fields included.
func (w *proofWorld) visitAsOffice(t *testing.T, v feldVisit) map[string]any {
	t.Helper()
	return w.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v.id, nil).object(t)
}

// auditActions lists the actions the change log records for Frau Meier's
// service proofs, with the name of who did them.
func (w *proofWorld) auditActions(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, item := range w.f.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=care_proof&limit=200", nil).items(t) {
		var after struct {
			ClientID string `json:"clientId"`
			Month    string `json:"month"`
		}
		if raw, ok := item["after"]; ok && raw != nil {
			b, _ := json.Marshal(raw)
			_ = json.Unmarshal(b, &after)
		}
		if item["kind"] == "event" && after.ClientID == w.f.clientID && after.Month == w.month {
			name, _ := item["actorName"].(string)
			out[item["action"].(string)] = name
		}
	}
	return out
}

// completedThisMonth records a short visit that ended a moment ago, so the
// client has billable work in the current month, which no release has covered.
func (f *feldFixture) completedThisMonth(t *testing.T) {
	t.Helper()
	now := time.Now().In(time.Local)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	end := now.Add(-time.Second)
	begin := end.Add(-30 * time.Minute)
	if begin.Before(midnight) {
		begin = midnight
	}
	if !end.After(begin) {
		t.Skip("too close to midnight to record a visit that has ended today")
	}
	f.office.must(t, http.StatusCreated, "POST", "/api/v1/visits", map[string]any{
		"clientId": f.clientID, "employeeId": f.employeeID, "serviceTypeId": f.serviceTypeID,
		"actualStart": begin.Format(time.RFC3339), "actualEnd": end.Format(time.RFC3339),
		"reason": e2ePrefix + " Nachtrag " + f.run,
	})
}

// currentMonthDraft is a draft invoice for the client's visit of the current month.
func (f *feldFixture) currentMonthDraft(t *testing.T) string {
	t.Helper()
	first, last := monthBounds(time.Now())
	return f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
		"clientId": f.clientID, "periodStart": day(first), "periodEnd": day(last),
	}).object(t)["id"].(string)
}

func TestStoriesLeistungsfreigabe(t *testing.T) {
	// Story: leistungsfreigabe: Frau Meier unterschreibt einen Einsatz
	t.Run("Frau Meier unterschreibt einen Einsatz", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)
		if got := w.visitAsOffice(t, v); got["signatureSource"] != "" || got["signedAt"] != nil {
			t.Fatalf("visit before signing = %v, want it unsigned", got)
		}

		signed := signVisit(t, w.meier, v)
		if signed.status != http.StatusOK {
			t.Fatalf("signing: status %d: %s", signed.status, signed.body)
		}
		if got := signed.object(t); got["signed"] != true || got["signedAt"] == nil || got["signatureSource"] != "client_app" {
			t.Fatalf("visit after signing, as Frau Meier sees it = %v", got)
		}
		got := w.visitAsOffice(t, v)
		if got["signatureSource"] != "client_app" || got["signedAt"] == nil || got["signatureData"] != proofSignature {
			t.Fatalf("visit after signing, as the office sees it = %v", got)
		}
	})

	// Story: leistungsfreigabe: Nachträgliche Unterschrift
	t.Run("Nachträgliche Unterschrift", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)

		if got := signVisit(t, w.meier, v); got.status != http.StatusOK {
			t.Fatalf("signing days later: status %d: %s", got.status, got.body)
		}
		signedAt := parseTime(t, w.visitAsOffice(t, v)["signedAt"])
		if age := time.Since(signedAt); age < 0 || age > time.Minute {
			t.Fatalf("signed at %s, want the time of signing, not of the visit", signedAt)
		}
		if signedAt.Sub(v.start) < 12*time.Hour {
			t.Fatalf("signed at %s, want it long after the visit at %s", signedAt, v.start)
		}
	})

	// Story: leistungsfreigabe: Einsatz noch nicht abgeschlossen
	t.Run("Einsatz noch nicht abgeschlossen", func(t *testing.T) {
		w := newProofWorld(t, 0, 1)
		v := w.visit(8)

		got := signVisit(t, w.meier, v)
		body := got.object(t)
		if got.status != http.StatusConflict || body["message"] == nil || body["reason"] != "not_completed" {
			t.Fatalf("signing a planned visit: status %d: %s, want 409 with a German message", got.status, got.body)
		}
		if seen := w.visitAsOffice(t, v); seen["signatureSource"] != "" || seen["status"] != "planned" {
			t.Fatalf("visit after the refusal = %v, want it unchanged", seen)
		}
	})

	// Story: leistungsfreigabe: Einsatz einer anderen Kundin
	t.Run("Einsatz einer anderen Kundin", func(t *testing.T) {
		w, other := newProofWorld(t, 1, 0), newProofWorld(t, 1, 0)
		v := other.visit(8)

		if got := signVisit(t, w.meier, v); got.status != http.StatusForbidden {
			t.Fatalf("signing another client's visit: status %d: %s, want 403", got.status, got.body)
		}
		if seen := other.visitAsOffice(t, v); seen["signatureSource"] != "" || seen["signedAt"] != nil {
			t.Fatalf("visit after the refusal = %v, want it unchanged", seen)
		}
	})

	// Story: leistungsfreigabe: Monatsunterschrift
	t.Run("Monatsunterschrift", func(t *testing.T) {
		w := newProofWorld(t, 4, 0)

		signed := w.meier.must(t, http.StatusOK, "POST", w.proofPath()+"/signature",
			map[string]any{"month": w.month, "signatureData": proofSignature}).object(t)
		if signed["status"] != "freigegeben" || signed["signedAt"] == nil {
			t.Fatalf("service proof after the monthly signature = %v", signed)
		}
		if got := w.proof(t, w.nicole); got["status"] != "freigegeben" || got["visitCount"] != 4.0 {
			t.Fatalf("service proof Nicole sees = %v", got)
		}
	})

	// Story: leistungsfreigabe: Alle Einsätze einzeln unterschrieben
	t.Run("Alle Einsätze einzeln unterschrieben", func(t *testing.T) {
		w := newProofWorld(t, 4, 0)

		w.signAll(t, 8, 9, 10)
		if got := w.proof(t, w.meier); got["status"] != "offen" {
			t.Fatalf("service proof with three of four visits signed = %v, want it open", got)
		}
		w.signAll(t, 11)
		if got := w.proof(t, w.meier); got["status"] != "freigegeben" || got["signedAt"] != nil {
			t.Fatalf("service proof with every visit signed = %v, want it released without a monthly signature", got)
		}
	})

	// Story: leistungsfreigabe: Unterschrift fehlt
	t.Run("Unterschrift fehlt", func(t *testing.T) {
		w := newProofWorld(t, 4, 0)

		w.signAll(t, 8, 9, 10)
		got := w.proof(t, w.nicole)
		unsigned, _ := got["unsignedVisits"].([]any)
		if got["status"] != "offen" || len(unsigned) != 1 || unsigned[0].(map[string]any)["id"] != w.visit(11).id {
			t.Fatalf("service proof Nicole sees = %v, want it open with the fourth visit unsigned", got)
		}
	})

	// Story: leistungsfreigabe: Nicole vermerkt Papier
	t.Run("Nicole vermerkt Papier", func(t *testing.T) {
		w := newProofWorld(t, 2, 0)

		noted := w.nicole.must(t, http.StatusOK, "PUT", w.proofPath()+"/paper?month="+w.month, nil).object(t)
		if noted["status"] != "freigegeben" || noted["paperAt"] == nil {
			t.Fatalf("service proof after the paper note = %v", noted)
		}
		actor, ok := w.auditActions(t)["paper_signature"]
		if !ok || !strings.Contains(actor, "Teamleitung") {
			t.Fatalf("audit log shows the paper note by %q (recorded: %v), want Nicole", actor, ok)
		}
	})

	// Story: leistungsfreigabe: Papiervermerk zurücknehmen
	t.Run("Papiervermerk zurücknehmen", func(t *testing.T) {
		w := newProofWorld(t, 2, 0)
		w.nicole.must(t, http.StatusOK, "PUT", w.proofPath()+"/paper?month="+w.month, nil)

		withdrawn := w.nicole.must(t, http.StatusOK, "DELETE", w.proofPath()+"/paper?month="+w.month, nil).object(t)
		if withdrawn["status"] != "offen" || withdrawn["paperAt"] != nil {
			t.Fatalf("service proof after withdrawing the note = %v", withdrawn)
		}
		if _, ok := w.auditActions(t)["paper_signature_withdrawn"]; !ok {
			t.Fatalf("audit log lacks the withdrawal: %v", w.auditActions(t))
		}
	})

	// Story: leistungsfreigabe: Betreuungskraft vermerkt Papier
	t.Run("Betreuungskraft vermerkt Papier", func(t *testing.T) {
		w := newProofWorld(t, 2, 0)

		w.petra.must(t, http.StatusForbidden, "PUT", w.proofPath()+"/paper?month="+w.month, nil)
		if got := w.proof(t, w.nicole); got["status"] != "offen" || got["paperAt"] != nil {
			t.Fatalf("service proof after the refused note = %v, want it unchanged", got)
		}
	})

	// Story: leistungsfreigabe: Nicole sieht fehlende Unterschriften
	t.Run("Nicole sieht fehlende Unterschriften", func(t *testing.T) {
		w, other := newProofWorld(t, 2, 0), newProofWorld(t, 1, 0)
		other.signAll(t, 8)

		entry := w.listed(t, w.nicole)
		unsigned, _ := entry["unsignedVisits"].([]any)
		if entry == nil || entry["status"] != "offen" || len(unsigned) != 2 {
			t.Fatalf("overview entry of Frau Meier = %v, want it open with two unsigned visits", entry)
		}
		for i, hour := range []int{8, 9} {
			if unsigned[i].(map[string]any)["id"] != w.visit(hour).id {
				t.Fatalf("unsigned visits = %v, want the visits at 8 and 9 o'clock", unsigned)
			}
		}
		if got := other.listed(t, w.nicole); got != nil {
			t.Fatalf("overview lists the client with every visit signed: %v", got)
		}
	})

	// Story: leistungsfreigabe: Papier zählt als unterschrieben
	t.Run("Papier zählt als unterschrieben", func(t *testing.T) {
		w := newProofWorld(t, 2, 0)
		if w.listed(t, w.nicole) == nil {
			t.Fatal("overview lacks Frau Meier before the paper note")
		}

		w.nicole.must(t, http.StatusOK, "PUT", w.proofPath()+"/paper?month="+w.month, nil)
		if got := w.listed(t, w.nicole); got != nil {
			t.Fatalf("overview still lists Frau Meier after the paper note: %v", got)
		}
	})

	// Story: leistungsfreigabe: Kundin öffnet die Übersicht
	t.Run("Kundin öffnet die Übersicht", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)

		w.meier.must(t, http.StatusForbidden, "GET", "/api/v1/care-proofs?month="+w.month, nil)
	})

	// Story: leistungsfreigabe: Betreuungskraft prüft Einsätze
	t.Run("Betreuungskraft prüft Einsätze", func(t *testing.T) {
		pending(t, "Berechtigung zum Prüfen und Freigeben fehlt")
	})

	// Story: leistungsfreigabe: Nicole prüft Einsätze eines anderen Teams
	t.Run("Nicole prüft Einsätze eines anderen Teams", func(t *testing.T) {
		pending(t, "Berechtigung zum Prüfen und Freigeben fehlt")
	})

	// Story: leistungsfreigabe: Einsätze des Vortags mit Plan und Ist
	t.Run("Einsätze des Vortags mit Plan und Ist", func(t *testing.T) {
		pending(t, "Tagesprüfung fehlt")
	})

	// Story: leistungsfreigabe: Abweichung hervorgehoben
	t.Run("Abweichung hervorgehoben", func(t *testing.T) {
		pending(t, "Tagesprüfung fehlt")
	})

	// Story: leistungsfreigabe: Einsatz einzeln freigeben
	t.Run("Einsatz einzeln freigeben", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Einsätze gesammelt freigeben
	t.Run("Einsätze gesammelt freigeben", func(t *testing.T) {
		pending(t, "Sammelfreigabe fehlt")
	})

	// Story: leistungsfreigabe: Geplanter Einsatz freigeben
	t.Run("Geplanter Einsatz freigeben", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Nicole korrigiert das Ende
	t.Run("Nicole korrigiert das Ende", func(t *testing.T) {
		pending(t, "Zeitkorrektur durch die Teamleitung fehlt, einsatzkorrekturen vergibt sie nur Büro und PDL")
	})

	// Story: leistungsfreigabe: Korrektur ohne Grund
	t.Run("Korrektur ohne Grund", func(t *testing.T) {
		pending(t, "Zeitkorrektur durch die Teamleitung fehlt")
	})

	// Story: leistungsfreigabe: Korrektur nach der Prüfung
	t.Run("Korrektur nach der Prüfung", func(t *testing.T) {
		pending(t, "Prüfstatus fehlt")
	})

	// Story: leistungsfreigabe: Übersicht Anfang Dezember
	t.Run("Übersicht Anfang Dezember", func(t *testing.T) {
		pending(t, "Übersicht des Vormonats fehlt")
	})

	// Story: leistungsfreigabe: Freigabe mit Offenem
	t.Run("Freigabe mit Offenem", func(t *testing.T) {
		w := newProofWorld(t, 2, 1)

		refused := w.nicole.must(t, http.StatusConflict, "POST", "/api/v1/care-proofs/release", map[string]any{"month": w.month}).object(t)
		if refused["reason"] != "month_open" || refused["message"] == nil {
			t.Fatalf("release with open items = %v, want 409 with a German message", refused)
		}
		var openVisits []string
		for _, item := range refused["openVisits"].([]any) {
			item := item.(map[string]any)
			if item["clientName"] == w.f.clientName {
				openVisits = append(openVisits, fmt.Sprintf("%s %v", parseTime(t, item["plannedStart"]).In(time.Local).Format("15:04"), item["reason"]))
			}
		}
		if len(openVisits) != 3 {
			t.Fatalf("open visits of Frau Meier = %v, want the two unreviewed and the planned one", openVisits)
		}
		missing := false
		for _, item := range refused["missingSignatures"].([]any) {
			missing = missing || item.(map[string]any)["clientName"] == w.f.clientName
		}
		if !missing {
			t.Fatalf("release answer names no missing signature of Frau Meier: %v", refused["missingSignatures"])
		}
		if got := w.proof(t, w.nicole); got["status"] == "gesperrt" || got["lockedAt"] != nil {
			t.Fatalf("service proof after the refused release = %v, want it not locked", got)
		}
	})

	// Story: leistungsfreigabe: Alles geprüft und unterschrieben
	t.Run("Alles geprüft und unterschrieben", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Änderung ohne Begründung
	t.Run("Änderung ohne Begründung", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Änderung mit Begründung
	t.Run("Änderung mit Begründung", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Kundin und Betreuungskraft im gesperrten Monat
	t.Run("Kundin und Betreuungskraft im gesperrten Monat", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Rechnung vor der Monatsfreigabe
	t.Run("Rechnung vor der Monatsfreigabe", func(t *testing.T) {
		w := newProofWorld(t, 0, 0)
		w.f.completedThisMonth(t)
		draft := w.f.currentMonthDraft(t)

		for _, confirm := range []bool{false, true} {
			refused := w.f.office.must(t, http.StatusConflict, "POST", "/api/v1/invoices/"+draft+"/issue",
				map[string]any{"confirmUnsigned": confirm}).object(t)
			if refused["reason"] != "month_not_released" || refused["message"] == nil {
				t.Fatalf("issuing before the release (confirmUnsigned=%v) = %v, want 409 month_not_released", confirm, refused)
			}
		}
		if got := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+draft, nil).object(t); got["status"] != "draft" {
			t.Fatalf("invoice after the refusal = %v, want a draft", got)
		}
	})

	// Story: leistungsfreigabe: Rechnung nach der Monatsfreigabe
	t.Run("Rechnung nach der Monatsfreigabe", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Monat vor der Einführung
	t.Run("Monat vor der Einführung", func(t *testing.T) {
		pending(t, "Einführungsmonat fehlt")
	})
}
