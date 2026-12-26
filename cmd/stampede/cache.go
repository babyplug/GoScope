package main

import (
	"context"
	"sync"
)

type flight struct {
	done  chan struct{}
	value int
	err   error
}

func (f *flight) wait(ctx context.Context) (int, error) {
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-f.done:
		return f.value, f.err
	}
}

type cache struct {
	mu       sync.Mutex
	entries  map[int]*flight
	shared   bool
	load     func(context.Context, int) (int, error)
	lifetime context.Context
	workers  sync.WaitGroup
}

// A completed successful flight is also the cached value. Only shared
// mode publishes an unfinished flight. The lab owns the loader lifetime.
func (c *cache) begin(key int) *flight {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.entries[key]; f != nil {
		return f
	}
	f := &flight{done: make(chan struct{})}
	if c.shared {
		c.entries[key] = f
	}
	c.workers.Add(1)
	go func() {
		defer c.workers.Done()
		f.value, f.err = c.load(c.lifetime, key)
		c.mu.Lock()
		defer c.mu.Unlock()
		if f.err == nil {
			c.entries[key] = f
		} else if c.entries[key] == f {
			delete(c.entries, key)
		}
		close(f.done)
	}()
	return f
}
