package main

import (
	"fmt"
	"sync"
)

const keys = 4096

type shard struct {
	mu     sync.Mutex
	values map[int]int
}

type table []shard

// Fold high bits into the low bits, then mask. For our 12-bit keys,
// the upper six bits are unchanged and XOR permutes the lower six.
func index(key, count int) int {
	return (key ^ (key >> 6)) & (count - 1)
}

func newTable(count int) (table, error) {
	if count < 1 || count > keys || count&(count-1) != 0 {
		return nil, fmt.Errorf("shards must be a power of two in [1,%d]", keys)
	}
	t := make(table, count)
	for i := range t {
		t[i].values = make(map[int]int, keys/count)
	}
	for k := range keys {
		t[index(k, count)].values[k] = 0
	}
	return t, nil
}

func (t table) increment(key int) {
	s := &t[index(key, len(t))]
	s.mu.Lock()
	s.values[key]++
	s.mu.Unlock()
}

func (t table) read(key int) int {
	s := &t[index(key, len(t))]
	s.mu.Lock()
	v := s.values[key]
	s.mu.Unlock()
	return v
}
