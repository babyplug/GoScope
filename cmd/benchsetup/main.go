// Command benchsetup checks both input lifetimes before benchmarking.
package main

import (
	"fmt"
	"os"
)

const (
	skuCount        = 8192
	wantUnits int64 = 54345
)

type stock struct{ onHand, target int64 }

// Index i identifies the SKU. Every call builds the same independent snapshot.
func fixture() []stock {
	rows := make([]stock, skuCount)
	for i := range rows {
		rows[i] = stock{int64((17*i + 3) % 101), int64(20 + i%31)}
	}
	return rows
}

// Each SKU is replenished independently. Surplus cannot offset a shortage.
func replenish(rows []stock) int64 {
	var units int64
	for _, s := range rows {
		if s.target > s.onHand {
			units += s.target - s.onHand
		}
	}
	return units
}

func main() {
	rows := fixture()
	const repeats = 3
	for i := range repeats {
		fresh, reused := replenish(fixture()), replenish(rows)
		if fresh != wantUnits || reused != wantUnits {
			fmt.Fprintf(os.Stderr, "unexpected totals: fresh=%d reused=%d\n", fresh, reused)
			os.Exit(1)
		}
		fmt.Printf("round=%d skus=%d fresh=%d reused=%d\n", i+1, len(rows), fresh, reused)
	}
}
