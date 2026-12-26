package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type fetch func(context.Context, int) (string, error)
type result struct {
	value    string
	err      error
	calls    int
	fallback bool
	attempts [2]error
}

// A nil alarm disables both hedging and fallback. Each replica must honor
// cancellation. The join makes all attempt outcomes visible before return.
func read(parent context.Context, alarm <-chan time.Time, get fetch) (r result) {
	if err := parent.Err(); err != nil {
		r.err = err
		return
	}
	ctx, cancel := context.WithCancel(parent)
	type reply struct {
		value string
		err   error
	}
	replies := make(chan reply, 2)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	launch := func() {
		id := r.calls
		r.calls++
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := get(ctx, id)
			r.attempts[id] = err
			replies <- reply{value, err}
		}()
	}
	launch()
	var failures []error
	for {
		var got reply
		select {
		case <-ctx.Done():
			r.err = ctx.Err()
			return
		case got = <-replies:
		case <-alarm:
			// Prefer a primary result already queued at the threshold.
			select {
			case got = <-replies:
			default:
				if err := ctx.Err(); err != nil {
					r.err = err
					return
				}
				alarm = nil
				launch()
				continue
			}
		}
		if err := ctx.Err(); err != nil {
			r.err = err
			return
		}
		if got.err == nil {
			r.value = got.value
			return
		}
		failures = append(failures, got.err)
		if alarm != nil {
			// A known failure needs no further delay. Count this separately.
			alarm = nil
			r.fallback = true
			launch()
		} else if len(failures) == r.calls {
			r.err = errors.Join(failures...)
			return
		}
	}
}
