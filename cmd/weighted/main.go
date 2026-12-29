// Command weighted compares admission policies for a simulated weighted semaphore.
package main

import (
	"fmt"
	"math/rand"
	"os"
)

func example() []job {
	jobs := []job{{0, 1, 4}, {1, 8, 2}}
	for range 7 {
		jobs = append(jobs, job{1, 1, 6})
	}
	return jobs
}

// Each additional short job overlaps its predecessor.
func stream(n int) []job {
	jobs := []job{{0, 1, 3}, {1, 8, 2}}
	for i := range n {
		jobs = append(jobs, job{i + 1, 1, 3})
	}
	return jobs
}

func seeded(seed int64) []job {
	rng := rand.New(rand.NewSource(seed))
	var jobs []job
	for t := range 32 {
		for range 1 + rng.Intn(4) {
			weight := 1
			if rng.Intn(8) == 0 {
				weight = 8
			}
			jobs = append(jobs, job{t, weight, 1 + rng.Intn(7)})
		}
	}
	return jobs
}

func compare(name string, jobs []job) error {
	for _, mode := range []struct {
		name string
		p    policy
	}{{"FIFO", fifo}, {"first-fit", firstFit}} {
		r, err := simulate(jobs, mode.p)
		if err != nil {
			return err
		}
		fmt.Printf("%s %s %d %d %d %d %d %.2f%% %d\n", name, mode.name, r.completed, r.elapsed, r.busy, r.idle, r.queuedIdle, r.utilization(), r.maxLargeWait)
	}
	return nil
}

func runLab() error {
	fmt.Println("capacity=8 logical ticks")
	fmt.Println("trace policy completed elapsed busy idle queued-idle utilization max-wait-8")
	if err := compare("example", example()); err != nil {
		return err
	}
	for _, n := range []int{8, 64} {
		if err := compare(fmt.Sprintf("stream-%d", n), stream(n)); err != nil {
			return err
		}
	}
	for _, seed := range []int64{34, 101, 2026} {
		if err := compare(fmt.Sprintf("seed-%d", seed), seeded(seed)); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := runLab(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
