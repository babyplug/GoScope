// Command allocbudget demonstrates an allocation guard for one fixed batch.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
)

const (
	batch   = 256
	runs    = 100
	ceiling = 2
)

type sku struct{ id, available int }

func fixture() []sku {
	rows := make([]sku, batch)
	for i := range rows {
		rows[i] = sku{1000 + i, i % 4}
	}
	return rows
}

// The contract is the ordered sequence of IDs, independent of capacity.
func lowStock(rows []sku, ids []int) []int {
	for _, row := range rows {
		if row.available < 2 {
			ids = append(ids, row.id)
		}
	}
	return ids
}

func baseline(rows []sku) []int {
	return lowStock(rows, make([]int, 0, len(rows)))
}

// Intentional regression: remove the reservation, leaving the filter unchanged.
func regression(rows []sku) []int {
	return lowStock(rows, nil)
}

var errBudget = errors.New("allocation budget exceeded")

func check(allocs float64) error {
	if allocs > ceiling {
		return fmt.Errorf("%w: %.0f > %d", errBudget, allocs, ceiling)
	}
	return nil
}

// Keep the output alive across calls like a caller retaining its latest result.
// Fixture creation, reporting, and comparisons stay outside the measurement.
func measure(rows []sku, fn func([]sku) []int) ([]int, float64) {
	var last []int
	allocs := testing.AllocsPerRun(runs, func() { last = fn(rows) })
	return last, allocs
}

func run() error {
	rows := fixture()
	a, base := measure(rows, baseline)
	b, bad := measure(rows, regression)
	if len(a) != batch/2 || !slices.Equal(a, b) {
		return errors.New("unexpected SKU results")
	}
	fmt.Printf("%s %s/%s rows=%d matches=%d identical=true runs=%d ceiling=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, len(rows), len(a), runs, ceiling)
	fmt.Printf("baseline allocs/op=%.0f headroom=%+.0f\n", base, ceiling-base)
	if err := check(base); err != nil {
		return err
	}
	fmt.Printf("regression allocs/op=%.0f headroom=%+.0f\n", bad, ceiling-bad)
	if err := check(bad); errors.Is(err, errBudget) {
		fmt.Println("expected rejection:", err)
		return nil
	}
	return errors.New("intentional regression did not trigger the guard")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
