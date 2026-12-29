package main

import (
	"context"
	"fmt"
	"sync"
)

const (
	maxWorkers = 64
	maxItems   = 4096
)

type item struct {
	index int
	value int
}

type mapper func(context.Context, int, int) (int, error)
type sink func(context.Context, item) error

type options struct {
	workers int
	ordered bool
	// Lab barrier, called serially after forwarding or parking a completion.
	accepted func(int)
}

// parallelMap streams to emit and returns the peak number of out-of-order
// results parked by the collector. Input must stay immutable. Both callbacks
// must honor cancellation if they block. Already emitted results are retained.
func parallelMap(parent context.Context, input []int, opt options, work mapper, emit sink) (int, error) {
	if opt.workers < 1 || opt.workers > maxWorkers || len(input) > maxItems {
		return 0, fmt.Errorf("need 1..%d workers and at most %d inputs", maxWorkers, maxItems)
	}
	if err := context.Cause(parent); err != nil || len(input) == 0 {
		return 0, err
	}
	ctx, cancel := context.WithCancelCause(parent)
	jobs := make(chan int, len(input))
	for i := range input {
		jobs <- i
	}
	close(jobs)

	results := make(chan item)
	var wg sync.WaitGroup
	defer func() {
		cancel(nil)
		wg.Wait()
		close(results)
	}()
	for range min(opt.workers, len(input)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				v, err := work(ctx, i, input[i])
				if err != nil {
					cancel(err)
					return
				}
				select {
				case results <- item{i, v}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	pending := make(map[int]item)
	next, peak := 0, 0
	for range input {
		var got item
		select {
		case <-ctx.Done():
			return peak, context.Cause(ctx)
		case got = <-results:
		}
		if opt.ordered && got.index != next {
			pending[got.index] = got
			peak = max(peak, len(pending))
		} else {
			for current := got; ; {
				if err := context.Cause(ctx); err != nil {
					return peak, err
				}
				if err := emit(ctx, current); err != nil {
					cancel(err)
					return peak, context.Cause(ctx)
				}
				if !opt.ordered {
					break
				}
				next++
				var ok bool
				current, ok = pending[next]
				if !ok {
					break
				}
				delete(pending, next)
			}
		}
		if opt.accepted != nil {
			opt.accepted(got.index)
		}
	}
	return peak, context.Cause(ctx)
}
