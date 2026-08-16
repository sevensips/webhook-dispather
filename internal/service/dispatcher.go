package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"webhook-dispatcher/internal/model"
	"webhook-dispatcher/internal/repository"
	"webhook-dispatcher/internal/worker"
)

// DispatchResult is what POST /events reports back to the caller.
type DispatchResult struct {
	EventID      string
	DispatchedTo int
}

// Dispatcher fans events out to subscriptions and owns the retry policy for
// the worker it drives (see onAttemptResult). It's the "логика рассылки" +
// "логика повторов" halves of the design living together, since the retry
// decision genuinely depends on what just got dispatched.
type Dispatcher struct {
	subRepo *repository.SubscriptionRepository
	delRepo *repository.DeliveryRepository
	worker  *worker.Dispatcher
}

// NewDispatcher wires the dispatcher to its own worker, using its own
// onAttemptResult method as the worker's result callback.
func NewDispatcher(subRepo *repository.SubscriptionRepository, delRepo *repository.DeliveryRepository) *Dispatcher {
	d := &Dispatcher{subRepo: subRepo, delRepo: delRepo}
	d.worker = worker.NewDispatcher(d.onAttemptResult)
	return d
}

// Worker exposes the underlying worker so main() can start its Run loop.
func (d *Dispatcher) Worker() *worker.Dispatcher {
	return d.worker
}

// DispatchEvent creates the delivery bookkeeping rows synchronously (so the
// caller gets an accurate dispatched_to count back immediately) but hands
// the actual HTTP sends off to the worker, so the API responds right away —
// the same shape Stripe/GitHub webhook senders use.
func (d *Dispatcher) DispatchEvent(ctx context.Context, eventType string, payload json.RawMessage) (*DispatchResult, error) {
	eventID := uuid.NewString()

	subs, err := d.subRepo.FindByEventType(ctx, eventType)
	if err != nil {
		return nil, err
	}

	for _, sub := range subs {
		deliveryID, err := d.delRepo.Create(ctx, eventID, sub.ID, payload)
		if err != nil {
			return nil, err
		}
		d.worker.Schedule(worker.Job{
			DeliveryID:  deliveryID,
			TargetURL:   sub.TargetURL,
			Payload:     payload,
			Attempt:     1,
			ScheduledAt: time.Now(),
		})
	}

	return &DispatchResult{EventID: eventID, DispatchedTo: len(subs)}, nil
}

// GetDeliveries returns the delivery history for one event.
func (d *Dispatcher) GetDeliveries(ctx context.Context, eventID string) ([]model.Delivery, error) {
	return d.delRepo.GetByEventID(ctx, eventID)
}

// onAttemptResult implements worker.ResultHandler. This is where
// RetryDelays / NextDelay actually get applied: record the outcome, and on
// failure decide whether and when to schedule another attempt.
func (d *Dispatcher) onAttemptResult(ctx context.Context, job worker.Job, success bool) {
	now := time.Now()

	if success {
		_ = d.delRepo.UpdateStatus(ctx, job.DeliveryID, model.StatusDelivered, job.Attempt, now)
		return
	}

	if delay, retry := NextDelay(job.Attempt); retry {
		_ = d.delRepo.UpdateStatus(ctx, job.DeliveryID, model.StatusPending, job.Attempt, now)
		d.worker.Schedule(worker.Job{
			DeliveryID:  job.DeliveryID,
			TargetURL:   job.TargetURL,
			Payload:     job.Payload,
			Attempt:     job.Attempt + 1,
			ScheduledAt: now.Add(delay),
		})
		return
	}

	_ = d.delRepo.UpdateStatus(ctx, job.DeliveryID, model.StatusFailed, job.Attempt, now)
}
