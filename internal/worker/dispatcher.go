// Package worker is the generic scheduled-job runner: a goroutine fed by a
// channel of new/retried jobs and driven by a ticker that periodically
// checks which of them are due to run. It knows nothing about retry policy
// or the database — it just sends an HTTP POST at the right time and
// reports back whether that succeeded, via a caller-supplied callback.
// The retry *policy* (how many times, how long to wait) lives in
// internal/service, which keeps this package a reusable, dependency-free
// building block.
package worker

import (
	"bytes"
	"context"
	"net/http"
	"sync"
	"time"
)

// Job is one scheduled webhook send: either the first attempt for a new
// delivery, or a retry produced after a previous attempt failed.
type Job struct {
	DeliveryID  int64
	TargetURL   string
	Payload     []byte
	Attempt     int
	ScheduledAt time.Time
}

// ResultHandler is invoked after every attempt with whether it succeeded.
// It is the only way this package talks back to its caller.
type ResultHandler func(ctx context.Context, job Job, success bool)

// Dispatcher is the in-app retry queue described in the tech stack:
// goroutines + channels for the queue itself, driven by a ticker.
type Dispatcher struct {
	incoming  chan Job
	client    *http.Client
	onResult  ResultHandler
	tickEvery time.Duration

	mu      sync.Mutex
	pending []Job
}

func NewDispatcher(onResult ResultHandler) *Dispatcher {
	return &Dispatcher{
		incoming:  make(chan Job, 256),
		client:    &http.Client{Timeout: 10 * time.Second},
		onResult:  onResult,
		tickEvery: 1 * time.Second,
	}
}

// Schedule queues a job (new or retried) to be picked up by the worker loop.
// Safe to call concurrently, including from within a ResultHandler.
func (d *Dispatcher) Schedule(job Job) {
	d.incoming <- job
}

// Run starts the worker loop and blocks until ctx is cancelled. Call it in
// its own goroutine, e.g. `go dispatcher.Worker().Run(ctx)`.
func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(d.tickEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case job := <-d.incoming:
			d.mu.Lock()
			d.pending = append(d.pending, job)
			d.mu.Unlock()
		case <-ticker.C:
			d.runDue(ctx)
		}
	}
}

// runDue splits pending into jobs whose time has come and jobs that still
// need to wait, then fires the due ones off concurrently.
func (d *Dispatcher) runDue(ctx context.Context) {
	now := time.Now()

	d.mu.Lock()
	var due, remaining []Job
	for _, j := range d.pending {
		if j.ScheduledAt.After(now) {
			remaining = append(remaining, j)
		} else {
			due = append(due, j)
		}
	}
	d.pending = remaining
	d.mu.Unlock()

	for _, j := range due {
		go d.attempt(ctx, j)
	}
}

func (d *Dispatcher) attempt(ctx context.Context, j Job) {
	ok := d.send(j)
	d.onResult(ctx, j, ok)
}

// send POSTs the payload and reports success as "got a 2xx response".
func (d *Dispatcher) send(j Job) bool {
	req, err := http.NewRequest(http.MethodPost, j.TargetURL, bytes.NewReader(j.Payload))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
