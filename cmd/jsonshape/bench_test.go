package main

import (
	"fmt"
	"slices"
	"testing"
)

var result []product

func BenchmarkDecode(b *testing.B) {
	data, want, err := fixture()
	if err != nil {
		b.Fatal(err)
	}
	// Rotate the starting method each trial without modifying the shared slice.
	for trial := 0; trial < 5; trial++ {
		for offset := range methods {
			m := methods[(trial+offset)%len(methods)]
			b.Run(fmt.Sprintf("trial=%d/%s", trial+1, m.name), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					got, err := m.decode(data)
					if err != nil {
						b.Fatal(err)
					}
					result = got
				}
				b.StopTimer()
				if !slices.Equal(result, want) {
					b.Fatal("projection mismatch")
				}
			})
		}
	}
}
