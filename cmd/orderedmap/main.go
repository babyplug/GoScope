// Command orderedmap compares completion-order and input-order streaming.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

const (
	workers = 8
	items   = 512
	trials  = 5
)

// A bounded CPU task shared by both modes.
func transform(x int) int {
	for range 2048 {
		x = (x*33 + 17) % 65521
	}
	return x
}

type measurement struct {
	first         time.Duration
	peak          int
	beforeRelease int
}

func measure(ctx context.Context, input, want []int, ordered bool) (measurement, error) {
	// The demonstration requires multiple workers so later jobs can run.
	started := make(chan struct{})
	release := make(chan struct{})
	out := make([]item, 0, len(input))
	var m measurement
	accepted := 0
	opt := options{workers: workers, ordered: ordered, accepted: func(i int) {
		if i != 0 {
			accepted++
			if accepted == len(input)-1 {
				m.beforeRelease = len(out)
				close(release)
			}
		}
	}}
	work := func(ctx context.Context, i, x int) (int, error) {
		if len(input) > 1 {
			gate := started
			if i == 0 {
				close(started)
				gate = release
			}
			select {
			case <-gate:
			case <-ctx.Done():
				return 0, context.Cause(ctx)
			}
		}
		return transform(x), nil
	}
	start := time.Now()
	peak, err := parallelMap(ctx, input, opt, work, func(_ context.Context, v item) error {
		if len(out) == 0 {
			m.first = time.Since(start)
		}
		out = append(out, v)
		return nil
	})
	if err != nil {
		return m, err
	}
	m.peak = peak
	if len(out) != len(want) {
		return m, fmt.Errorf("got %d items, want %d", len(out), len(want))
	}
	seen := make([]bool, len(want))
	for pos, v := range out {
		if v.index < 0 || v.index >= len(want) || seen[v.index] || v.value != want[v.index] || (ordered && pos != v.index) {
			return m, fmt.Errorf("invalid output at %d: %+v", pos, v)
		}
		seen[v.index] = true
	}
	return m, nil
}

func run(ctx context.Context) error {
	input, want := make([]int, items), make([]int, items)
	for i := range input {
		input[i] = i % 37
		want[i] = transform(input[i])
	}
	var times [2][trials]time.Duration
	fmt.Printf("%s %s/%s GOMAXPROCS=%d workers=%d items=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), workers, items)
	names := []string{"unordered", "ordered"}
	for t := range trials {
		for j := range names {
			i := (t + j) % len(names)
			m, err := measure(ctx, input, want, i == 1)
			if err != nil {
				return err
			}
			times[i][t] = m.first
			fmt.Printf("%s trial=%d first=%v peak=%d emitted-before-release=%d\n", names[i], t+1, m.first, m.peak, m.beforeRelease)
		}
	}
	for i, name := range names {
		x := times[i][:]
		slices.Sort(x)
		fmt.Printf("%s first median=%v range=[%v,%v]\n", name, x[trials/2], x[0], x[trials-1])
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
