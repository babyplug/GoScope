package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct{ ticks atomic.Int64 }

func (f *fakeClock) now() time.Time          { return time.Unix(0, f.ticks.Load()) }
func (f *fakeClock) advance(d time.Duration) { f.ticks.Add(int64(d)) }

func setup(t *testing.T, threshold, quota int) (*breaker, *fakeClock) {
	t.Helper()
	f := new(fakeClock)
	b, err := newBreaker(config{threshold, quota, time.Second}, f.now)
	if err != nil {
		t.Fatal(err)
	}
	return b, f
}
func send(t *testing.T, b *breaker, want error) {
	t.Helper()
	called := false
	got := b.call(context.Background(), func(context.Context) error { called = true; return want })
	if got != want || called == (want == rejected) {
		t.Fatalf("want %v got %v called=%v", want, got, called)
	}
}

func TestThresholdAndBoundary(t *testing.T) {
	b, f := setup(t, 2, 2)
	send(t, b, unavailable)
	send(t, b, nil)
	send(t, b, unavailable)
	if b.view() != (snapshot{state: closed, failures: 1}) {
		t.Fatal(b.view())
	}
	send(t, b, unavailable)
	f.advance(time.Second - time.Nanosecond)
	send(t, b, rejected)
	if b.view() != (snapshot{state: open, epoch: 1}) {
		t.Fatal(b.view())
	}
	f.advance(time.Nanosecond)
	send(t, b, nil)
	if b.view() != (snapshot{state: halfOpen, epoch: 2, successes: 1}) {
		t.Fatal(b.view())
	}
	send(t, b, unavailable)
	f.advance(time.Second - time.Nanosecond)
	send(t, b, rejected)
	f.advance(time.Nanosecond)
	send(t, b, nil)
	send(t, b, nil)
	if b.view() != (snapshot{state: closed, epoch: 5}) {
		t.Fatal(b.view())
	}
}

func TestConcurrentRecovery(t *testing.T) {
	for _, q := range []int{1, 2, 7, 32} {
		b, f := setup(t, 1, q)
		for cycle := 1; cycle <= 3; cycle++ {
			send(t, b, unavailable)
			f.advance(time.Second)
			held, n, denied := burst(b, 64)
			if held.active != q || held.state != halfOpen || n != q || denied != 64-q {
				t.Fatal(held, n, denied)
			}
			if b.view() != (snapshot{state: closed, epoch: uint64(cycle * 3)}) {
				t.Fatal(b.view())
			}
		}
	}
}

// Hold a real upstream callback. Other calls must make progress meanwhile.
func hold(t *testing.T, b *breaker, err error) func() {
	t.Helper()
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- b.call(context.Background(), func(context.Context) error {
			close(entered)
			<-release
			return err
		})
	}()
	select {
	case <-entered:
	case got := <-done:
		t.Fatalf("not admitted: %v", got)
	}
	released := false
	finish := func() {
		if released {
			return
		}
		released = true
		close(release)
		if got := <-done; got != err {
			t.Fatalf("late caller got %v", got)
		}
	}
	t.Cleanup(finish)
	return finish
}

func TestOldClosedCompletion(t *testing.T) {
	b, f := setup(t, 2, 1)
	lateSuccess := hold(t, b, nil)
	lateFailure := hold(t, b, unavailable)
	send(t, b, unavailable)
	send(t, b, unavailable)
	f.advance(time.Second)
	send(t, b, nil)
	send(t, b, unavailable)
	want := snapshot{state: closed, epoch: 3, failures: 1}
	lateSuccess()
	if b.view() != want {
		t.Fatal(b.view())
	}
	lateFailure()
	if b.view() != want {
		t.Fatal(b.view())
	}
}

func TestOldProbeAcrossCooldown(t *testing.T) {
	b, f := setup(t, 1, 2)
	send(t, b, unavailable)
	f.advance(time.Second)
	old := hold(t, b, nil)
	send(t, b, unavailable)
	f.advance(time.Second)
	current := hold(t, b, nil)
	send(t, b, rejected)
	old()
	if b.view() != (snapshot{state: halfOpen, epoch: 4, active: 1}) {
		t.Fatal(b.view())
	}
	send(t, b, nil)
	if b.view().successes != 1 {
		t.Fatal(b.view())
	}
	current()
	if b.view() != (snapshot{state: closed, epoch: 5}) {
		t.Fatal(b.view())
	}
}

func TestOldProbeFailureAfterClose(t *testing.T) {
	b, f := setup(t, 1, 2)
	send(t, b, unavailable)
	f.advance(time.Second)
	old := hold(t, b, unavailable)
	send(t, b, nil)
	send(t, b, nil)
	old()
	if b.view() != (snapshot{state: closed, epoch: 3}) {
		t.Fatal(b.view())
	}
}

func TestCancellation(t *testing.T) {
	b, f := setup(t, 1, 1)
	expired, stop := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer stop()
	if err := b.call(expired, nil); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	// A timeout returned by upstream while our caller is live counts.
	send(t, b, context.DeadlineExceeded)
	f.advance(time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := b.call(ctx, func(ctx context.Context) error {
		cancel()
		return fmt.Errorf("stopped: %w", ctx.Err())
	})
	if !errors.Is(err, context.Canceled) || b.view() != (snapshot{state: halfOpen, epoch: 2}) {
		t.Fatal(err, b.view())
	}
	if err := b.call(ctx, nil); err != context.Canceled {
		t.Fatal(err)
	}
	send(t, b, nil)
	if b.view().state != closed {
		t.Fatal(b.view())
	}
}

func TestProbePanic(t *testing.T) {
	b, f := setup(t, 1, 1)
	send(t, b, unavailable)
	f.advance(time.Second)
	func() {
		defer func() {
			if recover() != "boom" {
				t.Fatal("panic suppressed")
			}
		}()
		b.call(context.Background(), func(context.Context) error { panic("boom") })
	}()
	if b.view() != (snapshot{state: open, epoch: 3}) {
		t.Fatal(b.view())
	}
}

func TestDemoAndConfig(t *testing.T) {
	for _, c := range []config{{0, 1, 1}, {1, -1, 1}, {1, 1, 0}} {
		if _, err := newBreaker(c, time.Now); err == nil {
			t.Fatal(c)
		}
	}
	var buf bytes.Buffer
	if demo(&buf, 0) == nil || demo(&buf, 33) == nil {
		t.Fatal("invalid quota accepted")
	}
	if err := demo(&buf, 2); err != nil || !strings.Contains(buf.String(), "upstream=8 rejected=4") {
		t.Fatal(err, buf.String())
	}
}
