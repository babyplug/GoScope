// Command sortedmerge reconciles two snapshots already sorted by SKU.
package main

import (
	"cmp"
	"fmt"
	"math/rand"
	"os"
	"slices"
)

var sizes = []int{64, 4096, 32768}
var overlaps = []int{0, 50, 100}

// A uses even SKUs. B matches the first shared keys and interleaves
// odd keys thereafter. Every fourth SKU occurs twice on each side.
func snapshot(n, shared int, sideB bool) []product {
	seed := int64(45)
	if sideB {
		seed++
	}
	rng := rand.New(rand.NewSource(seed))
	rows := make([]product, 0, n+n/4)
	for i := 0; i < n; i++ {
		sku := 2 * i
		if sideB && i >= shared {
			sku++
		}
		copies := 1
		if i%4 == 0 {
			copies++
		}
		for range copies {
			rows = append(rows, product{sku, rng.Intn(4), rng.Intn(100000)})
		}
	}
	return rows
}

// Independent reference: reverse encounter order, then stably rank by SKU
// and descending version. The first row per SKU now wins even on ties.
func reference(a, b []product) []product {
	all := slices.Concat(a, b)
	slices.Reverse(all)
	slices.SortStableFunc(all, func(x, y product) int {
		if c := cmp.Compare(x.SKU, y.SKU); c != 0 {
			return c
		}
		return cmp.Compare(y.Version, x.Version)
	})
	return slices.CompactFunc(all, func(x, y product) bool { return x.SKU == y.SKU })
}

func checked(n, percent int) (inputs, []product, error) {
	shared := n * percent / 100
	a, b := snapshot(n, shared, false), snapshot(n, shared, true)
	in, err := validate(a, b)
	if err != nil {
		return inputs{}, nil, err
	}
	want := reference(a, b)
	if len(want) != 2*n-shared {
		return inputs{}, nil, fmt.Errorf("unexpected unique count %d", len(want))
	}
	for _, m := range methods {
		if !slices.Equal(m.merge(in), want) {
			return inputs{}, nil, fmt.Errorf("%s mismatch n=%d overlap=%d", m.name, n, percent)
		}
	}
	return in, want, nil
}

func run() error {
	for _, n := range sizes {
		for _, percent := range overlaps {
			in, want, err := checked(n, percent)
			if err != nil {
				return err
			}
			fmt.Printf("keys/side=%d overlap=%d%% rows=%d+%d unique=%d verified=both\n", n, percent, len(in.a), len(in.b), len(want))
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
