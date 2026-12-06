package db

import (
	"context"
	"os"
	"testing"
)

// CURRENT_DATE and ::date on a timestamptz follow the database session zone,
// which the pool takes from TZ, whatever the server is configured with.
func TestOpenSetsTheSessionZoneFromTZ(t *testing.T) {
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	for _, name := range []string{"UTC", "Europe/Berlin", "Asia/Tokyo", "America/New_York"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TZ", name)
			pool, err := Open(context.Background(), ownerURL)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()

			var session string
			var today, nowDate, edge bool
			if err := pool.QueryRow(context.Background(), `
				SELECT current_setting('TimeZone'),
				       CURRENT_DATE = (now() AT TIME ZONE $1)::date,
				       now()::date = (now() AT TIME ZONE $1)::date,
				       -- 00:30 on 1 August in the zone, whatever the offset
				       ((timestamp '2028-08-01 00:30' AT TIME ZONE $1)::date = date '2028-08-01')`, name).
				Scan(&session, &today, &nowDate, &edge); err != nil {
				t.Fatal(err)
			}
			if session != name {
				t.Errorf("session TimeZone = %q, want %q", session, name)
			}
			if !today || !nowDate || !edge {
				t.Errorf("CURRENT_DATE %v, now()::date %v, 00:30 on 1 August in the zone is that day %v; want all true", today, nowDate, edge)
			}
		})
	}
}
