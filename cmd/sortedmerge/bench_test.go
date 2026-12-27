package main

import (
	"fmt"
	"slices"
	"testing"
)

var result []product

func BenchmarkMerge(b *testing.B) {
	for _, n := range sizes {
		for _, percent := range overlaps {
			in, want, err := checked(n, percent)
			if err != nil {
				b.Fatal(err)
			}
			for trial := 0; trial < 5; trial++ {
				for j := range methods {
					m := methods[(trial+j)%len(methods)]
					b.Run(fmt.Sprintf("n=%d/overlap=%d/trial=%d/%s", n, percent, trial+1, m.name), func(b *testing.B) {
						b.ReportAllocs()
						b.ResetTimer()
						for i := 0; i < b.N; i++ {
							result = m.merge(in)
						}
						b.StopTimer()
						if !slices.Equal(result, want) {
							b.Fatal("wrong winners or order")
						}
					})
				}
			}
		}
	}
}
