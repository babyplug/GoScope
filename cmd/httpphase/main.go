// Command httpphase isolates three HTTP/1.1 intervals on loopback.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

const delay = 25 * time.Millisecond
const trials = 5

func timedHold(ctx context.Context, _ sample) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

func summary(v []time.Duration) string {
	slices.Sort(v)
	return fmt.Sprintf("%v [%v,%v]", v[len(v)/2], v[0], v[len(v)-1])
}

func run() error {
	fmt.Printf("%s %s/%s P=%d | loopback HTTP/1.1 MaxConnsPerHost=1 | delay=%s trials=%d | median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), delay, trials)
	for _, p := range cases {
		var columns [5][]time.Duration
		for range trials {
			s, err := trial(context.Background(), p, timedHold)
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			for i, d := range []time.Duration{s.got.Sub(s.get), s.first.Sub(s.wrote), s.eof.Sub(s.first), s.eof.Sub(s.headers), s.eof.Sub(s.get)} {
				columns[i] = append(columns[i], d.Round(time.Microsecond))
			}
		}
		fmt.Printf("%s reused=%d/%d status=200 body=verified\n", p, trials, trials)
		for i, label := range []string{"GetConn->GotConn", "WroteRequest->first", "first->EOF", "Do return->EOF", "GetConn->EOF"} {
			fmt.Printf("  %-20s %s\n", label, summary(columns[i]))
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
