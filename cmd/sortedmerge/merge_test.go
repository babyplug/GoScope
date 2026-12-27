package main

import (
	"math"
	"math/rand"
	"slices"
	"sync"
	"testing"
)

func check(t *testing.T, a, b, want []product) {
	t.Helper()
	beforeA, beforeB := slices.Clone(a), slices.Clone(b)
	in, err := validate(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if got := reference(a, b); !slices.Equal(got, want) {
		t.Fatalf("reference got %v want %v", got, want)
	}
	for _, m := range methods {
		got := m.merge(in)
		if !slices.Equal(got, want) {
			t.Fatalf("%s got %v want %v for A=%v B=%v", m.name, got, want, a, b)
		}
		for i := 1; i < len(got); i++ {
			if got[i-1].SKU >= got[i].SKU {
				t.Fatal("not strictly increasing", got)
			}
		}
		for i := range got {
			got[i].PriceCents++
		}
		if !slices.Equal(a, beforeA) || !slices.Equal(b, beforeB) {
			t.Fatalf("%s mutated or exposed input", m.name)
		}
	}
}

func TestWinners(t *testing.T) {
	for _, tc := range []struct {
		name       string
		a, b, want []product
	}{
		{"empty", nil, []product{}, nil},
		{"only A", []product{{1, 3, 10}, {1, 3, 12}, {1, 2, 15}}, nil, []product{{1, 3, 12}}},
		{"only B", nil, []product{{0, 0, 0}, {2, 1, 5}, {2, 2, 6}, {2, 2, 3}}, []product{{0, 0, 0}, {2, 2, 3}}},
		{"interleaved", []product{{1, 2, 10}, {4, 1, 15}}, []product{{0, 1, 5}, {3, 2, 8}}, []product{{0, 1, 5}, {1, 2, 10}, {3, 2, 8}, {4, 1, 15}}},
		{"same keys", []product{{1, 3, 5}, {2, 1, 10}, {3, 1, 20}}, []product{{1, 2, 9}, {2, 3, 7}, {3, 1, 1}}, []product{{1, 3, 5}, {2, 3, 7}, {3, 1, 1}}},
		{"duplicate runs and tail", []product{{1, 4, 10}, {1, 4, 11}, {1, 2, 12}, {2, 3, 21}},
			[]product{{1, 4, 9}, {1, 4, 8}, {1, 1, 7}, {3, 7, 31}, {3, 5, 30}},
			[]product{{1, 4, 8}, {2, 3, 21}, {3, 7, 31}}},
		{"extremes", []product{{math.MinInt, math.MinInt, 1}, {math.MaxInt, 0, 3}}, []product{{math.MinInt, math.MaxInt, 4}}, []product{{math.MinInt, math.MaxInt, 4}, {math.MaxInt, 0, 3}}},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.a, tc.b, tc.want) })
	}
}

func TestUnsorted(t *testing.T) {
	bad := []product{{1, 2, 0}, {2, 1, 0}, {2, 3, 0}, {1, 4, 0}}
	before := slices.Clone(bad)
	for _, pair := range []inputs{{bad, nil}, {nil, bad}, {bad, bad}} {
		if in, err := validate(pair.a, pair.b); err == nil || in.a != nil || in.b != nil {
			t.Fatal("accepted unsorted input")
		}
		if !slices.Equal(before, bad) {
			t.Fatal("reordered input")
		}
	}
}

func TestSeeded(t *testing.T) {
	for _, seed := range []int64{0, 45, 2026} {
		rng := rand.New(rand.NewSource(seed))
		for range 40 {
			var a, b, want []product
			// Construct expected winners locally for each key with no sorting.
			for sku := 0; sku < 20; sku++ {
				var candidates []product
				for _, dst := range []*[]product{&a, &b} {
					for range rng.Intn(5) {
						p := product{sku, rng.Intn(3), rng.Intn(10000)}
						*dst = append(*dst, p)
						candidates = append(candidates, p)
					}
				}
				// Search backwards for the last occurrence of the highest version.
				for version := 2; version >= 0; version-- {
					i := len(candidates) - 1
					for i >= 0 && candidates[i].Version != version {
						i--
					}
					if i >= 0 {
						want = append(want, candidates[i])
						break
					}
				}
			}
			check(t, a, b, want)
		}
	}
}

func TestSharedInputs(t *testing.T) {
	in, want, err := checked(64, 50)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		for _, m := range methods {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got := m.merge(in)
				if !slices.Equal(got, want) {
					t.Error(m.name, "mismatch")
					return
				}
				clear(got)
			}()
		}
	}
	wg.Wait()
}
