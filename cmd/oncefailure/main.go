// Command oncefailure compares cached initialization failure with retries.
package main

import (
	"errors"
	"fmt"
	"sync"
)

var unavailable = errors.New("source unavailable")

func wave(n int, load func() result) []result {
	out := make([]result, n)
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(n)
	done.Add(n)
	for i := range n {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			out[i] = load()
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	return out
}

type observation struct {
	phase    string
	attempts int
	results  []result
}

func demo(retry bool) []observation {
	const callers = 4
	var attempts int
	var recovered bool
	var joined sync.WaitGroup
	fetch := func() (config, error) {
		attempts++
		if retry {
			// Hold the leader until the other three have joined this attempt.
			joined.Wait()
		}
		if !recovered {
			return config{host: "partial"}, unavailable
		}
		return config{host: "cache.local", port: 6379}, nil
	}

	load := (&onceLoader{fetch: fetch}).load
	if retry {
		load = (&retryLoader{fetch: fetch, onWait: joined.Done}).load
	}
	var observations []observation
	for i, phase := range []string{"down", "recovered", "repeat"} {
		if retry && i < 2 {
			joined.Add(callers - 1)
		}
		results := wave(callers, load)
		observations = append(observations, observation{phase, attempts, results})
		// wave joins all callers before this source state change.
		recovered = true
	}
	return observations
}

func main() {
	for _, mode := range []string{"once", "retry"} {
		for _, o := range demo(mode == "retry") {
			fmt.Printf("%s %s attempts=%d\n", mode, o.phase, o.attempts)
			for id, r := range o.results {
				fmt.Printf("  caller=%d config=%+v err=%v\n", id+1, r.cfg, r.err)
			}
		}
	}
}
