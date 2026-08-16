package service

import "testing"

func TestValidateSubscription(t *testing.T) {
	cases := []struct {
		name      string
		eventType string
		targetURL string
		wantErr   error
	}{
		{"valid https", "payment.success", "https://example.com/webhook", nil},
		{"valid http", "payment.success", "http://example.com/webhook", nil},
		{"empty event type", "", "https://example.com/webhook", ErrInvalidEventType},
		{"blank event type", "   ", "https://example.com/webhook", ErrInvalidEventType},
		{"missing scheme", "payment.success", "example.com/webhook", ErrInvalidTargetURL},
		{"unsupported scheme", "payment.success", "ftp://example.com/webhook", ErrInvalidTargetURL},
		{"not a url at all", "payment.success", "not a url", ErrInvalidTargetURL},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateSubscription(tc.eventType, tc.targetURL); err != tc.wantErr {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}
