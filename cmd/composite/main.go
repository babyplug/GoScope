// Command composite checks two representations of a store/SKU lookup key.
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
)

type pair struct {
	store, sku int64
}

// Decimal int64 output never contains a colon.
func encode(store, sku int64) string {
	return strconv.FormatInt(store, 10) + ":" + strconv.FormatInt(sku, 10)
}

type query struct {
	store, sku int64
	key        pair
	text       string
	price      int
	found      bool
}

func request(k pair, price int, found bool) query {
	return query{k.store, k.sku, k, encode(k.store, k.sku), price, found}
}

type catalog struct {
	byPair map[pair]int
	byText map[string]int
}

var edges = []pair{
	{0, 0}, {1, 23}, {12, 3}, {23, 1}, {-1, 23}, {1, -23},
	{math.MinInt64, math.MaxInt64}, {math.MaxInt64, math.MinInt64},
}

const records = 4096

func dataset() (catalog, []query) {
	c := catalog{make(map[pair]int, records), make(map[string]int, records)}
	q := make([]query, 0, 2*records)
	for i := range records {
		store, sku := int64(1000+i/64), int64(100000+i%64)
		k := pair{store, sku}
		if i < len(edges) {
			k = edges[i]
		}
		c.byPair[k] = i
		c.byText[encode(k.store, k.sku)] = i
		// Encode the request separately from the stored key.
		q = append(q, request(k, i, true), request(pair{store, -sku}, 0, false))
	}
	rng := rand.New(rand.NewSource(39))
	rng.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
	return c, q
}

type method struct {
	name string
	find func(catalog, *query) (int, bool)
}

var methods = []method{
	{"struct-prebuilt", func(c catalog, q *query) (int, bool) {
		v, ok := c.byPair[q.key]
		return v, ok
	}},
	{"string-prebuilt", func(c catalog, q *query) (int, bool) {
		v, ok := c.byText[q.text]
		return v, ok
	}},
	{"struct-per-query", func(c catalog, q *query) (int, bool) {
		v, ok := c.byPair[pair{q.store, q.sku}]
		return v, ok
	}},
	{"string-per-query", func(c catalog, q *query) (int, bool) {
		v, ok := c.byText[encode(q.store, q.sku)]
		return v, ok
	}},
}

func verify(c catalog, q []query) error {
	if len(c.byPair) != records || len(c.byText) != records {
		return fmt.Errorf("unexpected key counts: struct=%d string=%d", len(c.byPair), len(c.byText))
	}
	for _, m := range methods {
		for i := range q {
			v, ok := m.find(c, &q[i])
			if v != q[i].price || ok != q[i].found {
				return fmt.Errorf("%s %s: got (%d,%t), want (%d,%t)", m.name, q[i].text, v, ok, q[i].price, q[i].found)
			}
		}
	}
	return nil
}

func main() {
	c, q := dataset()
	if err := verify(c, q); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	hits := 0
	for _, v := range q {
		if v.found {
			hits++
		}
	}
	fmt.Printf("records=%d queries=%d hits=%d misses=%d verified=%d methods\n", len(c.byPair), len(q), hits, len(q)-hits, len(methods))
	for _, k := range append([]pair{{0, 1}}, edges...) {
		s := encode(k.store, k.sku)
		v, ok := c.byText[s]
		fmt.Printf("(%d,%d) -> %q price=%d found=%t\n", k.store, k.sku, s, v, ok)
	}
}
