package main

import (
	"fmt"
	"runtime"
	"testing"
)

// Alternate which representation goes first. Each sub-benchmark has the
// same input as its counterpart and the same fixed iteration count.
func trials(b *testing.B, build bool) {
	for _, span := range spans {
		ids, q, err := dataset(span)
		if err != nil {
			b.Fatal(err)
		}
		m, e1 := buildMap(span, ids)
		bits, e2 := buildBits(span, ids)
		if e1 != nil || e2 != nil {
			b.Fatal(e1, e2)
		}
		if err := verify(m, bits, q); err != nil {
			b.Fatal(err)
		}
		for trial := range 5 {
			for j := range 2 {
				name := []string{"map", "bitset"}[(trial+j)%2]
				b.Run(fmt.Sprintf("span=%d/trial=%d/%s", span, trial+1, name), func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					switch {
					case build && name == "map":
						for i := 0; i < b.N; i++ {
							x, err := buildMap(span, ids)
							if err != nil {
								b.Fatal(err)
							}
							runtime.KeepAlive(x)
						}
					case build:
						for i := 0; i < b.N; i++ {
							x, err := buildBits(span, ids)
							if err != nil {
								b.Fatal(err)
							}
							runtime.KeepAlive(x)
						}
					default:
						hits := 0
						if name == "map" {
							for i := 0; i < b.N; i++ {
								if m.has(q[i%len(q)].id) {
									hits++
								}
							}
						} else {
							for i := 0; i < b.N; i++ {
								if bits.has(q[i%len(q)].id) {
									hits++
								}
							}
						}
						b.StopTimer()
						if b.N%len(q) == 0 && hits != b.N/2 {
							b.Fatal(hits)
						}
						runtime.KeepAlive(hits)
					}
				})
			}
		}
	}
}

func BenchmarkBuild(b *testing.B)  { trials(b, true) }
func BenchmarkLookup(b *testing.B) { trials(b, false) }
