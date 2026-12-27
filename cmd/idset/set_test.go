package main

import (
	"math"
	"math/bits"
	"slices"
	"sync"
	"testing"
)

func TestBoundaries(t *testing.T) {
	for _, tc := range []struct {
		span int
		ids  []int
	}{
		{1, nil}, {1, []int{0, 0}}, {64, []int{0, 63}}, {65, []int{63, 64, 64}},
		{130, []int{0, 1, 62, 63, 64, 65, 127, 128, 129, 0}},
	} {
		m, e1 := buildMap(tc.span, tc.ids)
		b, e2 := buildBits(tc.span, tc.ids)
		if e1 != nil || e2 != nil || len(b.words) != (tc.span+63)/64 {
			t.Fatal(tc, e1, e2)
		}
		for id := -1; id <= tc.span+64; id++ {
			want := slices.Contains(tc.ids, id)
			if m.has(id) != want || b.has(id) != want {
				t.Fatal(tc, id)
			}
		}
		count := 0
		for _, w := range b.words {
			count += bits.OnesCount64(w)
		}
		if count != len(m) {
			t.Fatal(count, len(m))
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, tc := range []struct {
		span int
		ids  []int
	}{
		{0, nil}, {-1, nil}, {maxSpan + 1, nil}, {math.MaxInt, nil}, {64, []int{-1}},
		{65, []int{0, 65}}, {1, []int{math.MaxInt}}, {1, make([]int, maxIDs+1)},
	} {
		m, e1 := buildMap(tc.span, tc.ids)
		b, e2 := buildBits(tc.span, tc.ids)
		if e1 == nil || e2 == nil || m != nil || b.words != nil {
			t.Fatal(tc.span, e1, e2)
		}
	}
	for _, span := range []int{0, members, 2*members + 1, math.MaxInt} {
		if _, _, err := dataset(span); err == nil {
			t.Fatal(span)
		}
	}
}

func TestDataset(t *testing.T) {
	for _, span := range spans {
		ids, q, err := dataset(span)
		if err != nil {
			t.Fatal(err)
		}
		orig, again, _ := dataset(span)
		m, e1 := buildMap(span, ids)
		b, e2 := buildBits(span, ids)
		if e1 != nil || e2 != nil || !slices.Equal(ids, orig) || !slices.Equal(q, again) || len(m) != members ||
			len(q) != 2*members || !b.has(0) || !b.has(span-1) {
			t.Fatal(span, e1, e2)
		}
		count := 0
		for _, word := range b.words {
			count += bits.OnesCount64(word)
		}
		if count != members {
			t.Fatal(span, count)
		}
		seen := make(map[int]bool)
		hits := 0
		for _, x := range q {
			if x.id < 0 || x.id >= span || seen[x.id] {
				t.Fatal(span, x)
			}
			seen[x.id] = true
			if x.want {
				hits++
			}
		}
		if hits != members {
			t.Fatal(hits)
		}
		if err := verify(m, b, q); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentReads(t *testing.T) {
	ids, q, err := dataset(maxSpan)
	if err != nil {
		t.Fatal(err)
	}
	m, e1 := buildMap(maxSpan, ids)
	b, e2 := buildBits(maxSpan, ids)
	if e1 != nil || e2 != nil {
		t.Fatal(e1, e2)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := verify(m, b, q); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}
