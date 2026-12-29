// Command idset compares two read-only user permission sets.
package main

import (
	"fmt"
	"math/rand"
	"os"
)

const members = 4096

var spans = []int{8192, 131072, 1048576, maxSpan}

type query struct {
	id   int
	want bool
}

// Split the domain into equal buckets. Pick one member and one different
// nonmember per bucket, without allocating a permutation of the entire span.
func dataset(span int) ([]int, []query, error) {
	if span < 2*members || span > maxSpan || span%members != 0 {
		return nil, nil, fmt.Errorf("invalid experiment span %d", span)
	}
	width := span / members
	rng := rand.New(rand.NewSource(40))
	ids := make([]int, members)
	q := make([]query, 0, 2*members)
	for i := range ids {
		pos := rng.Intn(width)
		if i == 0 {
			pos = 0
		}
		if i == members-1 {
			pos = width - 1
		}
		miss := (pos + 1 + rng.Intn(width-1)) % width
		ids[i] = i*width + pos
		q = append(q, query{ids[i], true}, query{i*width + miss, false})
	}
	shuffle := rand.New(rand.NewSource(41))
	shuffle.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
	return ids, q, nil
}

func verify(m mapSet, b bitSet, q []query) error {
	for _, x := range q {
		if m.has(x.id) != x.want || b.has(x.id) != x.want {
			return fmt.Errorf("wrong membership for ID %d, want %t", x.id, x.want)
		}
	}
	return nil
}

func run() error {
	fmt.Printf("members=%d hits=%d misses=%d\n", members, members, members)
	for _, span := range spans {
		ids, q, err := dataset(span)
		if err != nil {
			return err
		}
		m, err := buildMap(span, ids)
		if err != nil {
			return err
		}
		b, err := buildBits(span, ids)
		if err != nil {
			return err
		}
		if err := verify(m, b, q); err != nil {
			return err
		}
		bytes := len(b.words) * 8
		fmt.Printf("span=%d density=%.5f%% bitset-word-bytes=%d word-bytes/member=%.2f verified=%d\n",
			span, 100*float64(len(m))/float64(span), bytes, float64(bytes)/float64(len(m)), len(q))
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
