package main

import (
	"cmp"
	"fmt"
	"slices"
)

type product struct {
	SKU        int
	Version    int
	PriceCents int
}

// inputs borrows both slices. Neither caller nor algorithms may modify them
// while they are in use. Only SKU order matters within each snapshot.
type inputs struct{ a, b []product }

func validate(a, b []product) (inputs, error) {
	for side, rows := range [][]product{a, b} {
		for i := 1; i < len(rows); i++ {
			if rows[i].SKU < rows[i-1].SKU {
				return inputs{}, fmt.Errorf("snapshot %c: SKU decreases at index %d", 'A'+side, i)
			}
		}
	}
	return inputs{a, b}, nil
}

// Both algorithms visit occurrences of a given SKU in A-then-B order.
// On an equal version, keep the later occurrence, including its payload.
func winner(current, next product) product {
	if next.Version >= current.Version {
		return next
	}
	return current
}

func twoWay(in inputs) []product {
	a, b := in.a, in.b
	out := make([]product, 0, len(a)+len(b))
	for len(a) > 0 || len(b) > 0 {
		var next product
		// Take A first on equal keys, so B has the last word on tied versions.
		if len(b) == 0 || (len(a) > 0 && a[0].SKU <= b[0].SKU) {
			next, a = a[0], a[1:]
		} else {
			next, b = b[0], b[1:]
		}
		last := len(out) - 1
		if last >= 0 && out[last].SKU == next.SKU {
			out[last] = winner(out[last], next)
		} else {
			out = append(out, next)
		}
	}
	return out
}

func mapSort(in inputs) []product {
	n := len(in.a) + len(in.b)
	bySKU := make(map[int]product, n)
	for _, rows := range [][]product{in.a, in.b} {
		for _, p := range rows {
			if current, ok := bySKU[p.SKU]; ok {
				p = winner(current, p)
			}
			bySKU[p.SKU] = p
		}
	}
	out := make([]product, 0, n)
	for _, p := range bySKU {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b product) int { return cmp.Compare(a.SKU, b.SKU) })
	return out
}

var methods = []struct {
	name  string
	merge func(inputs) []product
}{{"twoWay", twoWay}, {"mapSort", mapSort}}
