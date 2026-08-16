package model

import "time"

// Subscription is a registered listener: "when event_type happens, POST it
// to target_url".
type Subscription struct {
	ID        int64     `json:"id"`
	EventType string    `json:"event_type"`
	TargetURL string    `json:"target_url"`
	CreatedAt time.Time `json:"created_at"`
}
