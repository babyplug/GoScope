package main

import (
	"context"
	"sync"
	"time"
)

const (
	total = 300 * time.Millisecond
	unit  = 10 * time.Millisecond
)

type policy string

const (
	independent policy = "independent"
	parent      policy = "parent"
	capped      policy = "capped"
)

var policies = []policy{independent, parent, capped}
var names = [3]string{"stock", "price", "combine"}
var limits = [3]time.Duration{150 * time.Millisecond, 100 * time.Millisecond, 50 * time.Millisecond}

type scenario struct {
	name     string
	units    [3]int
	cancelAt time.Duration
}

var scenarios = []scenario{
	{"normal", [3]int{9, 8, 3}, 0},
	{"slow", [3]int{25, 8, 3}, 0},
	{"cancel", [3]int{9, 8, 3}, 120 * time.Millisecond},
}

type stage struct {
	name              string
	remaining, budget time.Duration
	completed, late   int
	err               error
}
type report struct {
	stages               []stage
	callerErr, workerErr error
	late                 int
}

// clock is owned by the worker. In logical mode each work unit advances
// time exactly once. Real mode uses the runtime's deadline timers instead.
type clock struct {
	real     bool
	start    time.Time
	elapsed  time.Duration
	cancelAt time.Duration
	stop     context.CancelCauseFunc
}

func (c *clock) now() time.Duration {
	if c.real {
		return time.Since(c.start)
	}
	return c.elapsed
}
func (c *clock) until(ctx context.Context, end time.Duration) (context.Context, context.CancelFunc) {
	if c.real {
		return context.WithDeadline(ctx, c.start.Add(end))
	}
	return context.WithCancel(ctx)
}

func (c *clock) step(ctx context.Context, end time.Duration) error {
	if c.real {
		t := time.NewTimer(unit)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-t.C:
		}
	} else {
		c.elapsed += unit
		if c.elapsed >= total {
			c.stop(context.DeadlineExceeded)
		}
		if c.cancelAt > 0 && c.elapsed >= c.cancelAt {
			c.stop(context.Canceled)
		}
	}
	if err := context.Cause(ctx); err != nil {
		return err
	}
	// Resolve equality in favor of the deadline, even if a timer fires late.
	if c.now() >= end {
		return context.DeadlineExceeded
	}
	return nil
}

func pipeline(c *clock, api context.Context, returned <-chan struct{}, p policy, s scenario) report {
	var r report
	for i, n := range s.units {
		start := c.now()
		remaining := max(0, total-start)
		base, end := api, total
		switch p {
		case independent:
			// Deliberate baseline: a new full timeout, detached from the caller.
			base, end = context.Background(), start+total
		case capped:
			end = min(total, start+limits[i])
		}
		if err := context.Cause(base); err != nil {
			r.workerErr = err
			break
		}
		if start >= end {
			r.workerErr = context.DeadlineExceeded
			break
		}
		ctx, cancel := c.until(base, end)
		row := stage{name: names[i], remaining: remaining, budget: end - start}
		for range n {
			if err := context.Cause(ctx); err != nil {
				row.err = err
				break
			}
			// Synchronize with the caller before starting any detached work.
			late := api.Err() != nil
			if late {
				if p != independent {
					row.err = context.Cause(api)
					break
				}
				<-returned
			}
			if row.err = c.step(ctx, end); row.err != nil {
				break
			}
			row.completed++
			if late {
				row.late++
				r.late++
			}
		}
		cancel()
		r.stages = append(r.stages, row)
		if row.err != nil {
			r.workerErr = row.err
			break
		}
	}
	return r
}

// The caller returns independently of the harness, which always joins
// the worker. Closing returned marks the boundary for counting late work.
func await(api context.Context, done <-chan error) error {
	select {
	case <-api.Done():
		return context.Cause(api)
	case err := <-done:
		if cause := context.Cause(api); cause != nil {
			return cause
		}
		return err
	}
}

func run(p policy, s scenario, real bool) (report, time.Duration, time.Duration) {
	c := clock{real: real, start: time.Now(), cancelAt: s.cancelAt}
	root, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	c.stop = stop
	api, cancel := c.until(root, total)
	defer cancel()
	var wg sync.WaitGroup
	if real && s.cancelAt > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			timer := time.NewTimer(s.cancelAt)
			defer timer.Stop()
			select {
			case <-timer.C:
				stop(context.Canceled)
			case <-api.Done():
			}
		}()
	}
	returned := make(chan struct{})
	done := make(chan error, 1)
	var r report
	wg.Add(1)
	go func() { defer wg.Done(); r = pipeline(&c, api, returned, p, s); done <- r.workerErr }()
	err := await(api, done)
	close(returned)
	callerTime := time.Since(c.start)
	cancel()
	wg.Wait()
	r.callerErr = err
	return r, callerTime, time.Since(c.start)
}
