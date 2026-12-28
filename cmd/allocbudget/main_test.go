package main

import (
	"errors"
	"slices"
	"testing"
)

func TestLowStock(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []sku
		want []int
	}{
		{"empty", nil, nil},
		{"at threshold", []sku{{3, 2}, {4, 3}}, nil},
		{"preserve order", []sku{{9, 1}, {8, 2}, {7, 0}}, []int{9, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fn := range []func([]sku) []int{baseline, regression} {
				if got := fn(tc.rows); !slices.Equal(got, tc.want) {
					t.Fatalf("got %v want %v", got, tc.want)
				}
			}
		})
	}
}

func TestCeilingInclusive(t *testing.T) {
	if err := check(ceiling); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(check(ceiling+1), errBudget) {
		t.Fatal("missed excess allocation")
	}
}

func measuredBatch(t *testing.T, fn func([]sku) []int) float64 {
	t.Helper()
	rows := fixture()
	original := slices.Clone(rows)
	// Independent oracle: the first two IDs in every block of four qualify.
	var want []int
	for id := 1000; id < 1256; id += 4 {
		want = append(want, id, id+1)
	}
	got, n := measure(rows, fn)
	if !slices.Equal(rows, original) || !slices.Equal(rows, fixture()) {
		t.Fatal("changed input")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected IDs %v", got)
	}
	t.Logf("allocs/op=%.0f ceiling=%d headroom=%+.0f", n, ceiling, ceiling-n)
	return n
}

func TestBaselineBudget(t *testing.T) {
	if err := check(measuredBatch(t, baseline)); err != nil {
		t.Fatal(err)
	}
}

func TestExpectedRegressionRejected(t *testing.T) {
	err := check(measuredBatch(t, regression))
	if !errors.Is(err, errBudget) {
		t.Fatalf("expected budget error, got %v", err)
	}
	t.Log(err)
}
