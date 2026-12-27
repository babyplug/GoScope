package main

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestPrimary(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		var alarm chan time.Time
		if enabled {
			alarm = make(chan time.Time)
		}
		r := read(context.Background(), alarm, func(_ context.Context, id int) (string, error) {
			if id != 0 {
				t.Error("unexpected hedge")
			}
			return "primary", nil
		})
		if r.value != "primary" || r.calls != 1 || r.err != nil {
			t.Fatal(r)
		}
	}
	r := read(context.Background(), nil, func(context.Context, int) (string, error) { return "", failed })
	if r.calls != 1 || !errors.Is(r.err, failed) {
		t.Fatal(r)
	}
}

func TestEarlyError(t *testing.T) {
	other := errors.New("secondary error")
	for _, err := range []error{nil, other} {
		r := read(context.Background(), make(chan time.Time), func(_ context.Context, id int) (string, error) {
			if id == 0 {
				return "", failed
			}
			if err != nil {
				return "", err
			}
			return "backup", nil
		})
		if !r.fallback || r.calls != 2 || r.attempts != [2]error{failed, err} {
			t.Fatal(r)
		}
		if err == nil {
			if r.err != nil || r.value != "backup" {
				t.Fatal(r)
			}
		} else if !errors.Is(r.err, failed) || !errors.Is(r.err, other) || r.value != "" {
			t.Fatal(r)
		}
	}
}

// Only the test releases calls. A blocked loser must exit through ctx.Done.
// The outer go test timeout is a deadlock guard, never a latency assertion.
func TestGates(t *testing.T) {
	for _, mode := range []string{"primary", "hedge", "cancel", "both-ready", "hedge-error"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			alarm := make(chan time.Time)
			started := make(chan int, 2)
			gates := [2]chan struct{}{make(chan struct{}), make(chan struct{})}
			var finished atomic.Int32
			backupFailed := make(chan struct{})
			get := func(ctx context.Context, id int) (string, error) {
				defer finished.Add(1)
				started <- id
				if mode == "both-ready" {
					<-gates[0]
					return "same", nil
				}
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-gates[id]:
					if mode == "hedge-error" && id == 1 {
						close(backupFailed)
						return "", failed
					}
					return []string{"A", "B"}[id], nil
				}
			}
			done := make(chan result, 1)
			go func() { defer close(done); done <- read(ctx, alarm, get) }()
			if <-started != 0 {
				t.Fatal("primary must start first")
			}
			close(alarm)
			if <-started != 1 {
				t.Fatal("expected backup")
			}
			switch mode {
			case "cancel":
				cancel()
			case "hedge":
				close(gates[1])
			case "hedge-error":
				close(gates[1])
				<-backupFailed
				close(gates[0])
			default:
				close(gates[0])
			}
			r := <-done
			if _, ok := <-done; ok || finished.Load() != 2 || r.calls != 2 || r.fallback {
				t.Fatal(r, finished.Load())
			}
			if mode == "cancel" {
				if r.err != context.Canceled || r.attempts != [2]error{context.Canceled, context.Canceled} {
					t.Fatal(r)
				}
				return
			}
			if r.err != nil {
				t.Fatal(r)
			}
			switch mode {
			case "both-ready":
				if r.value != "same" || r.attempts != [2]error{} {
					t.Fatal(r)
				}
			case "hedge-error":
				if r.value != "A" || r.attempts[1] != failed {
					t.Fatal(r)
				}
			case "hedge":
				if r.value != "B" || r.attempts[0] != context.Canceled {
					t.Fatal(r)
				}
			case "primary":
				if r.value != "A" || r.attempts[1] != context.Canceled {
					t.Fatal(r)
				}
			}
		})
	}
}

func TestPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := read(ctx, make(chan time.Time), nil)
	if r.calls != 0 || r.err != context.Canceled {
		t.Fatal(r)
	}
}

func TestAccounting(t *testing.T) {
	a := []observation{
		{result{calls: 2, attempts: [2]error{context.Canceled, nil}}, 3},
		{result{calls: 2, fallback: true, attempts: [2]error{failed, nil}}, 1},
		{result{calls: 1, err: failed, attempts: [2]error{failed, nil}}, 2},
	}
	b := []observation{{}, {result: result{err: failed}}, {}}
	m := collect(a, b)
	if m.requests != (counts{2, 1, 0}) || m.calls != (counts{2, 2, 1}) || m.extra != 2 || m.fallback != 1 ||
		!slices.Equal(m.all, []time.Duration{1, 2, 3}) || !slices.Equal(m.paired, []time.Duration{3}) {
		t.Fatal(m)
	}
	if !slices.Equal(workload(22), workload(22)) || slices.Equal(workload(22), workload(23)) {
		t.Fatal("seed")
	}
}
