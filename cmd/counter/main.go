// Command counter compares three ways to count the same set of increments.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
)

const (
	workers   = 8
	batch     = 10_000
	queueSize = 64
)

var methods = [...]string{"mutex", "atomic", "channel"}

// run creates a fresh counter. All participants signal readiness before the
// start gate opens. Only the coordinator closes the queue, after all sends.
func run(method string, total int) (int64, error) {
	if total < 0 {
		return 0, fmt.Errorf("negative increment count: %d", total)
	}
	gate := make(chan struct{})
	var ready, writers, owner sync.WaitGroup
	var count int64
	var value atomic.Int64
	var increment func()
	var queue chan struct{}
	switch method {
	case "mutex":
		var mu sync.Mutex
		increment = func() {
			mu.Lock()
			count++
			mu.Unlock()
		}
	case "atomic":
		increment = func() { value.Add(1) }
	case "channel":
		queue = make(chan struct{}, queueSize)
		increment = func() { queue <- struct{}{} }
		ready.Add(1)
		owner.Add(1)
		go func() {
			defer owner.Done()
			ready.Done()
			<-gate
			for range queue {
				count++
			}
		}()
	default:
		return 0, fmt.Errorf("unknown method %q", method)
	}
	ready.Add(workers)
	writers.Add(workers)
	for i := 0; i < workers; i++ {
		n := total / workers
		if i < total%workers {
			n++
		}
		go func() {
			defer writers.Done()
			ready.Done()
			<-gate
			for j := 0; j < n; j++ {
				increment()
			}
		}()
	}
	ready.Wait()
	close(gate)
	writers.Wait()
	if queue != nil {
		close(queue)
		owner.Wait()
	}
	if method == "atomic" {
		return value.Load(), nil
	}
	return count, nil
}

func main() {
	n := flag.Int("n", batch, "total increments shared by all writers")
	flag.Parse()
	if *n < 0 || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	fmt.Printf("GOMAXPROCS=%d writers=%d total=%d channel capacity=%d\n", runtime.GOMAXPROCS(0), workers, *n, queueSize)
	for _, method := range methods {
		got, err := run(method, *n)
		if err != nil || got != int64(*n) {
			fmt.Fprintf(os.Stderr, "%s: got %d, expected %d, error=%v\n", method, got, *n, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %d\n", method, got)
	}
}
