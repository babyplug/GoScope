// Command stampede compares cold cache loads with and without per-key sharing.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const trials = 5

type sample struct {
	calls     int
	durations [3][]time.Duration
}

func measure(s scenario) (sample, error) {
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	var calls atomic.Int32
	c := cache{entries: make(map[int]*flight), shared: s.shared, lifetime: ctx}
	c.load = func(ctx context.Context, k int) (int, error) {
		n := calls.Add(1)
		timer := time.NewTimer(5 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-timer.C:
			if s.fail && n == 1 {
				return 0, unavailable
			}
			return price(k), nil
		}
	}
	results := make([]result, requests)
	run := func(i int) {
		k := i % s.keys
		begin := time.Now()
		waiter := ctx
		if i < s.cancel {
			var cancel context.CancelFunc
			waiter, cancel = context.WithTimeout(ctx, time.Millisecond)
			defer cancel()
		}
		v, err := c.begin(k).wait(waiter)
		results[i] = result{k, v, err, time.Since(begin)}
	}
	var ready, done sync.WaitGroup
	ready.Add(requests)
	done.Add(requests)
	start := make(chan struct{})
	for i := range requests {
		go func() { defer done.Done(); ready.Done(); <-start; run(i) }()
	}
	ready.Wait()
	close(start)
	done.Wait()
	if s.fail {
		results = append(results, result{})
		run(requests)
	}
	c.workers.Wait()
	a := sample{calls: int(calls.Load())}
	if ctx.Err() != nil {
		return a, ctx.Err()
	}
	for i, r := range results {
		var group int
		switch {
		case r.err == nil && r.value == price(r.key):
		case r.err == unavailable && s.fail && i < requests:
			group = 1
		case r.err == context.DeadlineExceeded && i < s.cancel:
			group = 2
		default:
			return a, fmt.Errorf("request %d: %+v", i, r)
		}
		a.durations[group] = append(a.durations[group], r.elapsed)
	}
	return a, nil
}

func p95(d []time.Duration) time.Duration {
	slices.Sort(d)
	return d[(95*len(d)-1)/100]
}

func summary[T ~int | ~int64](values []T) string {
	if len(values) == 0 {
		return "-"
	}
	slices.Sort(values)
	n := len(values)
	median := values[n/2]
	if n%2 == 0 {
		median = (values[n/2-1] + median) / 2
	}
	return fmt.Sprintf("%v [%v,%v]", median, values[0], values[n-1])
}

func demo() error {
	for _, s := range cases {
		n, err := check(s)
		if err != nil {
			return fmt.Errorf("check %s: %w", s.name, err)
		}
		failed, retried := 0, 0
		if s.fail {
			failed = requests
			retried = 1
		}
		fmt.Printf("check %-7s calls=%d success=%d error=%d cancel=%d\n", s.name, n, requests-failed-s.cancel+retried, failed, s.cancel)
	}
	fmt.Printf("%s %s/%s P=%d | timing: %d trials, median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), trials)
	for _, s := range cases {
		var calls []int
		var counts [3][]int
		var tails [3][]time.Duration
		for range trials {
			a, err := measure(s)
			if err != nil {
				return fmt.Errorf("measure %s: %w", s.name, err)
			}
			calls = append(calls, a.calls)
			for j, d := range a.durations {
				counts[j] = append(counts[j], len(d))
				if len(d) > 0 {
					tails[j] = append(tails[j], p95(d))
				}
			}
		}
		fmt.Printf("%s calls=%s\n", s.name, summary(calls))
		for j, label := range []string{"success", "error", "cancel"} {
			fmt.Printf("  %-7s n=%s p95=%s (%d trials)\n", label, summary(counts[j]), summary(tails[j]), len(tails[j]))
		}
	}
	return nil
}
func main() {
	if err := demo(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
