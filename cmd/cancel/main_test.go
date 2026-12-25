package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

// Register the fallback before the first assertion. The timeout below is
// only a failure bound, never evidence that a send is blocked.
func launch(t *testing.T, parent context.Context, aware bool) (*producer, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	p := start(ctx, aware)
	t.Cleanup(func() {
		cancel()
		p.drainAndJoin()
	})
	return p, cancel
}

func wait(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("producer did not reach expected event")
	}
}

func stopAfterOne(t *testing.T, p *producer) {
	t.Helper()
	if v := <-p.values; v != 1 {
		t.Fatalf("first item = %d", v)
	}
	wait(t, p.blocked)
}

func TestCancel(t *testing.T) {
	p, cancel := launch(t, context.Background(), true)
	stopAfterOne(t, p)
	cancel()
	wait(t, p.done)
	if p.err != context.Canceled || p.sent != 1 {
		t.Fatalf("sent=%d err=%v", p.sent, p.err)
	}
	if _, ok := <-p.values; ok {
		t.Fatal("output still open")
	}
}

func TestPlainSendNeedsDrain(t *testing.T) {
	p, cancel := launch(t, context.Background(), false)
	stopAfterOne(t, p)
	cancel()
	select {
	case <-p.done:
		t.Fatal("completed without a receiver")
	default:
	}
	var rest []int
	for v := range p.values {
		rest = append(rest, v)
	}
	wait(t, p.done)
	if !slices.Equal(rest, []int{2, 3}) || p.sent != 3 || p.err != nil {
		t.Fatalf("drained=%v sent=%d err=%v", rest, p.sent, p.err)
	}
}

func TestDeadline(t *testing.T) {
	// No receiver from the outset. Even if the deadline expires before
	// scheduling the producer, the send cannot win the select.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	p, _ := launch(t, ctx, true)
	wait(t, ctx.Done())
	wait(t, p.done)
	if p.sent != 0 || p.err != context.DeadlineExceeded {
		t.Fatalf("sent=%d err=%v", p.sent, p.err)
	}
}

func TestNormal(t *testing.T) {
	for _, aware := range []bool{false, true} {
		p, _ := launch(t, context.Background(), aware)
		var got []int
		for v := range p.values {
			got = append(got, v)
		}
		wait(t, p.done)
		if !slices.Equal(got, []int{1, 2, 3}) || p.sent != 3 || p.err != nil {
			t.Fatalf("aware=%t got=%v sent=%d err=%v", aware, got, p.sent, p.err)
		}
	}
}

func TestCleanupOnEarlyExit(t *testing.T) {
	for _, aware := range []bool{false, true} {
		var p *producer
		t.Run(map[bool]string{true: "aware", false: "plain"}[aware], func(t *testing.T) {
			p, _ = launch(t, context.Background(), aware)
			stopAfterOne(t, p)
			// Leave without an explicit cancel, drain or join.
		})
		select {
		case <-p.done:
		default:
			t.Fatal("subtest cleanup returned before producer exit")
		}
	}
}
