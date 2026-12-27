package main

import "slices"

// Word 0 is the ID, word 1 is a flag. Further words are cold payload.
// Fixed arrays keep element copies independent, with no nested references.
type record interface {
	[2]uint64 | [32]uint64
}

const (
	count  = 8192
	first  = 3
	stride = 8
)

func source[T record](n int) []T {
	rows := make([]T, n)
	for i := range rows {
		rows[i][0] = uint64(i + 1)
		rows[i][1] = uint64(i % 2)
		for j := 2; j < len(rows[i]); j++ {
			rows[i][j] = uint64(i*32 + j)
		}
	}
	return rows
}

func values[T record](src []T) []T {
	return slices.Clone(src)
}

func individual[T record](src []T) []*T {
	dst := make([]*T, len(src))
	for i := range src {
		dst[i] = new(T)
		*dst[i] = src[i]
	}
	return dst
}

func contiguous[T record](src []T) []*T {
	rows := slices.Clone(src)
	dst := make([]*T, len(rows))
	for i := range rows {
		dst[i] = &rows[i]
	}
	return dst
}

func readValues[T record](rows []T) uint64 {
	var sum uint64
	for i := range rows {
		sum += rows[i][0] + rows[i][1]
	}
	return sum
}

func readPointers[T record](rows []*T) uint64 {
	var sum uint64
	for _, p := range rows {
		sum += (*p)[0] + (*p)[1]
	}
	return sum
}

// XOR touches the same entries each pass. Two passes restore the input.
func updateValues[T record](rows []T) {
	for i := first; i < len(rows); i += stride {
		rows[i][1] ^= 1
	}
}

func updatePointers[T record](rows []*T) {
	for i := first; i < len(rows); i += stride {
		(*rows[i])[1] ^= 1
	}
}
