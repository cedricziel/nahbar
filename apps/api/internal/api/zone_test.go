package api

import (
	"testing"
	"time"

	"matthias/api/internal/zone"
)

// useZone runs the service in the named zone for one test, as TZ does in production.
func useZone(t *testing.T, name string) {
	t.Helper()
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	t.Setenv("TZ", name)
	if err := zone.Apply(); err != nil {
		t.Fatal(err)
	}
}

// The zones lie on both sides of Berlin, so a day boundary moves into the
// neighbouring day for whichever zone the code wrongly assumes.
var serviceZones = []string{"UTC", "Europe/Berlin", "Asia/Tokyo", "America/New_York"}
