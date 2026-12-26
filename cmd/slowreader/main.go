// Command slowreader measures backpressure from a local HTTP/1.1 reader.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

const trials = 5

func summary[T ~int | ~int32 | ~int64](v []T) string {
	slices.Sort(v)
	return fmt.Sprintf("%v [%v,%v]", v[len(v)/2], v[0], v[len(v)-1])
}

func run() error {
	fmt.Printf("%s %s/%s P=%d | HTTP/1.1 loopback payload=%d requested SO_SNDBUF=%d flush per chunk\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), size, sendBuffer)
	fmt.Printf("slow reader: %d x %d B, wait %s before each | %d trials median [min,max]\n", reads, readSize, pace, trials)
	for _, chunk := range []int{1024, 32768} {
		for _, c := range []config{{chunk, 2 * time.Second, false}, {chunk, time.Second, true}, {chunk, 40 * time.Millisecond, true}} {
			var written, read []int
			var elapsed []time.Duration
			var atClose, joined []int32
			outcomes := map[string]int{}
			for range trials {
				s, err := trial(context.Background(), c)
				if err != nil {
					return fmt.Errorf("%+v: %w", c, err)
				}
				written = append(written, s.accepted)
				read = append(read, s.read)
				elapsed = append(elapsed, s.elapsed.Round(time.Microsecond))
				atClose = append(atClose, s.afterClose)
				joined = append(joined, s.afterJoin)
				outcomes[s.stage+"/"+outcome(s.err)]++
			}
			fmt.Printf("slow=%t chunk=%d deadline=%s outcomes=%v\n", c.slow, chunk, c.budget, outcomes)
			fmt.Printf("  accepted=%s read=%s handler=%s\n", summary(written), summary(read), summary(elapsed))
			fmt.Printf("  active after Body.Close=%s after join=%s\n", summary(atClose), summary(joined))
		}
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
