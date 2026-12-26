package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const requests = 1000

var unavailable = errors.New("origin unavailable")

type scenario struct {
	name   string
	shared bool
	keys   int
	cancel int
	fail   bool
}

var cases = []scenario{
	{name: "naive", keys: 1},
	{name: "shared", shared: true, keys: 1},
	{name: "ten", shared: true, keys: 10},
	{name: "cancel", shared: true, keys: 1, cancel: 100},
	{name: "retry", shared: true, keys: 1, fail: true},
}

type result struct {
	key     int
	value   int
	err     error
	elapsed time.Duration
}

func price(key int) int { return 100 + key }

// check holds every origin until all callers have selected a flight.
// For ten keys, finish each group while the others are still blocked.
func check(s scenario) (int, error) {
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	gates := make([]chan struct{}, s.keys)
	for i := range gates {
		gates[i] = make(chan struct{})
	}
	started := make(chan int, requests+2)
	joined := make(chan struct{}, requests)
	out := make(chan result, requests)
	var callers sync.WaitGroup
	calls := 0
	c := cache{entries: make(map[int]*flight), shared: s.shared, lifetime: ctx}
	c.load = func(ctx context.Context, k int) (int, error) {
		started <- k
		select {
		case <-gates[k]:
			if s.fail {
				return 0, unavailable
			}
			return price(k), nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	defer func() { stop(); callers.Wait(); c.workers.Wait() }()
	short, cancel := context.WithCancel(ctx)
	defer cancel()
	start := make(chan struct{})
	for i := 0; i < requests; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			<-start
			k := i % s.keys
			waiter := ctx
			if i < s.cancel {
				waiter = short
			}
			f := c.begin(k)
			joined <- struct{}{}
			v, err := f.wait(waiter)
			out <- result{key: k, value: v, err: err}
		}()
	}
	close(start)
	for range requests {
		select {
		case <-joined:
		case <-ctx.Done():
			return calls, ctx.Err()
		}
	}
	want := requests
	if s.shared {
		want = s.keys
	}
	perKey := make([]int, s.keys)
	for range want {
		select {
		case k := <-started:
			perKey[k]++
			calls++
		case <-ctx.Done():
			return calls, ctx.Err()
		}
	}
	for k, n := range perKey {
		if n != want/s.keys {
			return calls, fmt.Errorf("SKU %d started %d loads", k, n)
		}
	}
	receive := func(k int, wantErr error) error {
		select {
		case r := <-out:
			if r.key != k || r.err != wantErr || (r.err == nil && r.value != price(k)) {
				return fmt.Errorf("SKU %d expected %v, got %+v", k, wantErr, r)
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	cancel()
	for range s.cancel {
		if err := receive(0, context.Canceled); err != nil {
			return calls, err
		}
	}
	var wantErr error
	if s.fail {
		wantErr = unavailable
	}
	for k, g := range gates {
		close(g)
		for range (requests - s.cancel) / s.keys {
			if err := receive(k, wantErr); err != nil {
				return calls, err
			}
		}
	}
	callers.Wait()
	c.workers.Wait()
	if len(started) != 0 {
		return calls + len(started), errors.New("unexpected extra loads")
	}
	if s.fail {
		// All initial callers have returned. The failed flight must be gone.
		c.load = func(_ context.Context, k int) (int, error) { started <- k; return price(k), nil }
		want++
	}
	for k := range gates {
		for range 2 {
			v, err := c.begin(k).wait(ctx)
			if err != nil || v != price(k) {
				return calls, fmt.Errorf("SKU %d follow-up: %d, %v", k, v, err)
			}
		}
	}
	c.workers.Wait()
	calls += len(started)
	if calls != want {
		return calls, fmt.Errorf("expected %d total calls, got %d", want, calls)
	}
	return calls, nil
}
