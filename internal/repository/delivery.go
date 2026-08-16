package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-dispatcher/internal/model"
)

type DeliveryRepository struct {
	db *pgxpool.Pool
}

func NewDeliveryRepository(db *pgxpool.Pool) *DeliveryRepository {
	return &DeliveryRepository{db: db}
}

// Create inserts a fresh delivery row (status=pending, attempts=0) for one
// subscription's copy of one event, and returns its id.
func (r *DeliveryRepository) Create(ctx context.Context, eventID string, subscriptionID int64, payload []byte) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx,
		`INSERT INTO deliveries (event_id, subscription_id, payload, status, attempts)
		 VALUES ($1, $2, $3::jsonb, 'pending', 0)
		 RETURNING id`,
		eventID, subscriptionID, string(payload),
	).Scan(&id)
	return id, err
}

// UpdateStatus records the outcome of an attempt: its resulting status, the
// attempt number it represents, and when it happened.
func (r *DeliveryRepository) UpdateStatus(ctx context.Context, id int64, status model.DeliveryStatus, attempts int, lastAttemptAt time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE deliveries SET status = $1, attempts = $2, last_attempt_at = $3 WHERE id = $4`,
		status, attempts, lastAttemptAt, id,
	)
	return err
}

// GetByEventID returns the delivery history for an event, joined with each
// subscription's target_url so the API can return it in one query.
func (r *DeliveryRepository) GetByEventID(ctx context.Context, eventID string) ([]model.Delivery, error) {
	rows, err := r.db.Query(ctx,
		`SELECT d.subscription_id, s.target_url, d.status, d.attempts, d.last_attempt_at
		 FROM deliveries d
		 JOIN subscriptions s ON s.id = d.subscription_id
		 WHERE d.event_id = $1
		 ORDER BY d.id`,
		eventID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []model.Delivery
	for rows.Next() {
		var d model.Delivery
		if err := rows.Scan(&d.SubscriptionID, &d.TargetURL, &d.Status, &d.Attempts, &d.LastAttemptAt); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, rows.Err()
}
