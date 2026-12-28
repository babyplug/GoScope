package main

import (
	"slices"
	"testing"
)

func TestReplenish(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []stock
		want int64
	}{
		{"nil", nil, 0},
		{"empty", []stock{}, 0},
		{"exact", []stock{{7, 7}}, 0},
		{"surplus", []stock{{8, 2}}, 0},
		{"mixed", []stock{{0, 10}, {12, 1}, {4, 7}}, 13},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := replenish(tc.rows); got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}

func TestFixtureLifetime(t *testing.T) {
	reused := fixture()
	if len(reused) != skuCount {
		t.Fatalf("got %d SKUs", len(reused))
	}
	original := slices.Clone(reused)
	for i := range 3 {
		fresh := fixture()
		if !slices.Equal(original, fresh) {
			t.Fatalf("round %d: changed fixture", i)
		}
		a, b := replenish(fresh), replenish(reused)
		if a != wantUnits || b != wantUnits {
			t.Fatalf("round %d: fresh=%d reused=%d want %d", i, a, b, wantUnits)
		}
		if !slices.Equal(original, fresh) || !slices.Equal(original, reused) {
			t.Fatal("input mutated")
		}
		fresh[0].onHand++
		if !slices.Equal(original, reused) {
			t.Fatal("shared fixture storage")
		}
	}
}

var sink int64

func BenchmarkReplenish(b *testing.B) {
	b.Run("BuildAndScan", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = replenish(fixture())
		}
		b.StopTimer()
		if sink != wantUnits {
			b.Fatalf("got %d want %d", sink, wantUnits)
		}
	})
	b.Run("ScanOnly", func(b *testing.B) {
		rows := fixture()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = replenish(rows)
		}
		b.StopTimer()
		if sink != wantUnits {
			b.Fatalf("got %d want %d", sink, wantUnits)
		}
	})
}
