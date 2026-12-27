package main

import (
	"bytes"
	"sync"
)

const (
	small  = 1 << 10
	large  = 1 << 20
	limit  = 64 << 10
	fresh  = "fresh"
	all    = "pool-all"
	capped = "pool-capped"
)

var policies = []string{fresh, all, capped}

// A recycler is shared by pointer. Each borrowed buffer has one owner.
type recycler struct {
	policy string
	idle   sync.Pool
}

// Only the sequential CLI supplies an audit. Benchmarks and concurrent users
// pass nil and never update counters.
type audit struct {
	created, reused, oversizedForSmall, discarded int
}

func writeCopy(b *bytes.Buffer, payload []byte) []byte {
	b.Reset()
	b.Write(payload)
	// Bytes aliases the backing array. The caller needs independent storage.
	return bytes.Clone(b.Bytes())
}

func (r *recycler) release(b *bytes.Buffer) bool {
	if r.policy == capped && b.Cap() > limit {
		return false
	}
	b.Reset()
	r.idle.Put(b)
	return true
}

func (r *recycler) process(payload []byte, a *audit) []byte {
	if r.policy == fresh {
		if a != nil {
			a.created++
		}
		var b bytes.Buffer
		return writeCopy(&b, payload)
	}
	// New is unset, so a non-nil Get is an observed reuse.
	b, _ := r.idle.Get().(*bytes.Buffer)
	if b == nil {
		b = new(bytes.Buffer)
		if a != nil {
			a.created++
		}
	} else if a != nil {
		a.reused++
		if len(payload) == small && b.Cap() > limit {
			a.oversizedForSmall++
		}
	}
	out := writeCopy(b, payload)
	if !r.release(b) && a != nil {
		a.discarded++
	}
	// Do not access b after Put, even just to inspect its capacity.
	return out
}
