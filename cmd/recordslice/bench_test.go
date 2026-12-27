package main

import (
	"fmt"
	"testing"
)

var checksum uint64

func trial[T record](b *testing.B, src []T, op, layout string) {
	var v []T
	var p []*T
	var makePointers func([]T) []*T
	switch layout {
	case "individual":
		makePointers = individual[T]
	case "contiguous":
		makePointers = contiguous[T]
	}
	if op != "build" {
		if layout == "values" {
			v = values(src)
		} else {
			p = makePointers(src)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	switch op {
	case "build":
		if layout == "values" {
			for i := 0; i < b.N; i++ {
				v = values(src)
			}
		} else {
			for i := 0; i < b.N; i++ {
				p = makePointers(src)
			}
		}
	case "read":
		if layout == "values" {
			for i := 0; i < b.N; i++ {
				checksum = readValues(v)
			}
		} else {
			for i := 0; i < b.N; i++ {
				checksum = readPointers(p)
			}
		}
	case "update":
		if layout == "values" {
			for i := 0; i < b.N; i++ {
				updateValues(v)
			}
		} else {
			for i := 0; i < b.N; i++ {
				updatePointers(p)
			}
		}
	}
	b.StopTimer()
	if op == "read" && checksum != readValues(src) {
		b.Fatal("checksum mismatch")
	}
	if err := verify(src, v, p, op == "update" && b.N%2 == 1); err != nil {
		b.Fatal(err)
	}
}

func cases[T record](b *testing.B) {
	src := source[T](count)
	layouts := []string{"values", "individual", "contiguous"}
	for _, op := range []string{"build", "read", "update"} {
		for round := 0; round < 5; round++ {
			for j := range layouts {
				layout := layouts[(round+j)%len(layouts)]
				b.Run(fmt.Sprintf("bytes=%d/%s/trial=%d/%s", 8*len(src[0]), op, round+1, layout), func(b *testing.B) {
					trial(b, src, op, layout)
				})
			}
		}
	}
}

func BenchmarkSlices(b *testing.B) {
	cases[[2]uint64](b)
	cases[[32]uint64](b)
}
