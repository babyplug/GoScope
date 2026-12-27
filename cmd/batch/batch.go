package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	closed    = errors.New("batcher closed")
	full      = errors.New("no batch slot")
	missing   = errors.New("missing response")
	duplicate = errors.New("duplicate response")
)

type request struct {
	id  uint64
	sku string
}
type response struct {
	id    uint64
	price int
	err   error
}
type lookup func(context.Context, []request) ([]response, error)

type result struct {
	response
	batch         uint64
	size          int
	wait, service time.Duration
}
type ticket struct {
	owner    *batcher
	req      request
	admitted time.Time
	done     chan result
	resolved bool
}

type group struct {
	items []*ticket
	due   time.Time
	stop  func() bool
}

type clock interface {
	now() time.Time
	at(time.Time, func()) func() bool
}
type wall struct{}

func (wall) now() time.Time                         { return time.Now() }
func (wall) at(due time.Time, f func()) func() bool { return time.AfterFunc(time.Until(due), f).Stop }

type config struct {
	size, slots   int
	wait, timeout time.Duration
}

type batcher struct {
	mu      sync.Mutex
	wg      sync.WaitGroup
	cfg     config
	clock   clock
	fetch   lookup
	pending *group
	active  int
	next    uint64
	closing bool
}

func newBatcher(c config, clk clock, fetch lookup) (*batcher, error) {
	if c.size < 1 || c.size > 32 || c.slots < 1 || c.slots > 16 || c.wait <= 0 || c.timeout <= 0 || clk == nil || fetch == nil {
		return nil, errors.New("require size 1..32, slots 1..16, positive durations, clock and lookup")
	}
	return &batcher{cfg: c, clock: clk, fetch: fetch}, nil
}

// Admission and handoff share one lock. Reserve a slot for the partial
// batch so its timer never needs to block on a full worker queue.
func (b *batcher) submit(sku string) (*ticket, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if sku == "" {
		return nil, errors.New("empty SKU")
	}
	if b.closing {
		return nil, closed
	}
	now := b.clock.now()
	if b.pending != nil && !now.Before(b.pending.due) {
		b.dispatch()
	}
	if b.pending == nil {
		if b.active >= b.cfg.slots {
			return nil, full
		}
		g := &group{due: now.Add(b.cfg.wait)}
		b.pending = g
		b.wg.Add(1)
		g.stop = b.clock.at(g.due, func() {
			defer b.wg.Done()
			b.mu.Lock()
			defer b.mu.Unlock()
			if b.pending == g {
				b.dispatch()
			}
		})
	}
	b.next++
	t := &ticket{owner: b, req: request{b.next, sku}, admitted: now, done: make(chan result, 1)}
	b.pending.items = append(b.pending.items, t)
	if len(b.pending.items) == b.cfg.size {
		b.dispatch()
	}
	return t, nil
}

// All resolution paths hold mu. Only the winner sends and closes.
func (t *ticket) resolve(r result) {
	if t.resolved {
		return
	}
	t.resolved = true
	t.done <- r
	close(t.done)
}

// Canceling one caller never aborts an already shared lookup.
func (t *ticket) cancel() bool {
	b := t.owner
	b.mu.Lock()
	defer b.mu.Unlock()
	if t.resolved {
		return false
	}
	t.resolve(result{response: response{id: t.req.id, err: context.Canceled}})
	if g := b.pending; g != nil {
		for i, item := range g.items {
			if item == t {
				g.items = append(g.items[:i], g.items[i+1:]...)
				if len(g.items) == 0 {
					b.detach()
				}
				break
			}
		}
	}
	return true
}

// If Stop loses the race, the callback owns Done and checks group identity.
func (b *batcher) detach() *group {
	g := b.pending
	b.pending = nil
	if g.stop() {
		b.wg.Done()
	}
	return g
}

func (b *batcher) dispatch() {
	g := b.detach()
	at := b.clock.now()
	b.active++
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		in := make([]request, len(g.items))
		for i, t := range g.items {
			in[i] = t.req
		}
		ctx, cancel := context.WithTimeout(context.Background(), b.cfg.timeout)
		start := b.clock.now()
		rows, err := b.fetch(ctx, in)
		elapsed := b.clock.now().Sub(start)
		cancel()
		byID := make(map[uint64]response, len(rows))
		for _, row := range rows {
			if _, ok := byID[row.id]; ok {
				row = response{id: row.id, err: duplicate}
			}
			byID[row.id] = row
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		b.active--
		for _, t := range g.items {
			id := t.req.id
			row, ok := byID[id]
			if err != nil {
				row = response{id: id, err: err}
			} else if !ok {
				row = response{id: id, err: missing}
			}
			t.resolve(result{row, g.items[0].req.id, len(in), at.Sub(t.admitted), elapsed})
		}
	}()
}

// Drain accepted work. No new group or timer can start after unlocking.
func (b *batcher) close() {
	b.mu.Lock()
	b.closing = true
	if b.pending != nil {
		b.dispatch()
	}
	b.mu.Unlock()
	b.wg.Wait()
}
