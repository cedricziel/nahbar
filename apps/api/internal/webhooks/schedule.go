package webhooks

import "time"

// retryDelays is the wait after each failed attempt, in order. A delivery that
// still fails after the last one is given up.
var retryDelays = [...]time.Duration{
	time.Minute, 5 * time.Minute, 30 * time.Minute,
	2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
}

// MaxAttempts is the first try plus one retry per delay.
const MaxAttempts = len(retryDelays) + 1

// RetryDelay returns how long to wait after the given failed attempt (1 for
// the first), or false when the delivery has used its attempts.
func RetryDelay(attempt int) (time.Duration, bool) {
	if attempt < 1 || attempt > len(retryDelays) {
		return 0, false
	}
	return retryDelays[attempt-1], true
}
