// Command shutdown demonstrates coordinated pipeline teardown.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

var injected = errors.New("injected failure")

func double(_ context.Context, x item) (int, error) { return x.value * 2, nil }
func accept(context.Context, item) error            { return nil }

// With two producers, items 0 and 1 each precede their own later item.
// Three workers can therefore reach both even if one producer runs first.
func demo(ctx context.Context, fail bool) (report, error) {
	opt := options{producers: 2, workers: 3, consumers: 2}
	in := []int{10, 20, 30, 40}
	if !fail {
		return pipeline(ctx, in, opt, double, accept)
	}

	ack := make(chan struct{})
	apply := func(ctx context.Context, x item) (int, error) {
		switch x.id {
		case 0:
			return double(ctx, x)
		case 1:
			select {
			case <-ack:
				return 0, injected
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		default:
			<-ctx.Done()
			return 0, ctx.Err()
		}
	}
	return pipeline(ctx, in, opt, apply, func(_ context.Context, x item) error {
		if x.id == 0 {
			close(ack)
		}
		return nil
	})
}

func run(ctx context.Context) error {
	for _, fail := range []bool{false, true} {
		r, err := demo(ctx, fail)
		slices.SortFunc(r.accepted, func(a, b item) int { return a.id - b.id })
		fmt.Printf("complete=%t accepted=%v joined=%d/%d cause=%v injected=%t\n",
			err == nil, r.accepted, r.joined, r.started, err, errors.Is(err, injected))
		if r.joined != r.started || (!fail && err != nil) || (fail && !errors.Is(err, injected)) {
			return fmt.Errorf("unexpected shutdown: %+v cause=%v", r, err)
		}
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
