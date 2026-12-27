package main

import "fmt"

const (
	maxSpan = 1 << 23 // at most 1 MiB of words
	maxIDs  = 1 << 16
)

// Check bounds before rounding the span or allocating either index.
// Duplicates are allowed and inserting a member twice is idempotent.
func validate(span int, ids []int) error {
	if span < 1 || span > maxSpan || len(ids) > maxIDs {
		return fmt.Errorf("invalid span %d or input length %d", span, len(ids))
	}
	for _, id := range ids {
		if id < 0 || id >= span {
			return fmt.Errorf("ID %d outside [0,%d)", id, span)
		}
	}
	return nil
}

type mapSet map[int]struct{}

func buildMap(span int, ids []int) (mapSet, error) {
	if err := validate(span, ids); err != nil {
		return nil, err
	}
	m := make(mapSet, len(ids))
	for _, id := range ids {
		m[id] = struct{}{}
	}
	return m, nil
}

func (m mapSet) has(id int) bool {
	_, ok := m[id]
	return ok
}

type bitSet struct {
	span  int
	words []uint64
}

func buildBits(span int, ids []int) (bitSet, error) {
	if err := validate(span, ids); err != nil {
		return bitSet{}, err
	}
	b := bitSet{span, make([]uint64, (span+63)/64)}
	for _, id := range ids {
		b.words[id/64] |= uint64(1) << uint(id%64)
	}
	return b, nil
}

func (b bitSet) has(id int) bool {
	return id >= 0 && id < b.span && b.words[id/64]&(uint64(1)<<uint(id%64)) != 0
}
