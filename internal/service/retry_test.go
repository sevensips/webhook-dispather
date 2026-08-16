package service

import (
	"testing"
	"time"
)

func TestNextDelay(t *testing.T) {
	cases := []struct {
		name        string
		lastAttempt int
		wantDelay   time.Duration
		wantRetry   bool
	}{
		{"after attempt 1, wait 10s then try 2", 1, 10 * time.Second, true},
		{"after attempt 2, wait 30s then try 3", 2, 30 * time.Second, true},
		{"after attempt 3, wait 1m then try 4", 3, 1 * time.Minute, true},
		{"after attempt 4, wait 5m then try 5", 4, 5 * time.Minute, true},
		{"after attempt 5 (the last one), stop", 5, 0, false},
		{"invalid attempt number is rejected", 0, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			delay, retry := NextDelay(tc.lastAttempt)
			if retry != tc.wantRetry {
				t.Fatalf("retry = %v, want %v", retry, tc.wantRetry)
			}
			if retry && delay != tc.wantDelay {
				t.Fatalf("delay = %v, want %v", delay, tc.wantDelay)
			}
		})
	}
}

func TestMaxAttemptsMatchesSpec(t *testing.T) {
	if MaxAttempts != 5 {
		t.Fatalf("MaxAttempts = %d, spec requires 5", MaxAttempts)
	}
}
