package db

import (
	"context"
	"os"
	"testing"
	"time"

	"matthias/api/internal/zone"
)

func useZone(t *testing.T, name string) {
	t.Helper()
	t.Setenv("TZ", name)
	previous := time.Local
	if err := zone.Apply(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { time.Local = previous })
}

// A time.Time that is midnight in the service's zone names that day when it
// goes into a DATE column or a ::date cast; the simple protocol must not turn
// it into the previous day by writing it in UTC.
func TestLocalMidnightArgumentKeepsItsDay(t *testing.T) {
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	for _, name := range []string{"Europe/Berlin", "Asia/Tokyo", "America/New_York", "UTC"} {
		t.Run(name, func(t *testing.T) {
			useZone(t, name)
			pool, err := Open(context.Background(), ownerURL)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()

			midnight := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
			var day string
			var sameInstant bool
			if err := pool.QueryRow(context.Background(),
				`SELECT $1::date::text, $1::timestamptz = $2::timestamptz`, midnight, midnight.UTC().Format(time.RFC3339)).
				Scan(&day, &sameInstant); err != nil {
				t.Fatal(err)
			}
			if day != "2026-11-01" {
				t.Errorf("local midnight of 1 November cast to date = %s, want 2026-11-01", day)
			}
			if !sameInstant {
				t.Errorf("the argument no longer names the same instant as %s", midnight.UTC())
			}
		})
	}
}
