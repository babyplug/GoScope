package main

import (
	"fmt"
	"testing"
)

func TestScans(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 255, 256, 257, 1024, 1_000_000} {
		d := build(n)
		wantCount := int64(n) * int64(n+1) / 2
		// Each full 256-row cycle contributes the sum of bytes 0..255.
		tail := int64(n % 256)
		wantAll := wantCount + int64(n/256)*32640 + tail*(tail-1)/2 + int64((n+2)/3)
		if d.wantCount != wantCount || d.wantAll != wantAll {
			t.Fatalf("n=%d: bad reference sums", n)
		}
		for _, l := range d.layouts() {
			if c, a := l.count(), l.all(); c != wantCount || a != wantAll {
				t.Fatalf("n=%d %s: got (%d,%d), want (%d,%d)", n, l.name, c, a, wantCount, wantAll)
			}
		}
	}
}

func TestOrderAndFields(t *testing.T) {
	d := build(1024)
	for i, p := range d.original {
		w := d.reordered[i]
		if p.Count != int64(i+1) || p.Flag != (i%3 == 0) || p.ID != byte(i) ||
			p.Count != w.Count || p.Flag != w.Flag || p.ID != w.ID ||
			p.Count != d.cols.counts[i] || p.Flag != d.cols.flags[i] || p.ID != d.cols.ids[i] {
			t.Fatalf("different row at index %d", i)
		}
	}
}

func BenchmarkScan(b *testing.B) {
	for _, n := range sizes {
		d := build(n)
		for _, l := range d.layouts() {
			for _, tc := range []struct {
				name string
				scan func() int64
				want int64
			}{{"count", l.count, d.wantCount}, {"all", l.all, d.wantAll}} {
				b.Run(fmt.Sprintf("N%d/%s/%s", n, l.name, tc.name), func(b *testing.B) {
					if got := tc.scan(); got != tc.want {
						b.Fatalf("got %d, want %d", got, tc.want)
					}
					var total uint64
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						total += uint64(tc.scan())
					}
					b.StopTimer()
					if total != uint64(b.N)*uint64(tc.want) {
						b.Fatal("unexpected accumulated checksum")
					}
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/item")
					b.ReportMetric(float64(l.bytesPerItem)*float64(n), "B/dataset")
				})
			}
		}
	}
}
