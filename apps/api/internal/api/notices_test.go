package api

import (
	"testing"
	"time"
)

func TestMovedNotice(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2027, 1, day, hour, 0, 0, 0, time.Local) }
	// 5 January 2027 is a Tuesday.
	ch := visitChange{clientName: "Frieda Meier", fromStart: at(5, 9), fromEnd: at(5, 10)}
	cases := []struct {
		name           string
		toStart, toEnd time.Time
		want           string
	}{
		{"later on the same day", at(5, 10), at(5, 11), "Einsatz bei Frieda Meier am Dienstag verschoben: 09:00 Uhr auf 10:00 Uhr"},
		{"to another day", at(6, 10), at(6, 11), "Einsatz bei Frieda Meier verschoben: Dienstag, 09:00 Uhr auf Mittwoch, 10:00 Uhr"},
		{"only the end", at(5, 9), at(5, 11), "Einsatz bei Frieda Meier am Dienstag, 09:00 Uhr, endet jetzt um 11:00 Uhr"},
		{"unchanged", at(5, 9), at(5, 10), ""},
	}
	for _, tc := range cases {
		ch.toStart, ch.toEnd = tc.toStart, tc.toEnd
		if got := movedNotice(ch); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
