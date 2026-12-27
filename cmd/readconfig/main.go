// Command readconfig compares two ways to publish a read-mostly policy.
package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"
)

const (
	rounds   = 64
	requests = 8192 // total per round, divided equally among readers
	trials   = 5
)

type workload struct {
	readers, writes int
}

type sample struct {
	readNS, writeNS, millionOps, bytesPerOp, allocsPerK float64
}

type report struct {
	elapsed time.Duration
	count   int
	bad     int
}

// Each round starts one burst of writes and a fixed batch of reads.
// Validate every request against both the policy and this round's version bounds.
func readBatch(s store, n int, first, last uint64) report {
	r := report{}
	start := time.Now()
	previous := first
	for range n {
		c := s.snapshot()
		if !c.valid() || c.version < previous || c.version > last {
			r.bad++
		}
		previous = c.version
		r.count++
	}
	r.elapsed = time.Since(start)
	return r
}

func measure(s store, w workload) (sample, error) {
	s.publish(policy(1))
	var ready, done sync.WaitGroup
	ready.Add(w.readers)
	done.Add(w.readers)
	gates := make([]chan struct{}, rounds)
	for i := range gates {
		gates[i] = make(chan struct{})
	}
	writing := make(chan struct{}, 1)
	reports := make(chan report, w.readers)
	for id := range w.readers {
		go func() {
			defer done.Done()
			ready.Done()
			for i, gate := range gates {
				<-gate
				first := uint64(1 + i*w.writes)
				last := first + uint64(w.writes)
				n := requests / w.readers
				if id != 0 {
					reports <- readBatch(s, n, first, last)
					continue
				}
				// Reader zero triggers the burst after its first quarter.
				// Exclude the notification from its read timer.
				a := readBatch(s, n/4, first, first)
				writing <- struct{}{}
				b := readBatch(s, n-n/4, first, last)
				reports <- report{a.elapsed + b.elapsed, a.count + b.count, a.bad + b.bad}
			}
		}()
	}
	ready.Wait()
	var before, after runtime.MemStats
	var readTime, writeTime time.Duration
	var reads, bad int
	version := uint64(1)
	runtime.ReadMemStats(&before)
	start := time.Now()
	for _, gate := range gates {
		close(gate)
		<-writing
		t := time.Now()
		for range w.writes {
			version++
			s.publish(policy(version))
		}
		writeTime += time.Since(t)
		for range w.readers {
			r := <-reports
			readTime += r.elapsed
			reads += r.count
			bad += r.bad
		}
	}
	done.Wait()
	wall := time.Since(start)
	runtime.ReadMemStats(&after)
	writes := rounds * w.writes
	if bad != 0 || reads != rounds*requests || s.snapshot() != policy(uint64(1+writes)) {
		return sample{}, fmt.Errorf("invalid run: bad=%d reads=%d final version=%d", bad, reads, s.snapshot().version)
	}
	ops := float64(reads + writes)
	return sample{
		readNS:     float64(readTime) / float64(reads),
		writeNS:    float64(writeTime) / float64(writes),
		millionOps: ops / wall.Seconds() / 1e6,
		bytesPerOp: float64(after.TotalAlloc-before.TotalAlloc) / ops,
		allocsPerK: 1000 * float64(after.Mallocs-before.Mallocs) / ops,
	}, nil
}

func summary(values [trials]float64) string {
	slices.Sort(values[:])
	return fmt.Sprintf("%.3f [%.3f,%.3f]", values[trials/2], values[0], values[trials-1])
}

func run(w workload) error {
	fmt.Printf("readers=%d reads=%d writes=%d\n", w.readers, rounds*requests, rounds*w.writes)
	var results [2][trials]sample
	for t := range trials {
		for j := range methods {
			i := (t + j) % len(methods)
			m := methods[i]
			r, err := measure(m.newStore(), w)
			if err != nil {
				return fmt.Errorf("%s: %w", m.name, err)
			}
			results[i][t] = r
		}
	}
	for i, m := range methods {
		var read, write, throughput, bytes, allocs [trials]float64
		for j, r := range results[i] {
			read[j], write[j], throughput[j] = r.readNS, r.writeNS, r.millionOps
			bytes[j], allocs[j] = r.bytesPerOp, r.allocsPerK
		}
		fmt.Printf("  %s read-ns=%s write-ns=%s Mops/s=%s B/op=%s allocs/1k=%s\n",
			m.name, summary(read), summary(write), summary(throughput), summary(bytes), summary(allocs))
	}
	return nil
}

func main() {
	fmt.Printf("%s %s/%s GOMAXPROCS=%d rounds=%d trials=%d median [min,max]\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), rounds, trials)
	for _, w := range []workload{{1, 8}, {8, 8}, {1, 256}, {8, 256}} {
		if err := run(w); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
