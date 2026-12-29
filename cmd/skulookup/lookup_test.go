package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestBoundaries(t *testing.T) {
	for _, tc := range []struct {
		rows []record
		q    []query
	}{
		{nil, []query{{"X", 0, false}}},
		{[]record{{"B", 0}}, []query{{"A", 0, false}, {"B", 0, true}, {"C", 0, false}}},
		{[]record{{"C", 30}, {"E", 50}, {"A", 10}}, []query{
			{"", 0, false}, {"A", 10, true}, {"B", 0, false}, {"C", 30, true}, {"E", 50, true}, {"Z", 0, false}, {"A", 10, true},
		}},
	} {
		original := slices.Clone(tc.rows)
		for _, m := range methods {
			if err := verify(m, m.build(tc.rows), tc.q); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(original, tc.rows) {
				t.Fatalf("%s mutated input", m.name)
			}
		}
	}
}

func TestTraces(t *testing.T) {
	for _, n := range sizes {
		rows := catalog(n)
		if !slices.Equal(rows, catalog(n)) {
			t.Fatal("unstable catalog")
		}
		seen := make(map[string]bool)
		for _, r := range rows {
			if seen[r.sku] {
				t.Fatal("duplicate", r.sku)
			}
			seen[r.sku] = true
		}
		for _, hit := range ratios {
			q := queries(n, hit)
			if !slices.Equal(q, queries(n, hit)) {
				t.Fatal("unstable queries")
			}
			hits := 0
			for _, v := range q {
				if seen[v.sku] {
					hits++
				}
			}
			if hits*100 != hit*queryCount {
				t.Fatal(n, hit, hits)
			}
			for _, m := range methods {
				if err := verify(m, m.build(rows), q); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestConcurrentShuffles(t *testing.T) {
	rows := catalog(128)
	q := queries(len(rows), 50)
	for _, m := range methods {
		x := m.build(rows)
		var wg sync.WaitGroup
		for seed := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				order := slices.Clone(q[:256])
				r := rand.New(rand.NewSource(int64(seed)))
				r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
				if err := verify(m, x, order); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
	}
}

func TestCrossover(t *testing.T) {
	build := samples{12, 9, 11, 10, 8}
	linear := samples{6, 8, 7, 5, 9}
	for _, tc := range []struct {
		candidate samples
		want      string
	}{
		{samples{4, 2, 3, 1, 4}, "3"},
		{samples{10, 12, 11, 10, 11}, "none"},
		{samples{1, 2, 3, 4, 5}, "noisy"},
		{linear, "noisy"},
	} {
		if got := crossover(build, linear, tc.candidate); got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
}

func BenchmarkBuild(b *testing.B) {
	for _, n := range sizes {
		rows := catalog(n)
		for _, m := range methods {
			b.Run(fmt.Sprintf("n=%d/%s", n, m.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					runtime.KeepAlive(m.build(rows))
				}
			})
		}
	}
}

func BenchmarkQuery(b *testing.B) {
	for _, n := range sizes {
		rows := catalog(n)
		for _, hit := range ratios {
			q := queries(n, hit)
			for _, m := range methods {
				x := m.build(rows)
				b.Run(fmt.Sprintf("n=%d/hit=%d/%s", n, hit, m.name), func(b *testing.B) {
					if err := verify(m, x, q); err != nil {
						b.Fatal(err)
					}
					b.ReportAllocs()
					b.ResetTimer()
					sum := 0
					for i := 0; i < b.N; i++ {
						if price, ok := m.find(x, q[i%len(q)].sku); ok {
							sum += price + 1
						}
					}
					runtime.KeepAlive(sum)
				})
			}
		}
	}
}
