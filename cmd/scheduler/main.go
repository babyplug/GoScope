// Command scheduler measures a fixed batch with and without a timer per job.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"
)

const (
	jobs   = 64
	steps  = 200_000
	delay  = 2 * time.Millisecond
	trials = 5
)

// A fixed amount of sequential integer work. uint64 wraps by design.
func checksum(id int) uint64 {
	sum := uint64(id + 1)
	for i := 0; i < steps; i++ {
		sum = (sum ^ uint64(i)) * 1099511628211
	}
	return sum
}

func reference(n int) []uint64 {
	sums := make([]uint64, n)
	for id := range sums {
		sums[id] = checksum(id)
	}
	return sums
}

type result struct {
	id  int
	sum uint64
}

func verify(results <-chan result, want []uint64) error {
	seen := make([]bool, len(want))
	for r := range results {
		if r.id < 0 || r.id >= len(want) || seen[r.id] {
			return fmt.Errorf("unexpected or duplicate job %d", r.id)
		}
		if r.sum != want[r.id] {
			return fmt.Errorf("job %d: checksum %x, want %x", r.id, r.sum, want[r.id])
		}
		seen[r.id] = true
	}
	if id := slices.Index(seen, false); id >= 0 {
		return fmt.Errorf("missing job %d", id)
	}
	return nil
}

type sample struct {
	wall time.Duration
	peak int
}

// nil skips waiting. Tests can supply a clock that never ticks.
type clock func() <-chan time.Time

func timer() <-chan time.Time { return time.After(delay) }

func run(ctx context.Context, want []uint64, workers, procs int, tick clock) (sample, error) {
	previous := runtime.GOMAXPROCS(procs)
	defer runtime.GOMAXPROCS(previous)

	queue := make(chan int, len(want))
	for id := range want {
		queue <- id
	}
	close(queue)
	results := make(chan result, len(want))
	gate := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(workers)
	done.Add(workers)
	var mu sync.Mutex
	active, peak := 0, 0
	for i := 0; i < workers; i++ {
		go func() {
			defer done.Done()
			ready.Done()
			<-gate
			for id := range queue {
				if ctx.Err() != nil {
					return
				}
				mu.Lock()
				active++
				peak = max(peak, active)
				mu.Unlock()

				if tick != nil {
					select {
					case <-ctx.Done():
						return
					case <-tick():
					}
				}
				sum := checksum(id)
				mu.Lock()
				active--
				mu.Unlock()
				results <- result{id, sum}
			}
		}()
	}
	ready.Wait()
	start := time.Now()
	close(gate)
	done.Wait()
	elapsed := time.Since(start)
	close(results)
	if err := ctx.Err(); err != nil {
		return sample{}, err
	}
	if err := verify(results, want); err != nil {
		return sample{}, err
	}
	return sample{elapsed, peak}, nil
}

func summary[T int | time.Duration](values [trials]T) string {
	slices.Sort(values[:])
	return fmt.Sprintf("%v [%v, %v]", values[trials/2], values[0], values[trials-1])
}

func experiment(ctx context.Context) error {
	want := reference(jobs)
	fmt.Printf("%s %s/%s NumCPU=%d initial GOMAXPROCS=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Printf("jobs=%d steps/job=%d wait/job=%s trials=%d median [min, max]\n", jobs, steps, delay, trials)
	fmt.Println("mode\tP\tworkers\twall\tjobs/s\tpeak")
	for _, mode := range []struct {
		name string
		tick clock
	}{{"cpu", nil}, {"wait", timer}} {
		for _, p := range []int{1, 2, 4} {
			for _, w := range []int{1, 4, 16} {
				var walls [trials]time.Duration
				var rates, peaks [trials]int
				for i := range walls {
					s, err := run(ctx, want, w, p, mode.tick)
					if err != nil {
						return fmt.Errorf("%s P%d W%d trial %d: %w", mode.name, p, w, i+1, err)
					}
					walls[i] = s.wall
					rates[i] = int(jobs/s.wall.Seconds() + 0.5)
					peaks[i] = s.peak
				}
				fmt.Printf("%s\t%d\t%d\t%s\t%s\t%s\n", mode.name, p, w, summary(walls), summary(rates), summary(peaks))
			}
		}
	}
	return nil
}

func main() {
	if err := experiment(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
