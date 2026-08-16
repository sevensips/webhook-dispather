package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-dispatcher/internal/model"
)

// ErrNotFound is returned when a lookup/delete targets a row that doesn't exist.
var ErrNotFound = errors.New("not found")

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, s *model.Subscription) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO subscriptions (event_type, target_url)
		 VALUES ($1, $2)
		 RETURNING id, created_at`,
		s.EventType, s.TargetURL,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *SubscriptionRepository) List(ctx context.Context) ([]model.Subscription, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, event_type, target_url, created_at FROM subscriptions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var s model.Subscription
		if err := rows.Scan(&s.ID, &s.EventType, &s.TargetURL, &s.CreatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// FindByEventType returns every subscription listening for eventType —
// used by the dispatcher to fan an incoming event out.
func (r *SubscriptionRepository) FindByEventType(ctx context.Context, eventType string) ([]model.Subscription, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, event_type, target_url, created_at FROM subscriptions WHERE event_type = $1`,
		eventType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var s model.Subscription
		if err := rows.Scan(&s.ID, &s.EventType, &s.TargetURL, &s.CreatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
