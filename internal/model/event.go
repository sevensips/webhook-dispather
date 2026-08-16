package model

import "encoding/json"

// Event is an incoming fact ("payment.success") that gets fanned out to
// every subscription registered for its EventType.
type Event struct {
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}
