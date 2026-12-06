//go:build e2e

package e2etest

import (
	"net/http"
	"reflect"
	"testing"
	"time"
)

// The E2E employee works one visit per hour from 08:00; each story below
// uses its own visit so none depends on another's state.
const (
	hourStart = 8 + iota
	hourEnd
	hourOffline
	hourReplay
	hourReport
	hourVoice
	hourOtherDay
)

func TestStoriesFeldapp(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	desk := feldSpot{51.22, 6.78}
	f := newFeldFixture(t, office, desk, feldSpot{51.20, 6.75})
	f.plan(t, hourStart, hourEnd, hourOffline, hourReplay, hourReport, hourVoice, hourOtherDay)
	f.publish(t)
	employee := f.login(t)
	colleague := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))

	// Story: feldapp: Tagesplan öffnen
	t.Run("Tagesplan öffnen", func(t *testing.T) {
		items := employee.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(f.day), nil).items(t)
		if len(items) != len(f.visits) {
			t.Fatalf("day plan lists %d visits, want the employee's %d", len(items), len(f.visits))
		}
		var last time.Time
		for _, item := range items {
			start, err := time.Parse(time.RFC3339, item["plannedStart"].(string))
			if err != nil || start.Before(last) {
				t.Fatalf("visit %v starts at %v, want ascending times", item["id"], item["plannedStart"])
			}
			last = start
			for _, field := range []string{"clientName", "clientStreet", "serviceName"} {
				if s, _ := item[field].(string); s == "" {
					t.Errorf("visit %v lacks %s: %v", item["id"], field, item)
				}
			}
			if item["employeeId"] != f.employeeID || item["clientName"] != f.clientName {
				t.Errorf("visit %v is not the employee's visit at %s", item["id"], f.clientName)
			}
		}
		for _, item := range colleague.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(f.day), nil).items(t) {
			for _, v := range f.visits {
				if item["id"] == v.id {
					t.Fatalf("a colleague's day plan lists the employee's visit %v", v.id)
				}
			}
		}
	})

	// Story: feldapp: Einsatz starten
	t.Run("Einsatz starten", func(t *testing.T) {
		v := f.visits[hourStart]
		got := feldSend(t, employee, v, "checkin", "", feldBody(v.start.Add(2*time.Minute), desk))
		if got.status != http.StatusOK {
			t.Fatalf("check-in: status %d: %s", got.status, got.body)
		}
		visit := got.object(t)
		if visit["status"] != "in_progress" || visit["actualStart"] == nil || visit["startPositionMissing"] != false {
			t.Fatalf("started visit = %v, want in_progress with start time and position", visit)
		}
	})

	// Story: feldapp: Einsatz beenden
	t.Run("Einsatz beenden", func(t *testing.T) {
		v := f.visits[hourEnd]
		feldSend(t, employee, v, "checkin", "", feldBody(v.start, desk))
		first := feldSend(t, employee, v, "checkout", "", feldBody(v.start.Add(55*time.Minute), desk))
		if first.status != http.StatusOK {
			t.Fatalf("check-out: status %d: %s", first.status, first.body)
		}
		done := first.object(t)
		if done["status"] != "completed" || done["actualEnd"] == nil {
			t.Fatalf("stopped visit = %v, want completed with an end", done)
		}
		again := feldSend(t, employee, v, "checkout", "", feldBody(v.start.Add(59*time.Minute), desk))
		if again.status != http.StatusOK || again.object(t)["actualEnd"] != done["actualEnd"] {
			t.Fatalf("second check-out: status %d: %s, want the finished visit unchanged", again.status, again.body)
		}
	})

	// Story: feldapp: Zeitstempel einer Offline-Erfassung
	t.Run("Zeitstempel einer Offline-Erfassung", func(t *testing.T) {
		v := f.visits[hourOffline]
		in := v.start.Add(3 * time.Minute)
		started := feldSend(t, employee, v, "checkin", "", feldBody(in, desk)).object(t)
		if got := parseTime(t, started["actualStart"]); !got.Equal(in) {
			t.Fatalf("check-in recorded at %v, want the device time %v", got, in)
		}
		early := feldBody(in.Add(-10*time.Minute), desk)
		early["deviationComment"] = "Gerät hatte die falsche Uhrzeit"
		stopped := feldSend(t, employee, v, "checkout", "", early).object(t)
		if got := parseTime(t, stopped["actualEnd"]); !got.Equal(in) {
			t.Fatalf("check-out before the check-in ended at %v, want the start %v", got, in)
		}

		other := f.visits[hourOtherDay]
		before := time.Now()
		late := feldSend(t, employee, other, "checkin", "", feldBody(other.start.AddDate(0, 0, -2), desk)).object(t)
		if got := parseTime(t, late["actualStart"]); got.Before(before.Add(-time.Minute)) || got.After(time.Now().Add(time.Minute)) {
			t.Fatalf("check-in claimed for another day recorded at %v, want the server time", got)
		}
	})

	// Story: feldapp: Doppelte Übertragung
	t.Run("Doppelte Übertragung", func(t *testing.T) {
		v := f.visits[hourReplay]
		body := feldBody(v.start.Add(time.Minute), desk)
		first := feldSend(t, employee, v, "checkin", "e2e-"+f.run+"-replay", body)
		second := feldSend(t, employee, v, "checkin", "e2e-"+f.run+"-replay", body)
		if first.status != http.StatusOK || second.status != http.StatusOK ||
			second.header.Get("Idempotent-Replayed") != "true" || !reflect.DeepEqual(first.object(t), second.object(t)) {
			t.Fatalf("replay: first %d %s, second %d %s (replayed %q), want the original answer",
				first.status, first.body, second.status, second.body, second.header.Get("Idempotent-Replayed"))
		}
		items := employee.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(f.day), nil).items(t)
		if len(items) != len(f.visits) {
			t.Fatalf("after the replay the day lists %d visits, want %d", len(items), len(f.visits))
		}
	})

	// Story: feldapp: Bericht ist optional
	t.Run("Bericht ist optional", func(t *testing.T) {
		v := f.visits[hourReport]
		feldSend(t, employee, v, "checkin", "", feldBody(v.start, desk))
		done := feldSend(t, employee, v, "checkout", "", feldBody(v.start.Add(50*time.Minute), desk))
		if done.status != http.StatusOK {
			t.Fatalf("check-out without a report: status %d: %s", done.status, done.body)
		}
		if visit := done.object(t); visit["status"] != "completed" || visit["notes"] != "" || visit["voiceNoteUrl"] != "" {
			t.Fatalf("visit without a report = %v, want completed with no notes", visit)
		}
	})

	// Story: feldapp: Sprachmemo aufnehmen
	t.Run("Sprachmemo aufnehmen", func(t *testing.T) {
		v := f.visits[hourVoice]
		feldSend(t, employee, v, "checkin", "", feldBody(v.start, desk))
		wav := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 28)...)
		up := feldUpload(t, employee, v, "sprachmemo.wav", wav, "e2e-"+f.run+"-voice")
		if up.status != http.StatusCreated || up.object(t)["kind"] != "voice" {
			t.Fatalf("voice memo upload: status %d: %s", up.status, up.body)
		}
		listed := employee.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v.id+"/attachments", nil).items(t)
		if len(listed) != 1 || listed[0]["kind"] != "voice" {
			t.Fatalf("attachments of the visit = %v, want the one voice memo", listed)
		}
	})
}

func parseTime(t *testing.T, v any) time.Time {
	t.Helper()
	s, _ := v.(string)
	got, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("time %v: %v", v, err)
	}
	return got
}
