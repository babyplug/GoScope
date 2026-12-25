package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// Done is evaluated as the sender enters its select. All workers remain
// gated and the queue is full, so only cancellation can release the send.
type observedContext struct {
	context.Context
	ready chan struct{}
	once  sync.Once
}

func (c *observedContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.ready) })
	return c.Context.Done()
}

func TestSaturation(t *testing.T) {
	for _, capacity := range []int{0, 8, 64} {
		for _, abort := range []bool{false, true} {
			t.Run(fmt.Sprintf("cap%d/cancel%t", capacity, abort), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				gate := make(chan time.Time)
				started := make(chan int, workers+capacity)
				p := newPool(capacity, func(ctx context.Context, id int) bool {
					started <- id
					return await(ctx, gate)
				})
				start := time.Now()
				for i := 0; i < workers; i++ {
					if p.offer(ctx, wait) != accepted {
						t.Fatal("worker not admitted")
					}
				}
				for i := 0; i < workers; i++ {
					<-started
				}
				for i := 0; i < capacity; i++ {
					if p.offer(ctx, reject) != accepted {
						t.Fatal("rejected with space")
					}
				}
				if p.offer(ctx, reject) != rejected {
					t.Fatal("expected immediate rejection")
				}

				blocked, stop := context.WithCancel(ctx)
				defer stop()
				sending := &observedContext{Context: blocked, ready: make(chan struct{})}
				sent := make(chan admission, 1)
				go func() { sent <- p.offer(sending, wait) }()
				<-sending.ready
				stop()
				if a := <-sent; a != canceledBefore {
					t.Fatalf("blocked send returned %d", a)
				}

				if abort {
					cancel()
				} else {
					close(gate)
				}
				r, err := p.finish(start)
				if err != nil {
					t.Fatal(err)
				}
				n := workers + capacity
				if r.offered != n+2 || r.accepted != n || r.rejected != 1 || r.before != 1 {
					t.Fatalf("bad accounting: %+v", r)
				}
				if abort {
					if len(started) != 0 || r.after != n || len(r.successes) != 0 || r.latency() != "n=0 send=N/A queue=N/A total=N/A" {
						t.Fatalf("canceled: %+v", r)
					}
				} else if len(started) != capacity || r.after != 0 || len(r.successes) != n {
					t.Fatalf("drained: %+v", r)
				}
			})
		}
	}
}

func TestWaitBurst(t *testing.T) {
	for _, capacity := range []int{0, 8, 64} {
		var mu sync.Mutex
		calls := make([]int, burst)
		p := newPool(capacity, func(_ context.Context, id int) bool {
			mu.Lock()
			calls[id]++
			mu.Unlock()
			return true
		})
		start := time.Now()
		for i := 0; i < burst; i++ {
			p.offer(context.Background(), wait)
		}
		r, err := p.finish(start)
		if err != nil || len(r.successes) != burst {
			t.Fatalf("completed=%d err=%v", len(r.successes), err)
		}
		for id, count := range calls {
			if count != 1 {
				t.Fatalf("ID %d ran %d times", id, count)
			}
		}
	}
}

func TestPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := newPool(8, process)
	start := time.Now()
	p.offer(ctx, wait)
	p.offer(ctx, reject)
	r, err := p.finish(start)
	if err != nil || r.before != 2 || r.accepted != 0 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
}

func TestAccounting(t *testing.T) {
	for _, ids := range [][]int{{0}, {0, 0}, {0, 2, 1}, {0, -1}, {0, 3}} {
		var results []result
		for _, id := range ids {
			results = append(results, result{id: id})
		}
		if _, err := account([]admission{accepted, accepted, rejected}, results); err == nil {
			t.Errorf("accepted invalid results %v", ids)
		}
	}
	r, err := account([]admission{accepted, rejected, canceledBefore, accepted}, []result{
		{id: 3, completed: true, send: 1, queue: 2, total: 6},
		{id: 0, total: 999},
	})
	if err != nil || r.after != 1 || r.latency() != "n=1 send=1ns/1ns queue=2ns/2ns total=6ns/6ns" {
		t.Fatalf("mixed report=%+v err=%v", r, err)
	}
}

func TestNearestRank(t *testing.T) {
	var d []time.Duration
	for i := 20; i > 0; i-- {
		d = append(d, time.Duration(i))
	}
	if got := percentiles(d); got != "10ns/19ns" {
		t.Fatal(got)
	}
}
