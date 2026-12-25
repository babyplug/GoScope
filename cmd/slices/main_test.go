package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestBuild(t *testing.T) {
	for _, n := range []int{0, 1, 16, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			want := make([]int, n)
			for i := range want {
				want[i] = i
			}
			for _, pre := range []bool{false, true} {
				var trace []step
				got := build(n, pre, &trace)
				if !slices.Equal(got, want) || !slices.Equal(build(n, pre, nil), want) {
					t.Fatalf("preallocate=%t: unexpected sequence", pre)
				}
				initial := 0
				if pre {
					initial = n
				}
				if len(trace) != n+1 || trace[0] != (step{0, initial}) || trace[n] != (step{n, cap(got)}) {
					t.Fatalf("preallocate=%t: invalid trace endpoints or length", pre)
				}
				for i, s := range trace {
					if s.length != i || s.capacity < i || (pre && s.capacity != n) {
						t.Fatalf("preallocate=%t: step %d: %+v", pre, i, s)
					}
					if i > 0 {
						prev := trace[i-1]
						if (s.capacity != prev.capacity) != (prev.length == prev.capacity) {
							t.Fatalf("unexpected capacity change at %d: %+v -> %+v", i, prev, s)
						}
					}
				}
			}
		})
	}
}

// Retain each completed slice so its construction is observable.
var sink []int

func BenchmarkAppend(b *testing.B) {
	for _, n := range []int{0, 16, 1024} {
		for _, method := range []struct {
			name string
			pre  bool
		}{{"nil", false}, {"make", true}} {
			b.Run(fmt.Sprintf("%s/n=%d", method.name, n), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					sink = build(n, method.pre, nil)
				}
			})
		}
	}
}
