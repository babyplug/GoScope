package main

import (
	"context"
	"fmt"
	"runtime/trace"
	"sync"
	"time"
)

const (
	jobs          = 48
	workers       = 4
	delay         = 2 * time.Millisecond
	slowWorker    = "worker"
	slowCollector = "collector"
)

type result struct {
	id    int
	value int
}

func produce(ctx context.Context, in chan<- int) {
	defer close(in)
	for id := 0; id < jobs; id++ {
		trace.WithRegion(ctx, "send", func() { in <- id })
	}
}

func worker(ctx context.Context, slow string, in <-chan int, out chan<- result, done *sync.WaitGroup) {
	defer done.Done()
	for id := range in {
		var value int
		trace.WithRegion(ctx, "work", func() {
			if slow == slowWorker {
				time.Sleep(delay)
			}
			value = (id + 1) * (id + 1)
		})
		// Keep time blocked on the collector out of the work region.
		trace.WithRegion(ctx, "deliver", func() { out <- result{id, value} })
	}
}

func collect(ctx context.Context, slow string, out <-chan result) []result {
	results := make([]result, 0, jobs)
	for r := range out {
		trace.WithRegion(ctx, "collect", func() {
			if slow == slowCollector {
				time.Sleep(delay)
			}
			results = append(results, r)
		})
	}
	return results
}

func pipeline(slow string) []result {
	ctx, task := trace.NewTask(context.Background(), "slow-"+slow)
	defer task.End()
	in := make(chan int)
	out := make(chan result)
	var done sync.WaitGroup
	done.Add(workers)
	go produce(ctx, in)
	for i := 0; i < workers; i++ {
		go worker(ctx, slow, in, out, &done)
	}
	go func() { done.Wait(); close(out) }()
	return collect(ctx, slow, out)
}

func verify(results []result) (int, error) {
	if len(results) != jobs {
		return 0, fmt.Errorf("got %d results, want %d", len(results), jobs)
	}
	var seen [jobs]bool
	sum := 0
	for _, r := range results {
		if r.id < 0 || r.id >= jobs || seen[r.id] {
			return 0, fmt.Errorf("invalid or duplicate ID %d", r.id)
		}
		seen[r.id] = true
		if r.value != (r.id+1)*(r.id+1) {
			return 0, fmt.Errorf("wrong value for ID %d", r.id)
		}
		sum += r.value
	}
	const expected = jobs * (jobs + 1) * (2*jobs + 1) / 6
	if sum != expected {
		return 0, fmt.Errorf("checksum %d, want %d", sum, expected)
	}
	return sum, nil
}
