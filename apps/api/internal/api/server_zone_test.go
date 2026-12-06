package api

import "testing"

func TestServerZoneNameFollowsTheEnvironment(t *testing.T) {
	t.Setenv("TZ", "Europe/Berlin")
	if got := serverZoneName(); got != "Europe/Berlin" {
		t.Errorf("TZ set: got %q, want Europe/Berlin", got)
	}

	t.Setenv("TZ", "")
	if got := serverZoneName(); got != "UTC" {
		t.Errorf("TZ empty: got %q, want UTC", got)
	}
}
