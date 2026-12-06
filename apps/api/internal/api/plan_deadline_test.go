package api

import (
	"net/http/httptest"
	"testing"
	"time"

	"matthias/api/internal/config"
)

func TestPlanDeadlineReminder(t *testing.T) {
	// The week of Monday, 11 January 2027 is due by the end of Thursday, 7 January.
	d := deadlineOf(time.Date(2027, 1, 11, 0, 0, 0, 0, time.UTC))
	at := func(day, hour, minute int) time.Time { return time.Date(2027, 1, day, hour, minute, 0, 0, time.Local) }
	cases := []struct {
		name   string
		now    time.Time
		drafts int
		want   string
	}{
		{"Tuesday before", at(5, 23, 59), 3, ""},
		{"Wednesday before", at(6, 0, 0), 3, "3 Einsätze noch im Entwurf, Frist: Donnerstag"},
		{"Thursday evening", at(7, 23, 59), 1, "1 Einsatz noch im Entwurf, Frist: Donnerstag"},
		{"Friday before", at(8, 0, 0), 1, "1 Einsatz noch im Entwurf, überfällig seit Donnerstag"},
		{"during the week", at(13, 12, 0), 2, "2 Einsätze noch im Entwurf, überfällig seit Donnerstag"},
		{"after the week", at(18, 0, 0), 2, ""},
		{"all published", at(6, 12, 0), 0, ""},
	}
	for _, tc := range cases {
		if got := d.reminder(tc.drafts, tc.now); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	if want := at(8, 0, 0); !d.due.Equal(want) {
		t.Errorf("due %v, want %v", d.due, want)
	}
}

func TestTestClockNeedsTheSetting(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set(testNowHeader, "2027-01-06T10:00:00+01:00")
	want := time.Date(2027, 1, 6, 9, 0, 0, 0, time.UTC)

	if got := (&Server{cfg: config.Config{TestClock: true}}).now(r); !got.Equal(want) {
		t.Errorf("with TEST_CLOCK: %v, want %v", got, want)
	}
	if got := (&Server{}).now(r); got.Equal(want) {
		t.Error("without TEST_CLOCK the header set the time")
	}
}
