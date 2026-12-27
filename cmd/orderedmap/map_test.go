package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func identity(_ context.Context, _ int, x int) (int, error) { return x, nil }
func discard(context.Context, item) error                   { return nil }

func TestDelayedFirst(t *testing.T) {
	for _, input := range [][]int{nil, {}, {7}, {5, 5, 2, 5, 0}, make([]int, 33)} {
		want := make([]int, len(input))
		for i, x := range input {
			want[i] = transform(x)
		}
		for _, ordered := range []bool{false, true} {
			m, err := measure(context.Background(), input, want, ordered)
			if err != nil {
				t.Fatal(err)
			}
			peak, before := 0, max(len(input)-1, 0)
			if ordered {
				peak, before = before, 0
			}
			if m.peak != peak || m.beforeRelease != before {
				t.Fatalf("n=%d ordered=%t got %+v", len(input), ordered, m)
			}
		}
	}
}

func TestBounds(t *testing.T) {
	for _, n := range []int{-1, 0, maxWorkers + 1} {
		if _, err := parallelMap(context.Background(), nil, options{workers: n}, identity, discard); err == nil {
			t.Fatalf("accepted %d workers", n)
		}
	}
	if _, err := parallelMap(context.Background(), make([]int, maxItems+1), options{workers: 1}, identity, discard); err == nil {
		t.Fatal("oversized input")
	}
	for _, n := range []int{1, 3, maxWorkers} {
		var active, peak atomic.Int32
		work := func(ctx context.Context, i, x int) (int, error) {
			v := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); v > old; old = peak.Load() {
				if peak.CompareAndSwap(old, v) {
					break
				}
			}
			return i, nil
		}
		count := 0
		_, err := parallelMap(context.Background(), make([]int, maxItems), options{workers: n, ordered: true}, work, func(_ context.Context, v item) error {
			if v.index != count || v.value != count {
				t.Errorf("position=%d got %+v", count, v)
			}
			count++
			return nil
		})
		if err != nil || count != maxItems || active.Load() != 0 || peak.Load() > int32(n) {
			t.Fatalf("n=%d peak=%d count=%d err=%v", n, peak.Load(), count, err)
		}
	}
}

func TestCancelWhileParked(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, exited := make(chan struct{}), make(chan struct{})
	work := func(ctx context.Context, i, x int) (int, error) {
		if i == 0 {
			close(started)
			<-ctx.Done()
			close(exited)
			return 0, ctx.Err()
		}
		<-started
		return x, nil
	}
	opt := options{workers: 2, ordered: true, accepted: func(int) { cancel() }}
	peak, err := parallelMap(ctx, []int{1, 2}, opt, work, func(context.Context, item) error {
		t.Error("unexpected emission")
		return nil
	})
	if !errors.Is(err, context.Canceled) || peak != 1 {
		t.Fatal(peak, err)
	}
	select {
	case <-exited:
	default:
		t.Fatal("worker still active")
	}
	if _, err := parallelMap(ctx, []int{1}, opt, identity, discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestErrors(t *testing.T) {
	failure := errors.New("failed")
	for _, ordered := range []bool{false, true} {
		started := make(chan struct{})
		work := func(ctx context.Context, i, x int) (int, error) {
			if i == 0 {
				close(started)
				<-ctx.Done()
				return 0, ctx.Err()
			}
			<-started
			return 0, failure
		}
		opt := options{workers: 4, ordered: ordered}
		in := make([]int, 64)
		if _, err := parallelMap(context.Background(), in, opt, work, discard); !errors.Is(err, failure) {
			t.Fatal(err)
		}
		calls := 0
		_, err := parallelMap(context.Background(), in, opt, identity, func(context.Context, item) error {
			calls++
			return failure
		})
		if !errors.Is(err, failure) || calls != 1 {
			t.Fatal(err, calls)
		}
	}
}

func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for id := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			in := []int{id, 2, 2, 0, 7, id, 3, 5, 4}
			for run := range 16 {
				opt := options{workers: 1 + run%5, ordered: run%2 == 0}
				seen := make(map[int]bool)
				_, err := parallelMap(context.Background(), in, opt, identity, func(_ context.Context, v item) error {
					if seen[v.index] || v.value != in[v.index] || (opt.ordered && v.index != len(seen)) {
						return errors.New("bad output")
					}
					seen[v.index] = true
					return nil
				})
				if err != nil || len(seen) != len(in) {
					t.Errorf("seen=%v err=%v", seen, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
