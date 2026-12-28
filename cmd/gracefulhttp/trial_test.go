package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestShutdown(t *testing.T) {
	for _, tc := range []struct {
		name   string
		budget time.Duration
		late   bool
		want   error
	}{
		{"drain", 3 * time.Second, false, nil},
		{"deadline", 20 * time.Millisecond, true, context.DeadlineExceeded},
		{"already-expired", 0, true, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, err := trial(context.Background(), tc.budget, tc.late)
			if err != nil {
				t.Fatal(err)
			}
			if !errors.Is(o.shutdownErr, tc.want) || o.activeAtReturn != tc.late {
				t.Fatalf("Shutdown=%v active=%t, want %v active=%t", o.shutdownErr, o.activeAtReturn, tc.want, tc.late)
			}
			// Only check event order. A coarse clock can give equal timestamps.
			if tc.late && o.handlerAt < o.shutdownAt || !tc.late && o.handlerAt > o.shutdownAt {
				t.Fatalf("handler exit=%s Shutdown return=%s", o.handlerAt, o.shutdownAt)
			}
			if o.client.status != http.StatusOK || o.client.body != "stock checked\n" {
				t.Fatalf("client=%+v", o.client)
			}
		})
	}
}

func TestProbe(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ctx, cancel := context.WithTimeout(context.Background(), safetyLimit)
	defer cancel()
	// An open listener and a canceled dial must not pass as a refusal.
	if err := probe(ctx, l.Addr().String()); err == nil {
		t.Fatal("accepted an open listener as closed")
	}
	cancel()
	if err := probe(ctx, l.Addr().String()); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled probe: %v", err)
	}
	if _, err := trial(ctx, time.Second, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled trial: %v", err)
	}
}

func TestGateCleanup(t *testing.T) {
	for _, mode := range []string{"app", "request"} {
		t.Run(mode, func(t *testing.T) {
			app, stop := context.WithCancel(context.Background())
			defer stop()
			request, cancel := context.WithCancel(context.Background())
			defer cancel()
			g := newGate()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(request)
			done := make(chan struct{})
			go func() {
				defer close(done)
				g.handler(app).ServeHTTP(rec, req)
			}()
			guard := time.NewTimer(safetyLimit)
			defer guard.Stop()
			select {
			case <-g.entered:
			case <-guard.C:
				t.Fatal("handler did not enter")
			}
			if mode == "app" {
				stop()
			} else {
				cancel()
			}
			select {
			case <-done:
			case <-guard.C:
				t.Fatal("handler did not exit on cancellation")
			}
			if g.exitTime.IsZero() || rec.Body.Len() != 0 {
				t.Fatal("canceled handler must exit without a success body")
			}
		})
	}
}
