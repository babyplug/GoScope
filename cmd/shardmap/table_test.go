package main

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestCounts(t *testing.T) {
	for _, n := range []int{-4, 0, 3, 6, 63, keys + 1, 2 * keys} {
		if _, err := newTable(n); err == nil {
			t.Fatalf("accepted %d", n)
		}
	}
	for n := 1; n <= keys; n *= 2 {
		tab, err := newTable(n)
		if err != nil || len(tab) != n {
			t.Fatalf("shards=%d err=%v", n, err)
		}
		for i := range tab {
			if len(tab[i].values) != keys/n {
				t.Fatalf("unbalanced shard %d of %d", i, n)
			}
		}
	}
}

func TestTrace(t *testing.T) {
	for _, hot := range []bool{false, true} {
		ops := trace(4, hot)
		if len(ops) != 16*keys || !slices.Equal(ops, trace(4, hot)) {
			t.Fatal("trace changed")
		}
		for _, n := range counts {
			r := analyze(ops, n)
			if r.reads != 4*keys {
				t.Fatal("wrong mix")
			}
			for i, got := range r.load {
				want := len(ops) / n
				if hot {
					want /= 4
					if i == 0 {
						want += 3 * len(ops) / 4
					}
				}
				if got != want {
					t.Fatalf("hot=%t n=%d shard=%d got=%d want=%d", hot, n, i, got, want)
				}
			}
			for key, got := range r.values {
				want := 12
				if hot {
					want = 3
					if key == 0 {
						want += 9 * keys
					}
				}
				if got != want {
					t.Fatalf("key=%d got=%d want=%d", key, got, want)
				}
			}
		}
	}
}

func TestReplay(t *testing.T) {
	for _, hot := range []bool{false, true} {
		ops := trace(4, hot)
		for _, n := range counts {
			ref := analyze(ops, n)
			for _, workers := range []int{1, 7, 8} {
				tab, err := newTable(n)
				if err != nil {
					t.Fatal(err)
				}
				out := replay(tab, ops, workers)
				if err := ref.check(tab, out, len(ops)); err != nil {
					t.Fatal(hot, n, workers, err)
				}
			}
		}
	}
}

func TestReadsAndRemainder(t *testing.T) {
	tab, err := newTable(4)
	if err != nil {
		t.Fatal(err)
	}
	ops := []operation{{0, true}, {0, false}, {0, true}, {4, true}, {0, false}, {0, true}}
	if r := replay(tab, ops, 1)[0]; r != (result{reads: 4, writes: 2, sum: 3}) {
		t.Fatal(r)
	}
	if tab.read(4) != 0 || tab.read(0) != 2 {
		t.Fatal("cross-key update")
	}
	if out := replay(tab, ops[:1], 8); out[7].sum != 2 {
		t.Fatal(out)
	}
}

func TestHotKey(t *testing.T) {
	const workers, steps = 16, 256
	for _, n := range counts {
		tab, err := newTable(n)
		if err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				<-start
				prev := 0
				for range steps {
					tab.increment(0)
					v := tab.read(0)
					if v <= prev || v > workers*steps {
						t.Errorf("read %d after %d", v, prev)
						return
					}
					prev = v
				}
			}()
		}
		close(start)
		wg.Wait()
		if tab.read(0) != workers*steps {
			t.Fatal("lost increments")
		}
	}
}

func BenchmarkReplay(b *testing.B) {
	for _, hot := range []bool{false, true} {
		ops := trace(16, hot)
		for _, n := range counts {
			ref := analyze(ops, n)
			b.Run(fmt.Sprintf("hot=%t/shards=%d", hot, n), func(b *testing.B) {
				b.ReportAllocs()
				b.StopTimer()
				for i := 0; i < b.N; i++ {
					tab, err := newTable(n)
					if err != nil {
						b.Fatal(err)
					}
					b.StartTimer()
					out := replay(tab, ops, 8)
					b.StopTimer()
					if err := ref.check(tab, out, len(ops)); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(len(ops))*float64(b.N)/b.Elapsed().Seconds()/1e6, "Mops/s")
			})
		}
	}
}
