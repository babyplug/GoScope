package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func TestTimeoutCancelRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := probe(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestBatch(t *testing.T) {
	for _, limit := range []int{1, 4, 16} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// No service can finish until all available slots have been used.
			release := make(chan struct{})
			var active, peak atomic.Int32
			service := func(ctx context.Context) error {
				n := active.Add(1)
				defer active.Add(-1)
				for old := peak.Load(); n > old; old = peak.Load() {
					if peak.CompareAndSwap(old, n) {
						if int(n) == limit {
							close(release)
						}
						break
					}
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-release:
					return nil
				}
			}
			s, err := batch(ctx, limit, service)
			if err != nil {
				t.Fatal(err)
			}
			if int(peak.Load()) != limit || active.Load() != 0 || s.inUse != 0 {
				t.Fatalf("peak=%d active=%d InUse=%d", peak.Load(), active.Load(), s.inUse)
			}
			if limit == callers && (s.waitCount != 0 || s.waitDuration != 0) {
				t.Fatalf("unexpected wait with a slot per caller: %+v", s)
			}
		})
	}
}

func TestDriverErrorAndReuse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	failure := errors.New("simulated execution failure")
	var attempts atomic.Int32
	sim := &simulator{service: func(context.Context) error {
		if attempts.Add(1) == 1 {
			return failure
		}
		return nil
	}}
	db := sim.pool(1)
	defer func() {
		if err := sim.shutdown(db); err != nil {
			t.Error(err)
		}
	}()
	if _, err := request(ctx, db); !errors.Is(err, failure) {
		t.Fatalf("got %v, want driver error", err)
	}
	if n := db.Stats().InUse; n != 0 {
		t.Fatalf("InUse=%d after error", n)
	}
	if _, err := request(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestCanceledBatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s, err := batch(ctx, 1, func(context.Context) error {
		t.Error("pre-canceled caller reached driver")
		return nil
	})
	if !errors.Is(err, context.Canceled) || s.inUse != 0 {
		t.Fatalf("sample=%+v err=%v", s, err)
	}
}
