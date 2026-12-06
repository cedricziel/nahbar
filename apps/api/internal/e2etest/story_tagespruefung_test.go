//go:build e2e

package e2etest

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func reviewPath(v feldVisit) string { return "/api/v1/visits/" + v.id + "/review" }

// reviewList is the day review of the world's day as s sees it.
func (w *proofWorld) reviewList(t *testing.T, s *session) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/visit-review?date="+day(w.f.day), nil).items(t)
}

// reviewItem is the entry of v in the day review as s sees it.
func (w *proofWorld) reviewItem(t *testing.T, s *session, v feldVisit) map[string]any {
	t.Helper()
	for _, item := range w.reviewList(t, s) {
		if item["id"] == v.id {
			return item
		}
	}
	t.Fatalf("the day review lacks the visit at %s", v.start.In(time.Local).Format("15:04"))
	return nil
}

// finish has Petra check in at the start of the visit planned at hour and out
// after the given minutes, with a comment on the deviation when one is due.
func (w *proofWorld) finish(t *testing.T, hour, minutes int, comment string) {
	t.Helper()
	v := w.visit(hour)
	if got := feldSend(t, w.petra, v, "checkin", "", feldBody(v.start, w.desk)); got.status != http.StatusOK {
		t.Fatalf("check-in at %d: status %d: %s", hour, got.status, got.body)
	}
	out := feldBody(v.start.Add(time.Duration(minutes)*time.Minute), w.desk)
	if comment != "" {
		out["deviationComment"] = comment
	}
	if got := feldSend(t, w.petra, v, "checkout", "", out); got.status != http.StatusOK {
		t.Fatalf("check-out at %d: status %d: %s", hour, got.status, got.body)
	}
}

// events lists the business events the change log holds for the record.
func (w *proofWorld) events(t *testing.T, entityID string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, item := range w.f.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entityId="+entityID+"&limit=100", nil).items(t) {
		if item["kind"] == "event" {
			out = append(out, item)
		}
	}
	return out
}

// event is the event with the action on the record, or nil.
func (w *proofWorld) event(t *testing.T, entityID, action string) map[string]any {
	t.Helper()
	for _, e := range w.events(t, entityID) {
		if e["action"] == action {
			return e
		}
	}
	return nil
}

func highlights(item map[string]any) []string {
	var out []string
	for _, h := range item["highlights"].([]any) {
		out = append(out, h.(string))
	}
	return out
}

func TestStoriesTagespruefung(t *testing.T) {
	// Story: leistungsfreigabe: Betreuungskraft prüft Einsätze
	t.Run("Betreuungskraft prüft Einsätze", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)

		w.petra.must(t, http.StatusForbidden, "POST", reviewPath(v), nil)
		w.petra.must(t, http.StatusForbidden, "GET", "/api/v1/visit-review?date="+day(w.f.day), nil)
		if got := w.reviewItem(t, w.nicole, v); got["reviewedAt"] != nil {
			t.Fatalf("visit after the refusal = %v, want it unreviewed", got)
		}
	})

	// Story: leistungsfreigabe: Nicole prüft Einsätze eines anderen Teams
	t.Run("Nicole prüft Einsätze eines anderen Teams", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)
		other := w.f.teamLeadIn(t, e2ePrefix+" Anders")

		other.must(t, http.StatusNotFound, "POST", reviewPath(v), nil)
		if got := w.reviewItem(t, w.nicole, v); got["reviewedAt"] != nil {
			t.Fatalf("visit after the refusal = %v, want it unreviewed", got)
		}
	})

	// Story: leistungsfreigabe: Einsätze des Vortags mit Plan und Ist
	t.Run("Einsätze des Vortags mit Plan und Ist", func(t *testing.T) {
		w := newProofWorld(t, 3, 0)
		other := w.f.teamLeadIn(t, e2ePrefix+" Anders")

		for _, hour := range w.hours {
			v := w.visit(hour)
			item := w.reviewItem(t, w.nicole, v)
			if item["clientName"] != w.f.clientName || item["status"] != "completed" || item["reviewedAt"] != nil {
				t.Fatalf("entry of the visit at %d = %v, want Frau Meier, completed and unreviewed", hour, item)
			}
			for field, want := range map[string]time.Time{
				"plannedStart": v.start, "plannedEnd": v.start.Add(time.Hour),
				"actualStart": v.start.Add(2 * time.Minute), "actualEnd": v.start.Add(58 * time.Minute),
			} {
				if got := parseTime(t, item[field]); !got.Equal(want) {
					t.Fatalf("%s of the visit at %d = %s, want %s", field, hour, got, want)
				}
			}
		}
		for _, item := range w.reviewList(t, other) {
			if item["clientName"] == w.f.clientName {
				t.Fatalf("a team lead of another team sees the visit %v", item)
			}
		}
	})

	// Story: leistungsfreigabe: Abweichung hervorgehoben
	t.Run("Abweichung hervorgehoben", func(t *testing.T) {
		w := newProofWorld(t, 0, 3)
		w.finish(t, 8, 70, "")
		const reason = e2ePrefix + " Frau Meier ist im Krankenhaus"
		w.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+w.visit(9).id+"/cancel",
			map[string]any{"status": "cancelled", "cancelledBy": "client", "reason": reason,
				"cancelledAt": w.f.day.AddDate(0, 0, -1).Add(18 * time.Hour).Format(time.RFC3339)})
		const comment = e2ePrefix + " Frau Meier wollte reden"
		w.finish(t, 10, 105, comment)

		late := w.reviewItem(t, w.nicole, w.visit(10))
		if !slices.Equal(highlights(late), []string{"deviation"}) || late["deviationComment"] != comment {
			t.Fatalf("entry of the 105 minute visit = %v, want it highlighted with its comment", late)
		}
		cancelled := w.reviewItem(t, w.nicole, w.visit(9))
		if !slices.Equal(highlights(cancelled), []string{"cancelled"}) || cancelled["statusReason"] != reason {
			t.Fatalf("entry of the cancelled visit = %v, want it highlighted with its reason", cancelled)
		}
		if got := highlights(w.reviewItem(t, w.nicole, w.visit(8))); len(got) != 0 {
			t.Fatalf("highlights of the 70 minute visit = %v, want none", got)
		}
	})

	// Story: leistungsfreigabe: Einsatz einzeln freigeben
	t.Run("Einsatz einzeln freigeben", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)

		item := w.nicole.must(t, http.StatusOK, "POST", reviewPath(v), nil).object(t)
		if item["reviewedAt"] == nil || !strings.Contains(item["reviewedByName"].(string), "Teamleitung") {
			t.Fatalf("visit after the review = %v, want it reviewed by Nicole", item)
		}
		if got := w.reviewItem(t, w.nicole, v); got["reviewedAt"] == nil {
			t.Fatalf("day review after the release = %v", got)
		}
		event := w.event(t, v.id, "review")
		if event == nil || !strings.Contains(event["actorName"].(string), "Teamleitung") {
			t.Fatalf("audit log lacks the release by Nicole: %v", w.events(t, v.id))
		}
	})

	// Story: leistungsfreigabe: Einsätze gesammelt freigeben
	t.Run("Einsätze gesammelt freigeben", func(t *testing.T) {
		w := newProofWorld(t, 3, 1)
		running := w.visit(11)
		if got := feldSend(t, w.petra, running, "checkin", "", feldBody(running.start, w.desk)); got.status != http.StatusOK {
			t.Fatalf("check-in: status %d: %s", got.status, got.body)
		}
		ids := make([]string, 0, len(w.hours))
		for _, hour := range w.hours {
			ids = append(ids, w.visit(hour).id)
		}

		result := w.nicole.must(t, http.StatusOK, "POST", "/api/v1/visit-review/release", map[string]any{"visitIds": ids}).object(t)
		if released := result["released"].([]any); len(released) != 3 {
			t.Fatalf("release result = %v, want three released visits", result)
		}
		refused := result["refused"].([]any)
		if len(refused) != 1 {
			t.Fatalf("release result = %v, want one refused visit", result)
		}
		if item := refused[0].(map[string]any); item["visitId"] != running.id || item["reason"] != "not_finished" ||
			!strings.Contains(item["message"].(string), "noch nicht abgeschlossen") {
			t.Fatalf("refusal = %v, want the running visit with a German reason", item)
		}
		for _, hour := range w.hours {
			reviewed := w.reviewItem(t, w.nicole, w.visit(hour))["reviewedAt"] != nil
			if reviewed != (hour != 11) {
				t.Fatalf("visit at %d reviewed = %v", hour, reviewed)
			}
		}
	})

	// Story: leistungsfreigabe: Geplanter Einsatz freigeben
	t.Run("Geplanter Einsatz freigeben", func(t *testing.T) {
		w := newProofWorld(t, 0, 1)
		v := w.visit(8)

		refused := w.nicole.must(t, http.StatusConflict, "POST", reviewPath(v), nil).object(t)
		if refused["message"] == nil || refused["reason"] != "not_finished" {
			t.Fatalf("review of a planned visit = %v, want 409 with a German message", refused)
		}
		if got := w.reviewItem(t, w.nicole, v); got["reviewedAt"] != nil {
			t.Fatalf("visit after the refusal = %v, want it unreviewed", got)
		}
	})

	correct := func(w *proofWorld, minutes int, reason string) map[string]any {
		v := w.visit(8)
		return map[string]any{
			"actualStart": v.start.Add(2 * time.Minute).Format(time.RFC3339),
			"actualEnd":   v.start.Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339),
			"reason":      reason,
		}
	}

	// Story: leistungsfreigabe: Nicole korrigiert das Ende
	t.Run("Nicole korrigiert das Ende", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)
		const reason = e2ePrefix + " Check-out zu spät gedrückt"

		w.nicole.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v.id+"/review-times", correct(w, 50, reason))
		if got := parseTime(t, w.visitAsOffice(t, v)["actualEnd"]); !got.Equal(v.start.Add(50 * time.Minute)) {
			t.Fatalf("actual end = %s, want it corrected", got)
		}
		event := w.event(t, v.id, "correct_times")
		if event == nil || !strings.Contains(event["actorName"].(string), "Teamleitung") {
			t.Fatalf("audit log lacks the correction by Nicole: %v", w.events(t, v.id))
		}
		before, after := event["before"].(map[string]any), event["after"].(map[string]any)
		if !parseTime(t, before["actualEnd"]).Equal(v.start.Add(58*time.Minute)) ||
			!parseTime(t, after["actualEnd"]).Equal(v.start.Add(50*time.Minute)) || after["reason"] != reason {
			t.Fatalf("audit entry = before %v, after %v, want old and new end and the reason", before, after)
		}
	})

	// Story: leistungsfreigabe: Korrektur ohne Grund
	t.Run("Korrektur ohne Grund", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)

		refused := w.nicole.must(t, http.StatusBadRequest, "PUT", "/api/v1/visits/"+v.id+"/review-times", correct(w, 50, " ")).object(t)
		if message, _ := refused["message"].(string); !strings.Contains(message, "Grund") {
			t.Fatalf("correction without reason = %v, want a German message asking for it", refused)
		}
		if got := parseTime(t, w.visitAsOffice(t, v)["actualEnd"]); !got.Equal(v.start.Add(58 * time.Minute)) {
			t.Fatalf("actual end = %s, want it unchanged", got)
		}
	})

	// Story: leistungsfreigabe: Korrektur nach der Prüfung
	t.Run("Korrektur nach der Prüfung", func(t *testing.T) {
		w := newProofWorld(t, 1, 0)
		v := w.visit(8)
		w.nicole.must(t, http.StatusOK, "POST", reviewPath(v), nil)

		w.f.office.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v.id+"/actual-times", correct(w, 50, e2ePrefix+" Uhrzeit falsch erfasst"))
		if got := w.reviewItem(t, w.nicole, v); got["reviewedAt"] != nil {
			t.Fatalf("visit after the correction = %v, want it unreviewed again", got)
		}
	})
}
