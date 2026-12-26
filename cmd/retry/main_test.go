package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestFailureAndRecovery(t *testing.T) {
	for _, p := range []policy{every, clientOnly} {
		for at := 1; at <= 28; at++ {
			t.Run(fmt.Sprintf("%s/%d", p.name, at), func(t *testing.T) {
				calls := 0
				last := fmt.Errorf("wrapped: %w", temporary)
				c, err := execute(context.Background(), p, func(n int) error {
					calls++
					if n != calls {
						t.Fatalf("call index %d, want %d", n, calls)
					}
					if n == at {
						return nil
					}
					return last
				})
				limit := 27
				if p == clientOnly {
					limit = 3
				}
				n := min(at, limit)
				want := counts{[3]int{(n + 8) / 9, (n + 2) / 3, n}, n}
				var wantErr error
				if at > limit {
					wantErr = last
				}
				if c != want || calls != n || err != wantErr {
					t.Fatalf("got %+v calls=%d err=%v, want %+v err=%v", c, calls, err, want, wantErr)
				}
			})
		}
	}
}

func TestStop(t *testing.T) {
	for _, p := range []policy{every, clientOnly} {
		t.Run(p.name, func(t *testing.T) {
			expired, stop := context.WithDeadline(context.Background(), time.Unix(0, 0))
			defer stop()
			c, err := execute(expired, p, func(int) error { t.Fatal("called after expiry"); return nil })
			if c != (counts{}) || err != context.DeadlineExceeded {
				t.Fatal(c, err)
			}
			for _, reason := range []error{permanent, context.Canceled, context.DeadlineExceeded} {
				ctx, cancel := context.WithCancel(context.Background())
				c, err = execute(ctx, p, func(n int) error {
					if n == 1 {
						return temporary
					}
					if reason == context.Canceled {
						cancel()
						return temporary
					}
					return reason
				})
				cancel()
				if c != (counts{[3]int{1, 1, 2}, 2}) || err != reason {
					t.Fatal(c, err, reason)
				}
			}
		})
	}
}

func TestDemo(t *testing.T) {
	var b bytes.Buffer
	for _, n := range []int{0, 28} {
		if demo(&b, n) == nil || b.Len() != 0 {
			t.Fatal("invalid recovery point accepted", n)
		}
	}
	if err := demo(&b, 10); err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(b.String()), "\n")
	want := []string{
		"always-fail every 3 9 27 27 origin unavailable",
		"always-fail client 1 1 3 3 origin unavailable",
		"recover-10 every 2 4 10 10 success",
		"recover-10 client 1 1 3 3 origin unavailable",
		"permanent every 1 1 1 1 invalid request",
		"permanent client 1 1 1 1 invalid request",
		"cancel-2 every 1 1 2 2 context canceled",
		"cancel-2 client 1 1 2 2 context canceled",
		"expired every 0 0 0 0 context deadline exceeded",
		"expired client 0 0 0 0 context deadline exceeded",
	}
	if len(rows) != len(want)+1 {
		t.Fatal(b.String())
	}
	for i, w := range want {
		if strings.Join(strings.Fields(rows[i+1]), " ") != w {
			t.Errorf("got %q, want %q", rows[i+1], w)
		}
	}
}
