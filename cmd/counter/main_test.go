package main

import (
	"fmt"
	"runtime"
	"testing"
)

func TestCounts(t *testing.T) {
	original := runtime.GOMAXPROCS(0)
	for _, procs := range []int{1, 2, 4} {
		t.Run(fmt.Sprintf("P%d", procs), func(t *testing.T) {
			previous := runtime.GOMAXPROCS(procs)
			defer runtime.GOMAXPROCS(previous)
			for _, n := range []int{0, 1, workers - 1, workers, workers + 1, queueSize + 1, batch, batch + 3} {
				for _, method := range methods {
					got, err := run(method, n)
					if err != nil || got != int64(n) {
						t.Fatalf("%s n=%d: got %d err=%v", method, n, got, err)
					}
				}
			}
		})
		if runtime.GOMAXPROCS(0) != original {
			t.Fatal("GOMAXPROCS was not restored")
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, method := range methods {
		if _, err := run(method, -1); err == nil {
			t.Errorf("%s accepted negative count", method)
		}
	}
	if _, err := run("unknown", 0); err == nil {
		t.Error("accepted unknown method")
	}
}

func BenchmarkCounter(b *testing.B) {
	for _, procs := range []int{1, 2, 4} {
		for _, method := range methods {
			b.Run(fmt.Sprintf("P%d/%s", procs, method), func(b *testing.B) {
				previous := runtime.GOMAXPROCS(procs)
				defer runtime.GOMAXPROCS(previous)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					got, err := run(method, batch)
					if err != nil || got != batch {
						b.Fatalf("got %d err=%v", got, err)
					}
				}
				b.StopTimer()
				b.ReportMetric(float64(b.N)*batch/b.Elapsed().Seconds(), "inc/s")
			})
		}
	}
}
