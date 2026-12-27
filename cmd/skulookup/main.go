// Command skulookup estimates how many lookups amortize an index build.
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"time"
)

var sizes = []int{8, 128, 2048}
var ratios = []int{0, 50, 100}

const trials = 5

type samples [trials]float64

func (s samples) stats() (lo, mid, hi float64) {
	slices.Sort(s[:])
	return s[0], s[trials/2], s[trials-1]
}

func (s samples) String() string {
	lo, mid, hi := s.stats()
	return fmt.Sprintf("%.2f [%.2f,%.2f]", mid, lo, hi)
}

// Linear scan uses the given slice directly and has zero extra build cost.
func crossover(build, linear, candidate samples) string {
	lmin, lmed, lmax := linear.stats()
	cmin, cmed, cmax := candidate.stats()
	_, cost, _ := build.stats()
	if lmin <= cmax && cmin <= lmax {
		return "noisy"
	}
	if lmed <= cmed {
		return "none"
	}
	return fmt.Sprintf("%.0f", math.Ceil(cost/(lmed-cmed)))
}

func buildTime(m method, rows []record, repeats int) float64 {
	start := time.Now()
	for range repeats {
		x := m.build(rows)
		runtime.KeepAlive(x)
	}
	return float64(time.Since(start)) / float64(repeats)
}

func queryTime(m method, x index, q []query, repeats int) float64 {
	sum := 0
	start := time.Now()
	for range repeats {
		for _, v := range q {
			if price, ok := m.find(x, v.sku); ok {
				sum += price + 1
			}
		}
	}
	elapsed := time.Since(start)
	runtime.KeepAlive(sum)
	return float64(elapsed) / float64(repeats*len(q))
}

func compare(n int) error {
	rows := catalog(n)
	builds := make([]samples, len(methods))
	indexes := make([]index, len(methods))
	for i, m := range methods {
		indexes[i] = m.build(rows)
	}
	// Alternate the two real builds, with fresh storage on each iteration.
	for t := range trials {
		for j := range 2 {
			i := 1 + (t+j)%2
			builds[i][t] = buildTime(methods[i], rows, 65536/n)
		}
	}
	fmt.Printf("n=%d build-ns binary=%s map=%s\n", n, builds[1], builds[2])
	for _, hit := range ratios {
		q := queries(n, hit)
		for i, m := range methods {
			if err := verify(m, indexes[i], q); err != nil {
				return err
			}
		}
		times := make([]samples, len(methods))
		for t := range trials {
			for j := range methods {
				i := (t + j) % len(methods)
				times[i][t] = queryTime(methods[i], indexes[i], q, max(1, min(32, 512/n)))
			}
		}
		for i, m := range methods {
			at := "-"
			if i > 0 {
				at = crossover(builds[i], times[0], times[i])
			}
			fmt.Printf("hit=%d%% %s ns/query=%s break-even=%s\n", hit, m.name, times[i], at)
		}
	}
	return nil
}

func main() {
	fmt.Printf("%s %s/%s GOMAXPROCS=%d queries=%d trials=%d median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), queryCount, trials)
	for _, n := range sizes {
		if err := compare(n); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
