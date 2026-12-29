package main

import (
	"fmt"
	"slices"
	"testing"
)

var result []store

func BenchmarkClosest(b *testing.B) {
	for _, n := range sizes {
		c, err := newCatalog(generate(n, 41))
		if err != nil {
			b.Fatal(err)
		}
		want, err := c.fullSort(closest)
		if err != nil {
			b.Fatal(err)
		}
		methods := []struct {
			name  string
			query func(int) ([]store, error)
		}{{"sort", c.fullSort}, {"heap", c.boundedHeap}}
		for trial := 1; trial <= 5; trial++ {
			for _, method := range methods {
				b.Run(fmt.Sprintf("n=%d/trial=%d/%s", n, trial, method.name), func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						got, err := method.query(closest)
						if err != nil {
							b.Fatal(err)
						}
						result = got
					}
					b.StopTimer()
					if !slices.Equal(result, want) {
						b.Fatal("wrong result", result)
					}
				})
			}
			slices.Reverse(methods)
		}
	}
}
