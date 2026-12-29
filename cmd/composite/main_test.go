package main

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestDistinctPairs(t *testing.T) {
	ids := []int64{math.MinInt64, -23, -12, -1, 0, 1, 3, 12, 23, math.MaxInt64}
	seen := make(map[string]pair)
	for _, store := range ids {
		for _, sku := range ids {
			s := encode(store, sku)
			if old, ok := seen[s]; ok {
				t.Fatalf("%+v and (%d,%d) both encode as %q", old, store, sku, s)
			}
			a, b, ok := strings.Cut(s, ":")
			x, e1 := strconv.ParseInt(a, 10, 64)
			y, e2 := strconv.ParseInt(b, 10, 64)
			if !ok || e1 != nil || e2 != nil || x != store || y != sku {
				t.Fatalf("bad round trip: %q", s)
			}
			seen[s] = pair{store, sku}
		}
	}
}

func TestLookup(t *testing.T) {
	c, _ := dataset()
	cases := []query{
		request(pair{0, 0}, 0, true),
		request(pair{1, 23}, 1, true),
		request(pair{12, 3}, 2, true),
		request(pair{23, 1}, 3, true),
		request(pair{-1, 23}, 4, true),
		request(pair{1, -23}, 5, true),
		request(pair{math.MinInt64, math.MaxInt64}, 6, true),
		request(pair{math.MaxInt64, math.MinInt64}, 7, true),
		request(pair{0, 1}, 0, false),
		request(pair{math.MinInt64, math.MinInt64}, 0, false),
	}
	if err := verify(c, cases); err != nil {
		t.Fatal(err)
	}
	for _, m := range methods {
		if v, ok := m.find(catalog{}, &cases[0]); ok || v != 0 {
			t.Fatal(m.name, v, ok)
		}
	}
}

func TestTrace(t *testing.T) {
	c, q := dataset()
	_, again := dataset()
	if !slices.Equal(q, again) || len(q) != 2*records {
		t.Fatal("trace mismatch")
	}
	seen := make(map[pair]bool)
	hits := 0
	for _, x := range q {
		if seen[x.key] || x.key != (pair{x.store, x.sku}) {
			t.Fatal(x)
		}
		seen[x.key] = true
		if x.found {
			hits++
		}
	}
	if hits != records {
		t.Fatal(hits)
	}
	if err := verify(c, q); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentReads(t *testing.T) {
	c, q := dataset()
	var wg sync.WaitGroup
	for seed := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub := slices.Clone(q[seed*512 : (seed+1)*512])
			rng := rand.New(rand.NewSource(int64(seed)))
			rng.Shuffle(len(sub), func(i, j int) { sub[i], sub[j] = sub[j], sub[i] })
			if err := verify(c, sub); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

// Five trials, alternating forward and reverse order. Use a multiple of
// 8192 iterations so every variant sees the full trace equally often.
func BenchmarkLookup(b *testing.B) {
	c, q := dataset()
	if err := verify(c, q); err != nil {
		b.Fatal(err)
	}
	for trial := range 5 {
		for j := range methods {
			i := j
			if trial%2 == 1 {
				i = len(methods) - 1 - j
			}
			m := methods[i]
			b.Run(fmt.Sprintf("trial=%d/%s", trial+1, m.name), func(b *testing.B) {
				b.ReportAllocs()
				sum := 0
				b.ResetTimer()
				for n := 0; n < b.N; n++ {
					v, ok := m.find(c, &q[n%len(q)])
					if ok {
						sum += v + 1
					}
				}
				runtime.KeepAlive(sum)
			})
		}
	}
}
