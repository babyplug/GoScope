// Command topk compares two ways to find the ten nearest stores.
package main

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
)

const closest = 10

var sizes = []int{100, 1000, 10000, 100000}

func generate(n int, seed int64) []store {
	rng := rand.New(rand.NewSource(seed))
	rows := make([]store, n)
	for i := range rows {
		rows[i] = store{ID: i + 1, Meters: rng.Intn(10000)}
	}
	rng.Shuffle(n, func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}

func run() error {
	for _, n := range sizes {
		c, err := newCatalog(generate(n, 41))
		if err != nil {
			return err
		}
		a, err := c.fullSort(closest)
		if err != nil {
			return err
		}
		b, err := c.boundedHeap(closest)
		if err != nil {
			return err
		}
		if len(a) != min(n, closest) || !slices.Equal(a, b) || !slices.IsSortedFunc(a, compare) {
			return fmt.Errorf("incorrect top %d at n=%d", closest, n)
		}
		fmt.Printf("n=%d matched=%d (ID/meters)", n, len(a))
		for _, s := range a {
			fmt.Printf(" %d/%d", s.ID, s.Meters)
		}
		fmt.Println()
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
