package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestSend_SuccessOn2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewDispatcher(func(ctx context.Context, job Job, success bool) {})
	if ok := d.send(Job{TargetURL: srv.URL, Payload: []byte(`{}`)}); !ok {
		t.Fatal("expected success for a 2xx response")
	}
}

func TestSend_FailureOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewDispatcher(func(ctx context.Context, job Job, success bool) {})
	if ok := d.send(Job{TargetURL: srv.URL, Payload: []byte(`{}`)}); ok {
		t.Fatal("expected failure for a 500 response")
	}
}

func TestSend_FailureOnUnreachableHost(t *testing.T) {
	d := NewDispatcher(func(ctx context.Context, job Job, success bool) {})
	if ok := d.send(Job{TargetURL: "http://127.0.0.1:1", Payload: []byte(`{}`)}); ok {
		t.Fatal("expected failure when the target refuses the connection")
	}
}

func TestDispatcher_RunDeliversScheduledJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var mu sync.Mutex
	var called, gotSuccess bool

	d := NewDispatcher(func(ctx context.Context, job Job, success bool) {
		mu.Lock()
		defer mu.Unlock()
		called, gotSuccess = true, success
	})
	d.tickEvery = 10 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx)

	d.Schedule(Job{DeliveryID: 1, TargetURL: srv.URL, Payload: []byte(`{}`), Attempt: 1, ScheduledAt: time.Now()})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		done := called
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	if !called {
		t.Fatal("onResult was never called")
	}
	if !gotSuccess {
		t.Fatal("expected a success result")
	}
}

func TestDispatcher_DoesNotRunJobBeforeItsScheduledTime(t *testing.T) {
	var mu sync.Mutex
	called := false

	d := NewDispatcher(func(ctx context.Context, job Job, success bool) {
		mu.Lock()
		called = true
		mu.Unlock()
	})
	d.tickEvery = 10 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx)

	d.Schedule(Job{DeliveryID: 1, TargetURL: "http://example.invalid", ScheduledAt: time.Now().Add(1 * time.Hour)})

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if called {
		t.Fatal("job scheduled an hour out should not have run yet")
	}
}
