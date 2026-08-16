package model

import "time"

// DeliveryStatus is the lifecycle state of a single subscription's copy of
// a single event.
type DeliveryStatus string

const (
	StatusPending   DeliveryStatus = "pending"
	StatusDelivered DeliveryStatus = "delivered"
	StatusFailed    DeliveryStatus = "failed"
)

// Delivery is one row of delivery history, joined with its subscription's
// target_url for convenience when returned from the API.
type Delivery struct {
	ID             int64          `json:"-"`
	EventID        string         `json:"-"`
	SubscriptionID int64          `json:"subscription_id"`
	TargetURL      string         `json:"target_url"`
	Status         DeliveryStatus `json:"status"`
	Attempts       int            `json:"attempts"`
	LastAttemptAt  *time.Time     `json:"last_attempt_at,omitempty"`
}
