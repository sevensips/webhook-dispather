package service

import "time"

// RetryDelays is the backoff schedule from the spec: 10s, 30s, 1m, 5m, 15m.
//
// MaxAttempts caps TOTAL send attempts (including the first one) at 5, per
// "Максимум 5 попыток". That means a delivery's life looks like:
//
//	attempt 1 (immediate) -> fails -> wait 10s
//	attempt 2             -> fails -> wait 30s
//	attempt 3             -> fails -> wait 1m
//	attempt 4             -> fails -> wait 5m
//	attempt 5             -> fails -> status = failed, stop
//
// which only ever consumes the first four delays. The fifth (15m) is kept
// here for fidelity to the spec's list and would come into play if
// MaxAttempts were raised to 6 — worth flagging as a spec ambiguity ("5
// попыток" vs "5 retries after the first try") rather than silently picking
// one reading.
var RetryDelays = []time.Duration{
	10 * time.Second,
	30 * time.Second,
	1 * time.Minute,
	5 * time.Minute,
	15 * time.Minute,
}

const MaxAttempts = 5

// NextDelay returns how long to wait before making the attempt that follows
// lastAttempt (a 1-based attempt number that just failed), and whether that
// next attempt should happen at all.
func NextDelay(lastAttempt int) (time.Duration, bool) {
	if lastAttempt < 1 {
		return 0, false
	}
	nextAttempt := lastAttempt + 1
	if nextAttempt > MaxAttempts {
		return 0, false
	}
	return RetryDelays[lastAttempt-1], true
}
