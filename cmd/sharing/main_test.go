package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"unsafe"
)

func TestCounts(t *testing.T) {
	for _, p := range []int{1, 2, 4} {
		t.Run(fmt.Sprintf("P%d", p), func(t *testing.T) {
			previous := runtime.GOMAXPROCS(p)
			defer runtime.GOMAXPROCS(previous)
			for _, w := range []int{1, 8} {
				for _, n := range []int{0, 3, 10_003, 1_000_000} {
					for _, layout := range layouts {
						b := prepare(layout, w, n)
						b.run()
						if err := b.check(n); err != nil {
							t.Fatalf("%s workers=%d n=%d: %v", layout, w, n, err)
						}
						slots, stride := w, unsafe.Sizeof(atomic.Int64{})
						if layout == "shared" {
							slots, stride = 1, 0
						}
						if layout == "padded" {
							stride = 128
						}
						if len(b.slots) != slots || b.stride != stride || b.bytes != max(stride, unsafe.Sizeof(atomic.Int64{}))*uintptr(slots) {
							t.Fatalf("%s: slots=%d stride=%d bytes=%d", layout, len(b.slots), b.stride, b.bytes)
						}
						for i, slot := range b.slots {
							// Independent oracle: count indices i, i+slots, ... below n.
							want := (n + slots - 1 - i) / slots
							if got := slot.Load(); got != int64(want) {
								t.Fatalf("%s n=%d slot %d: got %d, want %d", layout, n, i, got, want)
							}
						}
					}
				}
			}
		})
	}
}

func TestDemoRestoresProcs(t *testing.T) {
	old := runtime.GOMAXPROCS(2)
	defer runtime.GOMAXPROCS(old)
	if err := demo(8, 1, 3); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][3]int{{0, 1, 3}, {8, 3, 3}, {1, 1, -1}, {1, 2, batchSize + 1}} {
		if err := demo(args[0], args[1], args[2]); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if got := runtime.GOMAXPROCS(0); got != 2 {
		t.Fatalf("GOMAXPROCS=%d, want 2", got)
	}
}

func BenchmarkSharing(b *testing.B) {
	for _, p := range []int{1, 2, 4} {
		for _, w := range []int{1, 8} {
			for _, layout := range layouts {
				b.Run(fmt.Sprintf("P%d/W%d/%s", p, w, layout), func(b *testing.B) {
					previous := runtime.GOMAXPROCS(p)
					defer runtime.GOMAXPROCS(previous)
					b.StopTimer()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						trial := prepare(layout, w, batchSize)
						b.StartTimer()
						trial.run()
						b.StopTimer()
						if err := trial.check(batchSize); err != nil {
							b.Fatal(err)
						}
					}
					b.ReportMetric(float64(b.N)*batchSize/b.Elapsed().Seconds(), "inc/s")
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N), "ns/batch")
				})
			}
		}
	}
}
