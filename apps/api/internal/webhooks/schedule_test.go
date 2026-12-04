package webhooks

import (
	"testing"
	"time"
)

func TestRetryDelayFollowsTheSchedule(t *testing.T) {
	want := []time.Duration{
		time.Minute, 5 * time.Minute, 30 * time.Minute,
		2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
	}
	for i, w := range want {
		got, retry := RetryDelay(i + 1)
		if !retry || got != w {
			t.Errorf("after attempt %d: %v, %v; want %v, true", i+1, got, retry, w)
		}
	}
}

func TestRetryStopsAfterEightAttempts(t *testing.T) {
	if MaxAttempts != 8 {
		t.Fatalf("MaxAttempts = %d, want 8", MaxAttempts)
	}
	if d, retry := RetryDelay(8); retry {
		t.Errorf("attempt 8 retries after %v", d)
	}
	if _, retry := RetryDelay(100); retry {
		t.Error("attempt 100 retries")
	}
}
