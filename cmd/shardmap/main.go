// Command shardmap compares a single lock with partitioned counters.
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"time"
)

const trials = 5

var counts = []int{1, 4, 16, 64}

type metrics struct {
	rate, setupBytes, runBytes, allocations [trials]float64
}

func (m *metrics) measure(trial int, ops []operation, workers int, ref *reference) error {
	var before, ready, after runtime.MemStats
	runtime.ReadMemStats(&before)
	t, err := newTable(len(ref.load))
	if err != nil {
		return err
	}
	runtime.ReadMemStats(&ready)
	start := time.Now()
	out := replay(t, ops, workers)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	m.rate[trial] = float64(len(ops)) / elapsed.Seconds() / 1e6
	m.setupBytes[trial] = float64(ready.TotalAlloc - before.TotalAlloc)
	m.runBytes[trial] = float64(after.TotalAlloc - ready.TotalAlloc)
	m.allocations[trial] = float64(after.Mallocs - ready.Mallocs)
	return ref.check(t, out, len(ops))
}

func summary(x [trials]float64) string {
	slices.Sort(x[:])
	return fmt.Sprintf("%g [%g,%g]", x[trials/2], x[0], x[trials-1])
}

func compare(ops []operation, workers int) error {
	refs := make([]*reference, len(counts))
	results := make([]metrics, len(counts))
	for i, n := range counts {
		refs[i] = analyze(ops, n)
	}
	for trial := range trials {
		for j := range counts {
			i := (trial + j) % len(counts)
			if err := results[i].measure(trial, ops, workers, refs[i]); err != nil {
				return err
			}
		}
	}
	for i, n := range counts {
		m := results[i]
		for j := range m.rate {
			m.rate[j] = math.Round(m.rate[j]*1000) / 1000
		}
		hottest := slices.Max(refs[i].load)
		fmt.Printf("workers=%d shards=%d peak=%d (%.4f%%) Mops/s=%s setup-B=%s replay-B=%s replay-allocs=%s\n",
			workers, n, hottest, 100*float64(hottest)/float64(len(ops)), summary(m.rate), summary(m.setupBytes), summary(m.runBytes), summary(m.allocations))
	}
	return nil
}

func main() {
	fmt.Printf("%s %s/%s GOMAXPROCS=%d keys=%d trials=%d median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), keys, trials)
	for _, name := range []string{"uniform", "hot"} {
		ops := trace(16, name == "hot")
		fmt.Printf("%s operations=%d\n", name, len(ops))
		for _, workers := range []int{1, 8} {
			if err := compare(ops, workers); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
