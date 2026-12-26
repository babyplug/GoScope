// Command fanout models parallel, all-success requests without wall-clock waits.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
)

const trials = 5

var widths = [...]int{1, 5, 20, 50}

func summary(values []int) string {
	slices.Sort(values)
	return fmt.Sprintf("%d [%d,%d]", values[len(values)/2], values[0], values[len(values)-1])
}

func run(seed int64) error {
	fmt.Printf("MODELED ms | %d trials | first seed %d (+1/trial) | median [min,max]\n", trials, seed)
	fmt.Printf("Each trial: %d requests, %d observations per endpoint, slow >= %d ms\n", samples, samples, slowMS)
	var results [2][len(widths)][]stats
	for i := range trials {
		t, err := generate(seed + int64(i))
		if err != nil {
			return err
		}
		if i == 0 {
			fmt.Printf("Each endpoint in both modes: p50=%d p99=%d slow=%d/%d\n", t.individual.p50, t.individual.p99, t.individual.slow, samples)
		}
		for mode, cols := range [][][]int{t.independent, t.correlated} {
			for j, width := range widths {
				r, err := analyze(cols[:width])
				if err != nil {
					return err
				}
				results[mode][j] = append(results[mode][j], r)
			}
		}
	}
	fmt.Printf("%-12s %3s %7s %-15s %-16s %s\n", "mode", "N", "calls", "request p50", "request p99", "slow requests")
	for mode, name := range []string{"independent", "correlated"} {
		for j, width := range widths {
			var p50, p99, slow []int
			for _, r := range results[mode][j] {
				p50 = append(p50, r.p50)
				p99 = append(p99, r.p99)
				slow = append(slow, r.slow)
			}
			fmt.Printf("%-12s %3d %7d %-15s %-16s %s\n", name, width, width*samples, summary(p50), summary(p99), summary(slow))
		}
	}
	return nil
}

func main() {
	seed := flag.Int64("seed", 21, "first trial seed")
	flag.Parse()
	if err := run(*seed); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
