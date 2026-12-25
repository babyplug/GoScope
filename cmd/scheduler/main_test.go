package main

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	original := runtime.GOMAXPROCS(0)
	for _, n := range []int{0, 3, 19} {
		want := reference(n)
		for _, tick := range []clock{nil, timer} {
			for _, p := range []int{1, 2, 4} {
				for _, w := range []int{1, 4, 16} {
					s, err := run(context.Background(), want, w, p, tick)
					if err != nil {
						t.Fatalf("n=%d P%d W%d wait=%t: %v", n, p, w, tick != nil, err)
					}
					if s.peak > min(n, w) || (n > 0 && s.peak < 1) {
						t.Fatalf("n=%d W%d peak=%d", n, w, s.peak)
					}
					if runtime.GOMAXPROCS(0) != original {
						t.Fatal("GOMAXPROCS not restored")
					}
				}
			}
		}
	}
}

func TestVerify(t *testing.T) {
	want := []uint64{13, 17}
	for _, tc := range []struct {
		name    string
		results []result
		valid   bool
	}{
		{"reordered", []result{{1, 17}, {0, 13}}, true},
		{"missing", []result{{0, 13}}, false},
		{"duplicate", []result{{0, 13}, {1, 17}, {0, 13}}, false},
		{"wrong sum", []result{{0, 17}, {1, 13}}, false},
		{"negative", []result{{-1, 13}}, false},
		{"out of range", []result{{2, 17}}, false},
	} {
		ch := make(chan result, len(tc.results))
		for _, r := range tc.results {
			ch <- r
		}
		close(ch)
		if err := verify(ch, want); (err == nil) != tc.valid {
			t.Errorf("%s: err=%v", tc.name, err)
		}
	}
}

func TestCancelDuringWait(t *testing.T) {
	previous := runtime.GOMAXPROCS(2)
	defer runtime.GOMAXPROCS(previous)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	const workers = 4
	var waiting sync.WaitGroup
	waiting.Add(workers)
	never := make(chan time.Time)
	tick := func() <-chan time.Time {
		// Called while evaluating the select. No job can finish before cancellation.
		waiting.Done()
		return never
	}
	finished := make(chan error, 1)
	go func() {
		_, err := run(ctx, reference(workers), workers, 1, tick)
		finished <- err
	}()
	waiting.Wait()
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
	if runtime.GOMAXPROCS(0) != 2 {
		t.Fatal("GOMAXPROCS not restored after cancellation")
	}
}
