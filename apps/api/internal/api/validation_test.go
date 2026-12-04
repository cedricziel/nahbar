package api

import (
	"testing"
	"time"
)

func TestIsFutureDayComparesCalendarDatesInLocalZone(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	previous := time.Local
	time.Local = berlin
	t.Cleanup(func() { time.Local = previous })

	day := func(offset int) time.Time {
		parsed, err := parseDate(truncateDay(time.Now()).AddDate(0, 0, offset).Format(dayLayout))
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	if isFutureDay(day(0)) {
		t.Error("today counts as future")
	}
	if isFutureDay(day(-1)) {
		t.Error("yesterday counts as future")
	}
	if !isFutureDay(day(1)) {
		t.Error("tomorrow is not future")
	}
}
