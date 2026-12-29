package main

import (
	"runtime"
	"sync"
	"testing"
)

func TestValidate(t *testing.T) {
	c := policy(7)
	if !c.valid() || policy(0).valid() {
		t.Fatal("invalid version check")
	}
	next := policy(8)
	for i := range c.limits {
		mixed := c
		mixed.limits[i] = next.limits[i]
		if mixed.valid() {
			t.Fatalf("accepted mixed tier %d", i)
		}
	}
	mixed := c
	mixed.burst = next.burst
	if mixed.valid() {
		t.Fatal("accepted mixed burst")
	}
	c.version = next.version
	if c.valid() {
		t.Fatal("accepted mixed version")
	}
}

func TestSnapshotAcrossSwap(t *testing.T) {
	for _, m := range methods {
		t.Run(m.name, func(t *testing.T) {
			s := m.newStore()
			input := policy(1)
			s.publish(input)
			input.limits[0]++
			copyOut := s.snapshot()
			copyOut.limits[1]++
			if s.snapshot() != policy(1) {
				t.Fatal("mutable alias")
			}

			const readers = 8
			var captured sync.WaitGroup
			captured.Add(readers)
			release := make(chan struct{})
			results := make(chan [2]config, readers)
			for range readers {
				go func() {
					held := s.snapshot()
					version := held.version
					captured.Done()
					<-release
					// Finish the same request after the swap, then start another.
					results <- [2]config{{version, held.burst, held.limits}, s.snapshot()}
				}()
			}
			captured.Wait()
			s.publish(policy(2))
			close(release)
			for range readers {
				if pair := <-results; pair != [2]config{policy(1), policy(2)} {
					t.Errorf("held and fresh snapshots = %v", pair)
				}
			}
		})
	}
}

func TestConcurrentVersions(t *testing.T) {
	for _, m := range methods {
		t.Run(m.name, func(t *testing.T) {
			s := m.newStore()
			s.publish(policy(1))
			const readers, updates, n = 12, 512, 2048
			start := make(chan struct{})
			reports := make(chan report, readers)
			var ready sync.WaitGroup
			ready.Add(readers)
			for range readers {
				go func() {
					ready.Done()
					<-start
					reports <- readBatch(s, n, 1, updates+1)
				}()
			}
			ready.Wait()
			close(start)
			for i := range updates {
				s.publish(policy(uint64(i + 2)))
				if i%16 == 0 {
					runtime.Gosched()
				}
			}
			for range readers {
				if r := <-reports; r.bad != 0 || r.count != n {
					t.Errorf("read report %+v", r)
				}
			}
			if s.snapshot() != policy(updates+1) {
				t.Fatal("wrong final version")
			}
		})
	}
}

var sink config

func BenchmarkConfig(b *testing.B) {
	for _, m := range methods {
		b.Run(m.name+"/read", func(b *testing.B) {
			s := m.newStore()
			s.publish(policy(1))
			b.ReportAllocs()
			b.ResetTimer()
			var c config
			for i := 0; i < b.N; i++ {
				c = s.snapshot()
			}
			b.StopTimer()
			sink = c
			if c != policy(1) {
				b.Fatal(c)
			}
		})
		b.Run(m.name+"/write", func(b *testing.B) {
			s := m.newStore()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.publish(policy(uint64(i + 1)))
			}
			b.StopTimer()
			if s.snapshot() != policy(uint64(b.N)) {
				b.Fatal("wrong final version")
			}
		})
	}
}
