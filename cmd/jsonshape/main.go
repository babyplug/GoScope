// Command jsonshape compares three projections of the same product array.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
)

const batchSize = 256

// Build expected business values independently of all decoders.
func fixture() ([]byte, []product, error) {
	rows := make([]map[string]any, batchSize)
	want := make([]product, batchSize)
	for i := range rows {
		id := int64(1<<53+1) + int64(i)
		if i == 1 {
			id = math.MaxInt64
		}
		sku := fmt.Sprintf("SKU-%03d", i)
		row := map[string]any{
			"id": id, "sku": sku,
			"details": map[string]any{"labels": []string{"ใหม่", "featured", "sale"}, "warehouse": i % 8, "active": true},
		}
		p := product{ID: id, SKU: sku}
		switch i % 4 {
		case 1:
			row["stock"] = nil
			p.Stock.State = null
		case 2:
			row["stock"] = 0
			p.Stock.State = present
		case 3:
			row["stock"] = i
			p.Stock = stock{present, int64(i)}
		}
		rows[i], want[i] = row, p
	}
	data, err := json.Marshal(rows)
	return data, want, err
}

func run() error {
	data, want, err := fixture()
	if err != nil {
		return err
	}
	fmt.Printf("products=%d bytes=%d\n", len(want), len(data))
	for _, m := range methods {
		got, err := m.decode(data)
		if err != nil {
			return fmt.Errorf("%s: %w", m.name, err)
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("%s: projection mismatch", m.name)
		}
		fmt.Printf("%s matched=%d\n", m.name, len(got))
	}
	for _, p := range want[:4] {
		value := "missing"
		switch p.Stock.State {
		case null:
			value = "null"
		case present:
			value = fmt.Sprint(p.Stock.Units)
		}
		fmt.Printf("id=%d sku=%s stock=%s\n", p.ID, p.SKU, value)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
