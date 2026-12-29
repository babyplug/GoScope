package main

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
)

type record struct {
	sku   string
	price int
}

type index struct {
	rows   []record
	prices map[string]int
}

type method struct {
	name  string
	build func([]record) index
	find  func(index, string) (int, bool)
}

func scan(x index, sku string) (int, bool) {
	for _, r := range x.rows {
		if r.sku == sku {
			return r.price, true
		}
	}
	return 0, false
}

func sorted(rows []record) index {
	cp := slices.Clone(rows)
	slices.SortFunc(cp, func(a, b record) int { return strings.Compare(a.sku, b.sku) })
	return index{rows: cp}
}

func binary(x index, sku string) (int, bool) {
	i, ok := slices.BinarySearchFunc(x.rows, sku, func(r record, s string) int { return strings.Compare(r.sku, s) })
	if !ok {
		return 0, false
	}
	return x.rows[i].price, true
}

func hashed(rows []record) index {
	m := make(map[string]int, len(rows))
	for _, r := range rows {
		m[r.sku] = r.price
	}
	return index{prices: m}
}

func lookup(x index, sku string) (int, bool) {
	v, ok := x.prices[sku]
	return v, ok
}

// The input is read-only and has one record per SKU.
var methods = []method{
	{"linear", func(rows []record) index { return index{rows: rows} }, scan},
	{"binary", sorted, binary},
	{"map", hashed, lookup},
}

func key(id int) string { return fmt.Sprintf("SKU-%08d", id) }

func catalog(n int) []record {
	rows := make([]record, n)
	for i := range rows {
		rows[i] = record{key(2 * i), i * 7}
	}
	r := rand.New(rand.NewSource(38))
	r.Shuffle(n, func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}

const queryCount = 4096

type query struct {
	sku   string
	price int
	found bool
}

// Even IDs exist. Odd IDs interleave misses without changing key length.
func queries(n, hitPercent int) []query {
	r := rand.New(rand.NewSource(3800 + int64(n)))
	q := make([]query, queryCount)
	for i := range q {
		if n == 0 {
			q[i] = query{sku: key(1)}
			continue
		}
		id := r.Intn(n)
		if i < queryCount*hitPercent/100 {
			q[i] = query{key(2 * id), id * 7, true}
		} else {
			q[i] = query{sku: key(2*id + 1)}
		}
	}
	r.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
	return q
}

func verify(m method, x index, q []query) error {
	for _, v := range q {
		price, ok := m.find(x, v.sku)
		if price != v.price || ok != v.found {
			return fmt.Errorf("%s %s: got (%d,%t), want (%d,%t)", m.name, v.sku, price, ok, v.price, v.found)
		}
	}
	return nil
}
