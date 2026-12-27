package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type operation struct {
	key  int
	read bool
}

// One block visits every key with three increments and one read.
// In the skewed trace three of every four blocks target key zero instead.
func trace(blocks int, hot bool) []operation {
	ops := make([]operation, 0, blocks*keys*4)
	for block := range blocks {
		for k := range keys {
			if hot && block%4 != 0 {
				k = 0
			}
			for i := range 4 {
				ops = append(ops, operation{k, i == 3})
			}
		}
	}
	rng := rand.New(rand.NewSource(30))
	rng.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })
	return ops
}

type reference struct {
	maxReadSum int64
	values     [keys]int
	load       []int
	reads      int
}

// Compute routing statistics outside the hot path.
func analyze(ops []operation, count int) *reference {
	r := &reference{load: make([]int, count)}
	for _, op := range ops {
		r.load[index(op.key, count)]++
		if op.read {
			r.reads++
		} else {
			r.values[op.key]++
		}
	}
	for _, op := range ops {
		if op.read {
			r.maxReadSum += int64(r.values[op.key])
		}
	}
	return r
}

type result struct {
	reads, writes int
	sum           int64
}

// Each worker gets a contiguous, disjoint portion of the same shuffled trace.
func replay(t table, ops []operation, workers int) []result {
	out := make([]result, workers)
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(workers)
	done.Add(workers)
	for id := range workers {
		go func() {
			defer done.Done()
			part := ops[len(ops)*id/workers : len(ops)*(id+1)/workers]
			var r result
			ready.Done()
			<-start
			for _, op := range part {
				if op.read {
					r.sum += int64(t.read(op.key))
					r.reads++
				} else {
					t.increment(op.key)
					r.writes++
				}
			}
			out[id] = r
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	return out
}

// Called only after all workers exit. No global snapshot during replay.
func (r *reference) check(t table, out []result, total int) error {
	var reads, writes, load int
	var sum int64
	for _, worker := range out {
		reads += worker.reads
		writes += worker.writes
		sum += worker.sum
	}
	for i := range t {
		load += r.load[i]
		if len(t[i].values) != keys/len(t) {
			return fmt.Errorf("unexpected size of shard %d", i)
		}
	}
	if load != total || reads != r.reads || reads+writes != total || sum < 0 || sum > r.maxReadSum {
		return fmt.Errorf("load=%d reads=%d writes=%d sum=%d", load, reads, writes, sum)
	}
	for k, want := range r.values {
		got, ok := t[index(k, len(t))].values[k]
		if !ok || got != want {
			return fmt.Errorf("key %d: got %d (present=%t), want %d", k, got, ok, want)
		}
	}
	return nil
}
