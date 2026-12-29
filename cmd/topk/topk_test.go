package main

import (
	"errors"
	"math"
	"slices"
	"sync"
	"testing"
)

func check(t *testing.T, rows []store, k int, want []store) {
	t.Helper()
	original := slices.Clone(rows)
	c, err := newCatalog(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rows, original) {
		t.Fatal("setup mutated input")
	}
	if len(rows) > 0 {
		rows[0].Meters = -1
	} // catalog must own a copy
	for _, method := range []struct {
		name  string
		query func(int) ([]store, error)
	}{{"sort", c.fullSort}, {"heap", c.boundedHeap}} {
		got, err := method.query(k)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s n=%d k=%d got %v, %v want %v", method.name, len(rows), k, got, err, want)
		}
		if len(got) > 0 {
			got[0].Meters = -1
		}
		if !slices.Equal(c.rows, original) {
			t.Fatalf("%s mutated or exposed catalog", method.name)
		}
	}
}

func TestNearest(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []store
		k    int
		want []store
	}{
		{"empty", nil, 10, nil},
		{"zero", []store{{1, 2}}, 0, nil},
		{"one", []store{{1, 0}}, 1, []store{{1, 0}}},
		{"oversized", []store{{2, 5}, {3, 0}}, math.MaxInt, []store{{3, 0}, {2, 5}}},
		{"sorted", []store{{3, 1}, {2, 2}, {1, 3}}, 2, []store{{3, 1}, {2, 2}}},
		{"reverse", []store{{3, 9}, {2, 5}, {1, 4}, {9, 3}, {7, 0}}, 3, []store{{7, 0}, {9, 3}, {1, 4}}},
		{"equal", []store{{9, 4}, {2, 4}, {7, 4}, {1, 4}}, 2, []store{{1, 4}, {2, 4}}},
		{"cutoff", []store{{1, 5}, {8, 2}, {9, 2}, {7, 2}, {6, 1}}, 3, []store{{6, 1}, {7, 2}, {8, 2}}},
		{"extremes", []store{{math.MaxInt, 0}, {0, math.MaxInt}, {math.MinInt, 0}}, 1, []store{{math.MinInt, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.rows, tc.k, tc.want) })
	}
}

func TestInvalid(t *testing.T) {
	for _, rows := range [][]store{{{1, -1}}, {{1, 3}, {1, 3}}, {{1, 0}, {1, 9}}} {
		if c, err := newCatalog(rows); err == nil || c.rows != nil {
			t.Fatal(rows, c, err)
		}
	}
	for _, c := range []catalog{{}, {rows: []store{{2, 5}}}} {
		for _, query := range []func(int) ([]store, error){c.fullSort, c.boundedHeap} {
			if got, err := query(-1); !errors.Is(err, errK) || got != nil {
				t.Fatal(got, err)
			}
		}
	}
}

// Rank by counting better stores, independent of compare, sorting and heap code.
func ranked(rows []store) []store {
	out := make([]store, len(rows))
	for _, s := range rows {
		rank := 0
		for _, other := range rows {
			if other.Meters < s.Meters || (other.Meters == s.Meters && other.ID < s.ID) {
				rank++
			}
		}
		out[rank] = s
	}
	return out
}

func TestSeeded(t *testing.T) {
	for _, seed := range []int64{1, 41, 2026} {
		for _, n := range []int{0, 1, 2, 9, 10, 11, 32, 137, 513} {
			rows := generate(n, seed)
			if !slices.Equal(rows, generate(n, seed)) {
				t.Fatal("nondeterministic input")
			}
			for i := range rows {
				rows[i].Meters %= 7
			}
			want := ranked(rows)
			for _, k := range []int{0, 1, 2, 10, n / 2, n, n + 1} {
				check(t, slices.Clone(rows), k, want[:min(n, k)])
			}
		}
	}
}

func TestConcurrentQueries(t *testing.T) {
	c, err := newCatalog(generate(211, 41))
	if err != nil {
		t.Fatal(err)
	}
	want := ranked(c.rows)[:closest]
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, query := range []func(int) ([]store, error){c.fullSort, c.boundedHeap} {
				got, err := query(closest)
				if err != nil || !slices.Equal(got, want) {
					t.Error(got, err)
					return
				}
				got[0].Meters = -1
			}
		}()
	}
	wg.Wait()
}
