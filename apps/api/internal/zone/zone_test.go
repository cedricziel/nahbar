package zone

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestNameIsTheTZVariable(t *testing.T) {
	for tz, want := range map[string]string{
		"Europe/Berlin":  "Europe/Berlin",
		":Europe/Berlin": "Europe/Berlin",
		"":               "UTC",
	} {
		t.Setenv("TZ", tz)
		if got := Name(); got != want {
			t.Errorf("TZ=%q: Name() = %q, want %q", tz, got, want)
		}
	}
}

func TestNameDefaultsToUTCWhenTZIsUnset(t *testing.T) {
	t.Setenv("TZ", "Europe/Berlin")
	if err := os.Unsetenv("TZ"); err != nil {
		t.Fatal(err)
	}
	if got := Name(); got != "UTC" {
		t.Errorf("Name() = %q, want UTC", got)
	}
}

func TestApplyMakesTheTZVariableTheLocalZone(t *testing.T) {
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	t.Setenv("TZ", "Asia/Kolkata")

	if err := Apply(); err != nil {
		t.Fatal(err)
	}
	if _, offset := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local).Zone(); offset != 5*3600+1800 {
		t.Errorf("local offset = %ds, want 19800s (Asia/Kolkata)", offset)
	}
}

func TestApplyRejectsAnUnknownZone(t *testing.T) {
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	t.Setenv("TZ", "Mars/Olympus_Mons")

	err := Apply()
	if err == nil {
		t.Fatal("Apply accepted an unknown zone")
	}
	if !strings.Contains(err.Error(), "Mars/Olympus_Mons") || !strings.Contains(err.Error(), "TZ") {
		t.Errorf("error %q does not name the variable and the value", err)
	}
	if time.Local != previous {
		t.Error("a failed Apply changed time.Local")
	}
}
