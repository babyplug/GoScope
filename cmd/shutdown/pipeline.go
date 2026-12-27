package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

type item struct {
	id, value int
}

type options struct {
	producers, workers, consumers int
	buffer                        int
	// Optional, nonblocking test probe for a send that cannot proceed immediately.
	blocked func(channel string, id int)
}

type report struct {
	accepted        []item
	started, joined int
}

type transform func(context.Context, item) (int, error)
type sink func(context.Context, item) error

func send(ctx context.Context, ch chan<- item, x item, name string, probe func(string, int)) bool {
	if ctx.Err() != nil {
		return false
	}
	if probe != nil {
		select {
		case ch <- x:
			return true
		default:
			probe(name, x.id)
		}
	}
	select {
	case ch <- x:
		return true
	case <-ctx.Done():
		return false
	}
}

func receive(ctx context.Context, ch <-chan item) (item, bool) {
	if ctx.Err() != nil {
		return item{}, false
	}
	select {
	case x, ok := <-ch:
		return x, ok
	case <-ctx.Done():
		return item{}, false
	}
}

// Callbacks may run concurrently. They must honor ctx when blocking.
// On error, accepted contains only successfully acknowledged items, in
// unspecified order. Work already in flight can finish during cancellation.
func pipeline(parent context.Context, in []int, opt options, apply transform, consume sink) (report, error) {
	for _, n := range []int{opt.producers, opt.workers, opt.consumers} {
		if n < 1 || n > 64 {
			return report{}, fmt.Errorf("stage size %d outside 1..64", n)
		}
	}
	if opt.buffer < 0 || opt.buffer > 4096 {
		return report{}, fmt.Errorf("invalid buffer %d", opt.buffer)
	}
	if err := context.Cause(parent); err != nil {
		return report{}, err
	}
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	jobs := make(chan item, opt.buffer)
	results := make(chan item, opt.buffer)
	var all, producers, workers sync.WaitGroup
	var joined atomic.Int32
	var mu sync.Mutex
	var r report
	launch := func(fn func()) {
		r.started++
		all.Add(1)
		go func() {
			defer all.Done()
			defer joined.Add(1)
			fn()
		}()
	}

	producers.Add(opt.producers)
	for p := range opt.producers {
		launch(func() {
			defer producers.Done()
			for i := p; i < len(in); i += opt.producers {
				if !send(ctx, jobs, item{i, in[i]}, "jobs", opt.blocked) {
					return
				}
			}
		})
	}
	// Only the producer coordinator closes jobs, even on failure.
	launch(func() { producers.Wait(); close(jobs) })

	workers.Add(opt.workers)
	for range opt.workers {
		launch(func() {
			defer workers.Done()
			for {
				x, ok := receive(ctx, jobs)
				if !ok {
					return
				}
				v, err := apply(ctx, x)
				if err != nil {
					cancel(fmt.Errorf("transform item %d: %w", x.id, err))
					return
				}
				if !send(ctx, results, item{x.id, v}, "results", opt.blocked) {
					return
				}
			}
		})
	}
	// Only the worker coordinator closes results.
	launch(func() { workers.Wait(); close(results) })

	for range opt.consumers {
		launch(func() {
			for {
				x, ok := receive(ctx, results)
				if !ok {
					return
				}
				if err := consume(ctx, x); err != nil {
					cancel(fmt.Errorf("consume item %d: %w", x.id, err))
					return
				}
				mu.Lock()
				r.accepted = append(r.accepted, x)
				mu.Unlock()
			}
		})
	}
	all.Wait()
	r.joined = int(joined.Load())
	return r, context.Cause(ctx)
}
