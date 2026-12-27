// Command hedge measures local timer-backed reads, including loser cleanup.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"time"
)

const (
	requests = 1000
	workers  = 32
	delay    = 8 * time.Millisecond
	trials   = 5
)

var failed = errors.New("replica failed")

type replica struct {
	wait time.Duration
	fail bool
}
type pair [2]replica

func workload(seed int64) []pair {
	rng := rand.New(rand.NewSource(seed))
	in := make([]pair, requests)
	for i := range in {
		for j := range in[i] {
			ms := 2 + rng.Intn(3)
			if rng.Intn(10) == 0 {
				ms = 20 + rng.Intn(10)
			}
			in[i][j] = replica{time.Duration(ms) * time.Millisecond, rng.Intn(50) == 0}
		}
	}
	return in
}

func (p pair) get(ctx context.Context, id int) (string, error) {
	t := time.NewTimer(p[id].wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-t.C:
		if p[id].fail {
			return "", failed
		}
		return "sku-42", nil
	}
}

type observation struct {
	result
	elapsed time.Duration
}

func measure(in []pair, hedge bool) []observation {
	out := make([]observation, len(in))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				start := time.Now()
				var alarm <-chan time.Time
				var timer *time.Timer
				if hedge {
					timer = time.NewTimer(delay)
					alarm = timer.C
				}
				r := read(context.Background(), alarm, in[i].get)
				if timer != nil {
					timer.Stop()
				}
				out[i] = observation{r, time.Since(start)}
			}
		}()
	}
	for i := range in {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

type counts struct{ ok, fail, cancel int }

func (c *counts) add(err error) {
	switch {
	case err == nil:
		c.ok++
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		c.cancel++
	default:
		c.fail++
	}
}

type metrics struct {
	requests, calls counts
	extra, fallback int
	all, paired     []time.Duration
}

func collect(rows, other []observation) metrics {
	var m metrics
	for i, r := range rows {
		m.requests.add(r.err)
		m.extra += r.calls - 1
		if r.fallback {
			m.fallback++
		}
		for _, err := range r.attempts[:r.calls] {
			m.calls.add(err)
		}
		m.all = append(m.all, r.elapsed)
		if r.err == nil && other[i].err == nil {
			m.paired = append(m.paired, r.elapsed)
		}
	}
	slices.Sort(m.all)
	slices.Sort(m.paired)
	return m
}

func summary[T ~int | ~int64](v []T) string {
	slices.Sort(v)
	return fmt.Sprintf("%v [%v,%v]", v[len(v)/2], v[0], v[len(v)-1])
}

func report(name string, rows []metrics) {
	fmt.Println(name)
	for _, paired := range []bool{false, true} {
		label := "all"
		var n []int
		var p50, p99 []time.Duration
		for _, m := range rows {
			d := m.all
			if paired {
				label = "paired success"
				d = m.paired
			}
			n = append(n, len(d))
			if len(d) == 0 {
				continue
			}
			p50 = append(p50, d[(50*len(d)-1)/100].Round(time.Microsecond))
			p99 = append(p99, d[(99*len(d)-1)/100].Round(time.Microsecond))
		}
		if len(p50) != len(rows) {
			fmt.Println(label, "insufficient samples")
			continue
		}
		fmt.Printf("  %s n=%s p50=%s p99=%s\n", label, summary(n), summary(p50), summary(p99))
	}
	var extra, hedges, fallback []int
	for _, m := range rows {
		extra = append(extra, m.extra)
		hedges = append(hedges, m.extra-m.fallback)
		fallback = append(fallback, m.fallback)
	}
	fmt.Printf("  extra=%s delayed=%s fallback=%s\n", summary(extra), summary(hedges), summary(fallback))
	for _, label := range []string{"requests", "calls"} {
		var ok, fail, cancel, total []int
		for _, m := range rows {
			c := m.requests
			if label == "calls" {
				c = m.calls
			}
			ok = append(ok, c.ok)
			fail = append(fail, c.fail)
			cancel = append(cancel, c.cancel)
			total = append(total, c.ok+c.fail+c.cancel)
		}
		fmt.Printf("  %s total=%s success=%s error=%s cancel=%s\n", label, summary(total), summary(ok), summary(fail), summary(cancel))
	}
}

func main() {
	fmt.Printf("%s %s/%s P=%d workers=%d delay=%s | measured wall time | seeds 22..26 | median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), workers, delay)
	var base, hedged []metrics
	for i := range trials {
		in := workload(int64(22 + i))
		first := measure(in, i%2 == 1)
		second := measure(in, i%2 == 0)
		if i%2 == 1 {
			first, second = second, first
		}
		base = append(base, collect(first, second))
		hedged = append(hedged, collect(second, first))
	}
	report("primary only", base)
	report("hedged", hedged)
}
