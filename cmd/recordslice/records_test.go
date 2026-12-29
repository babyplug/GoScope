package main

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func checkPasses[T record](t *testing.T, n int) {
	src := source[T](n)
	before := slices.Clone(src)
	v, a, c := values(src), individual(src), contiguous(src)
	for _, ps := range [][]*T{a, c} {
		seen := make(map[*T]bool, n)
		for i, p := range ps {
			if p == nil || seen[p] || p == &src[i] {
				t.Fatalf("unexpected pointer at %d", i)
			}
			seen[p] = true
		}
	}
	for pass := 0; pass < 4; pass++ {
		if pass > 0 {
			updateValues(v)
			updatePointers(a)
			updatePointers(c)
		}
		want := slices.Clone(before)
		var sum uint64
		for i := range want {
			if pass%2 == 1 && i%8 == 3 {
				want[i][1] = 0
			}
			sum += uint64(i+1) + want[i][1]
			if v[i] != want[i] || *a[i] != want[i] || *c[i] != want[i] {
				t.Fatalf("pass %d row %d mismatch", pass, i)
			}
		}
		if readValues(v) != sum || readPointers(a) != sum || readPointers(c) != sum {
			t.Fatalf("pass %d want sum %d", pass, sum)
		}
		if !slices.Equal(src, before) {
			t.Fatal("source mutated")
		}
	}
}

func TestPasses(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 8, 11, 12, 19, 129} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			checkPasses[[2]uint64](t, n)
			checkPasses[[32]uint64](t, n)
		})
	}
}

func TestFullDataset(t *testing.T) {
	if err := demo[[2]uint64](); err != nil {
		t.Fatal(err)
	}
	if err := demo[[32]uint64](); err != nil {
		t.Fatal(err)
	}
}

func TestCopies(t *testing.T) {
	src := source[[32]uint64](4)
	vs := values(src)
	copied := slices.Clone(vs)
	copied[0][31] = 999
	if vs[0][31] != 31 {
		t.Fatal("value clone shared payload")
	}
	// Assigning a slice only copies the descriptor, even for []T.
	alias := vs
	alias[0][31] = 888
	if vs[0][31] != 888 || src[0][31] != 31 {
		t.Fatal("wrong value ownership")
	}

	for _, ps := range [][]*[32]uint64{individual(src), contiguous(src)} {
		cloned := slices.Clone(ps)
		cloned[0][31] = 555
		if ps[0][31] != 555 || src[0][31] != 31 {
			t.Fatal("pointer clone should share only its pointee")
		}
		cloned[0] = ps[1]
		if ps[0] == ps[1] {
			t.Fatal("pointer slots unexpectedly shared")
		}
		// Deliberately share the selected row with an unselected index.
		ps[0] = ps[3]
		updatePointers(ps)
		if ps[0][1] != 0 || ps[3][1] != 0 || src[3][1] != 1 {
			t.Fatal("shared flag not visible at both indices")
		}
	}
}

func TestConcurrentOwners(t *testing.T) {
	src := source[[32]uint64](128)
	before := slices.Clone(src)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, a, c := values(src), individual(src), contiguous(src)
			for pass := 1; pass <= 5; pass++ {
				updateValues(v)
				updatePointers(a)
				updatePointers(c)
				if err := verify(before, v, nil, pass%2 == 1); err != nil {
					t.Error(err)
				}
				for _, ps := range [][]*[32]uint64{a, c} {
					if err := verify(before, nil, ps, pass%2 == 1); err != nil {
						t.Error(err)
					}
				}
			}
		}()
	}
	wg.Wait()
	if !slices.Equal(src, before) {
		t.Fatal("shared source changed")
	}
}
