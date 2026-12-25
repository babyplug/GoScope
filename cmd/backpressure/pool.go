package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

const workers = 4

type policy string

const (
	wait   policy = "wait"
	reject policy = "reject"
)

type admission int

const (
	accepted admission = iota + 1
	rejected
	canceledBefore
)

type job struct {
	id                int
	ctx               context.Context
	offered, admitted time.Time
	stamped           chan struct{}
}

type result struct {
	id                 int
	completed          bool
	send, queue, total time.Duration
}

type work func(context.Context, int) bool

// A single producer owns admissions and closes the queue. Workers drain
// even canceled jobs so every successful send has one terminal result.
type pool struct {
	queue      chan *job
	admissions []admission
	done       sync.WaitGroup
	mu         sync.Mutex
	results    []result
}

func newPool(capacity int, process work) *pool {
	p := &pool{queue: make(chan *job, capacity)}
	var ready sync.WaitGroup
	ready.Add(workers)
	p.done.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer p.done.Done()
			ready.Done()
			for j := range p.queue {
				// A receiver can run before the sender returns, even on a
				// buffered channel. Publish the admission timestamp first.
				<-j.stamped
				start := time.Now()
				ok := j.ctx.Err() == nil && process(j.ctx, j.id)
				end := time.Now()
				r := result{id: j.id, completed: ok, send: j.admitted.Sub(j.offered), queue: start.Sub(j.admitted), total: end.Sub(j.offered)}
				p.mu.Lock()
				p.results = append(p.results, r)
				p.mu.Unlock()
			}
		}()
	}
	ready.Wait()
	return p
}

func send(j *job, q chan<- *job, mode policy) admission {
	if j.ctx.Err() != nil {
		return canceledBefore
	}
	switch mode {
	case wait:
		select {
		case <-j.ctx.Done():
			return canceledBefore
		case q <- j:
		}
	case reject:
		select {
		case <-j.ctx.Done():
			return canceledBefore
		case q <- j:
		default:
			return rejected
		}
	default:
		panic("unknown policy")
	}
	j.admitted = time.Now()
	close(j.stamped)
	return accepted
}

func (p *pool) offer(ctx context.Context, mode policy) admission {
	j := &job{id: len(p.admissions), ctx: ctx, stamped: make(chan struct{})}
	j.offered = time.Now()
	a := send(j, p.queue, mode)
	p.admissions = append(p.admissions, a)
	return a
}

type report struct {
	offered, accepted, rejected, before, after int
	successes                                  []result
	wall                                       time.Duration
}

func (p *pool) finish(start time.Time) (report, error) {
	close(p.queue)
	p.done.Wait()
	wall := time.Since(start)
	r, err := account(p.admissions, p.results)
	r.wall = wall
	return r, err
}

func account(admissions []admission, results []result) (report, error) {
	r := report{offered: len(admissions)}
	for id, a := range admissions {
		switch a {
		case accepted:
			r.accepted++
		case rejected:
			r.rejected++
		case canceledBefore:
			r.before++
		default:
			return report{}, fmt.Errorf("invalid admission for ID %d", id)
		}
	}
	seen := make([]bool, len(admissions))
	for _, out := range results {
		id := out.id
		if id < 0 || id >= len(seen) || admissions[id] != accepted || seen[id] {
			return report{}, fmt.Errorf("unexpected or duplicate result for ID %d", id)
		}
		seen[id] = true
		if out.completed {
			r.successes = append(r.successes, out)
		} else {
			r.after++
		}
	}
	for id, a := range admissions {
		if a == accepted && !seen[id] {
			return report{}, fmt.Errorf("missing result for ID %d", id)
		}
	}
	return r, nil
}
