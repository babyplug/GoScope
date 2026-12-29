package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

type store struct {
	ID     int
	Meters int
}

// A catalog owns its validated records. Queries only read them.
type catalog struct{ rows []store }

func newCatalog(rows []store) (catalog, error) {
	seen := make(map[int]struct{}, len(rows))
	for _, s := range rows {
		if s.Meters < 0 {
			return catalog{}, fmt.Errorf("negative distance for store %d", s.ID)
		}
		if _, ok := seen[s.ID]; ok {
			return catalog{}, fmt.Errorf("duplicate store ID %d", s.ID)
		}
		seen[s.ID] = struct{}{}
	}
	return catalog{slices.Clone(rows)}, nil
}

func compare(a, b store) int {
	if d := cmp.Compare(a.Meters, b.Meters); d != 0 {
		return d
	}
	return cmp.Compare(a.ID, b.ID)
}

var errK = errors.New("negative k")

func (c catalog) fullSort(k int) ([]store, error) {
	if k < 0 {
		return nil, errK
	}
	k = min(k, len(c.rows))
	if k == 0 {
		return nil, nil
	}
	all := slices.Clone(c.rows)
	slices.SortFunc(all, compare)
	// Give the caller just k records without retaining the entire sorted array.
	return slices.Clone(all[:k]), nil
}

// siftDown restores a max heap when both child subtrees already satisfy
// heap order. The worst candidate (farthest, then largest ID) rises.
func siftDown(h []store, i int) {
	for i < len(h)/2 {
		child := 2*i + 1
		if child+1 < len(h) && compare(h[child+1], h[child]) > 0 {
			child++
		}
		if compare(h[i], h[child]) >= 0 {
			return
		}
		h[i], h[child] = h[child], h[i]
		i = child
	}
}

func (c catalog) boundedHeap(k int) ([]store, error) {
	if k < 0 {
		return nil, errK
	}
	k = min(k, len(c.rows))
	if k == 0 {
		return nil, nil
	}
	h := slices.Clone(c.rows[:k])
	for i := k/2 - 1; i >= 0; i-- {
		siftDown(h, i)
	}
	for _, s := range c.rows[k:] {
		if compare(s, h[0]) < 0 {
			h[0] = s
			siftDown(h, 0)
		}
	}
	// Heap order alone is not the requested nearest-first order.
	slices.SortFunc(h, compare)
	return h, nil
}
