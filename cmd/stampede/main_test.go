package main

import (
	"context"
	"testing"
	"time"
)

func TestGated(t *testing.T) {
	for _, s := range cases {
		t.Run(s.name, func(t *testing.T) {
			n, err := check(s)
			if err != nil || n != map[string]int{"naive": 1000, "shared": 1, "ten": 10, "cancel": 1, "retry": 2}[s.name] {
				t.Fatalf("calls=%d err=%v", n, err)
			}
		})
	}
}

func TestLoaderLifetime(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	c := cache{shared: true, lifetime: ctx, entries: make(map[int]*flight), load: func(ctx context.Context, _ int) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	}}
	first := c.begin(0)
	other := c.begin(0)
	short, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := first.wait(short); err != context.Canceled {
		t.Fatal(err)
	}
	if first != other {
		t.Fatal("flight not shared")
	}
	stop()
	c.workers.Wait()
	if _, err := other.wait(context.Background()); err != context.Canceled || len(c.entries) != 0 {
		t.Fatalf("err=%v entries=%d", err, len(c.entries))
	}
}

func TestTimingAccounting(t *testing.T) {
	for _, s := range cases {
		a, err := measure(s)
		if err != nil {
			t.Fatal(err)
		}
		d := a.durations
		want := requests
		if s.fail {
			want++
			if a.calls != 2 || len(d[1]) == 0 || len(d[0]) == 0 {
				t.Fatalf("retry calls=%d errors=%d", a.calls, len(d[1]))
			}
		} else if s.shared && a.calls != s.keys {
			t.Fatal(s.name, a.calls)
		}
		if len(d[0])+len(d[1])+len(d[2]) != want || len(d[2]) > s.cancel || a.calls < 1 || a.calls > requests {
			t.Fatal(s.name)
		}
	}
}

func TestStats(t *testing.T) {
	var d []time.Duration
	for i := 21; i > 0; i-- {
		d = append(d, time.Duration(i))
	}
	if p95(d) != 20 || p95(d[:20]) != 19 || p95(d[:1]) != 1 {
		t.Fatal("nearest rank")
	}
	if summary([]int{9, 2, 4, 8, 3}) != "4 [2,9]" || summary([]int(nil)) != "-" {
		t.Fatal("summary")
	}
}
