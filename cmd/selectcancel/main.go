// Command selectcancel compares a plain select with a per-iteration context check.
package main

import (
	"context"
	"fmt"
	"runtime"
)

type stop int

const (
	doneCase stop = iota
	precheck
	closed
)

type result struct {
	jobs   int
	sum    int
	reason stop
}

// beforeFirstSelect lets the lab place cancellation precisely after the
// optional check. Subsequent iterations run without the hook.
func consume(ctx context.Context, data <-chan int, check bool, beforeFirstSelect func()) result {
	var r result
	for {
		if check && ctx.Err() != nil {
			r.reason = precheck
			return r
		}
		if beforeFirstSelect != nil {
			beforeFirstSelect()
			beforeFirstSelect = nil
		}
		select {
		case <-ctx.Done():
			r.reason = doneCase
			return r
		case job, ok := <-data:
			if !ok {
				r.reason = closed
				return r
			}
			r.jobs++
			r.sum += job
		}
	}
}

const backlog = 8

func experiment(check, late bool) result {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	data := make(chan int, backlog)
	defer close(data) // Keep an empty queue open so only Done is ready on exhaustion.
	for id := 1; id <= backlog; id++ {
		data <- id
	}
	cancelAndWait := func() {
		cancel()
		<-ctx.Done()
	}
	if late {
		return consume(ctx, data, check, cancelAndWait)
	}
	cancelAndWait()
	return consume(ctx, data, check, nil)
}

type counts struct {
	firstData, firstDone, skipped int
	extra, maxExtra               int
}

func trial(n int, check, late bool) counts {
	var c counts
	for range n {
		r := experiment(check, late)
		// Cancellation is complete before any job can be selected.
		switch {
		case r.jobs > 0:
			c.firstData++
		case r.reason == doneCase:
			c.firstDone++
		case r.reason == precheck:
			c.skipped++
		}
		c.extra += r.jobs
		c.maxExtra = max(c.maxExtra, r.jobs)
	}
	return c
}

func main() {
	const n = 10000
	fmt.Printf("%s %s/%s GOMAXPROCS=%d runs/trial=%d backlog=%d\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), n, backlog)
	fmt.Println("mode trial first-data first-done skipped extra-jobs max-extra")
	for _, mode := range []struct {
		name        string
		check, late bool
	}{
		{"plain", false, false},
		{"already-canceled", true, false},
		{"after-check", true, true},
	} {
		for i := range 5 {
			c := trial(n, mode.check, mode.late)
			fmt.Printf("%s %d %d %d %d %d %d\n", mode.name, i+1, c.firstData, c.firstDone, c.skipped, c.extra, c.maxExtra)
		}
	}
}
