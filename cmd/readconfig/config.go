package main

import (
	"sync"
	"sync/atomic"
)

// All fields have value semantics, including the per-tier limits.
type config struct {
	version uint64
	burst   uint64
	limits  [4]uint64
}

func policy(v uint64) config {
	base := 100 + v
	return config{v, 8 * base, [4]uint64{base, 2 * base, 3 * base, 4 * base}}
}

func (c config) valid() bool {
	if c.version == 0 || c.burst != 8*(100+c.version) {
		return false
	}
	for i, limit := range c.limits {
		if limit != uint64(i+1)*(100+c.version) {
			return false
		}
	}
	return true
}

// One writer publishes increasing, complete versions, starting before any
// request. A request takes exactly one snapshot and owns its copy.
type store interface {
	snapshot() config
	publish(config)
}

type locked struct {
	mu      sync.RWMutex
	current config
}

func (s *locked) snapshot() config {
	s.mu.RLock()
	c := s.current
	s.mu.RUnlock()
	return c
}

func (s *locked) publish(c config) {
	s.mu.Lock()
	s.current = c
	s.mu.Unlock()
}

type atomicStore struct {
	current atomic.Pointer[config]
}

func (s *atomicStore) snapshot() config {
	return *s.current.Load()
}

func (s *atomicStore) publish(c config) {
	// c is a fresh copy. No one modifies it after publication.
	s.current.Store(&c)
}

var methods = []struct {
	name     string
	newStore func() store
}{
	{"rwmutex", func() store { return &locked{} }},
	{"atomic", func() store { return &atomicStore{} }},
}
