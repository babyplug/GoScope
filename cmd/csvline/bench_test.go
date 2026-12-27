package main

import (
	"fmt"
	"testing"
)

var result string

func BenchmarkAssembly(b *testing.B) {
	for _, ex := range examples() {
		r, want, err := checked(ex.fields)
		if err != nil {
			b.Fatal(ex.name, err)
		}
		for trial := 0; trial < 5; trial++ {
			// Rotate the starting method. Each method gets the same read-only record.
			for j := range methods {
				m := methods[(trial+j)%len(methods)]
				b.Run(fmt.Sprintf("%s/trial=%d/%s", ex.name, trial+1, m.name), func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						result = m.assemble(r)
					}
					b.StopTimer()
					if result != want {
						b.Fatal("CSV mismatch")
					}
				})
			}
		}
	}
}
