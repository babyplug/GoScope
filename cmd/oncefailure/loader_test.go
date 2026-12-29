package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestDemo(t *testing.T) {
	for _, tc := range []struct {
		retry    bool
		attempts [3]int
	}{
		{false, [3]int{1, 1, 1}},
		{true, [3]int{1, 2, 2}},
	} {
		observations := demo(tc.retry)
		if len(observations) != 3 {
			t.Fatal(observations)
		}
		for i, o := range observations {
			if o.attempts != tc.attempts[i] || len(o.results) != 4 {
				t.Fatalf("retry=%t phase=%s attempts=%d callers=%d", tc.retry, o.phase, o.attempts, len(o.results))
			}
			want := result{err: unavailable}
			if tc.retry && i > 0 {
				want = result{cfg: config{"cache.local", 6379}}
			}
			for id, got := range o.results {
				if got != want {
					t.Fatalf("retry=%t phase=%s caller=%d got %+v want %+v", tc.retry, o.phase, id+1, got, want)
				}
			}
		}
	}
}

func TestSuccessCached(t *testing.T) {
	for _, cfg := range []config{{}, {"db.local", 5432}} {
		for _, retry := range []bool{false, true} {
			var calls atomic.Int32
			fetch := func() (config, error) { calls.Add(1); return cfg, nil }
			load := (&onceLoader{fetch: fetch}).load
			if retry {
				load = (&retryLoader{fetch: fetch}).load
			}
			for range 3 {
				for _, got := range wave(32, load) {
					if got.err != nil || got.cfg != cfg {
						t.Fatal(got)
					}
				}
			}
			if calls.Load() != 1 {
				t.Fatal(calls.Load())
			}
		}
	}
}

func TestPersistentFailure(t *testing.T) {
	const n = 32
	var joined sync.WaitGroup
	var active, calls atomic.Int32
	l := &retryLoader{onWait: joined.Done, fetch: func() (config, error) {
		if active.Add(1) != 1 {
			t.Error("overlapping fetches")
		}
		defer active.Add(-1)
		id := calls.Add(1)
		joined.Wait()
		return config{host: "partial"}, fmt.Errorf("failure %d", id)
	}}
	for i := 1; i <= 5; i++ {
		joined.Add(n - 1)
		out := wave(n, l.load)
		if calls.Load() != int32(i) || active.Load() != 0 {
			t.Fatalf("calls=%d active=%d", calls.Load(), active.Load())
		}
		for _, got := range out {
			if got.cfg != (config{}) || got.err == nil || got.err != out[0].err || got.err.Error() != fmt.Sprintf("failure %d", i) {
				t.Fatal(got)
			}
		}
	}
}

func TestSlowWaiterKeepsFailedAttempt(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	joined, resume := make(chan struct{}), make(chan struct{})
	failure := errors.New("first")
	var calls atomic.Int32
	l := &retryLoader{
		fetch: func() (config, error) {
			if calls.Add(1) == 1 {
				close(started)
				<-finish
				return config{port: 123}, failure
			}
			return config{"ok", 80}, nil
		},
		onWait: func() { close(joined); <-resume },
	}
	leader, waiter := make(chan result, 1), make(chan result, 1)
	go func() { leader <- l.load() }()
	<-started
	go func() { waiter <- l.load() }()
	<-joined
	close(finish)
	first := <-leader
	// A new caller succeeds while the old waiter is paused outside the lock.
	second := l.load()
	close(resume)
	old := <-waiter
	if first != (result{err: failure}) || old != first || second != (result{cfg: config{"ok", 80}}) || l.load() != second || calls.Load() != 2 {
		t.Fatalf("first=%+v old=%+v second=%+v calls=%d", first, old, second, calls.Load())
	}
}

func TestConcurrentRecovery(t *testing.T) {
	var calls, active atomic.Int32
	want := config{"ready", 443}
	l := &retryLoader{fetch: func() (config, error) {
		if active.Add(1) != 1 {
			t.Error("overlapping fetches")
		}
		defer active.Add(-1)
		if calls.Add(1) <= 3 {
			return config{host: "partial"}, unavailable
		}
		return want, nil
	}}
	// No barrier inside fetch. Each caller may join or initiate a later attempt.
	for range 8 {
		for _, got := range wave(64, l.load) {
			if got != (result{err: unavailable}) && got != (result{cfg: want}) {
				t.Fatal(got)
			}
		}
	}
	if l.load() != (result{cfg: want}) || calls.Load() != 4 || active.Load() != 0 {
		t.Fatal("unstable cache")
	}
}
