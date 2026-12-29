// Command recordslice compares values, separately allocated records and
// pointers to elements of a private contiguous copy.
package main

import (
	"fmt"
	"os"
	"slices"
)

// Check complete records, including untouched payload and unselected flags.
func verify[T record](src, vs []T, ps []*T, odd bool) error {
	if vs != nil {
		if len(vs) != len(src) {
			return fmt.Errorf("value count %d", len(vs))
		}
	} else if len(ps) != len(src) {
		return fmt.Errorf("pointer count %d", len(ps))
	}
	for i, want := range src {
		if odd && i%stride == first {
			want[1] = 1 - want[1]
		}
		if vs != nil {
			if vs[i] != want {
				return fmt.Errorf("value mismatch at %d", i)
			}
		} else if ps[i] == nil || *ps[i] != want {
			return fmt.Errorf("pointer mismatch at %d", i)
		}
	}
	return nil
}

func demo[T record]() error {
	src := source[T](count)
	v, a, c := values(src), individual(src), contiguous(src)
	before := readValues(v)
	if before != readPointers(a) || before != readPointers(c) {
		return fmt.Errorf("read mismatch")
	}
	updateValues(v)
	updatePointers(a)
	updatePointers(c)
	after := readValues(v)
	if after != readPointers(a) || after != readPointers(c) {
		return fmt.Errorf("update mismatch")
	}
	if err := verify(src, v, nil, true); err != nil {
		return err
	}
	for _, ps := range [][]*T{a, c} {
		if err := verify(src, nil, ps, true); err != nil {
			return err
		}
	}
	if !slices.Equal(src, source[T](count)) {
		return fmt.Errorf("source changed")
	}
	fmt.Printf("bytes=%d rows=%d updated=%d sum=%d -> %d verified=3\n", 8*len(src[0]), count, count/stride, before, after)
	return nil
}

func main() {
	if err := demo[[2]uint64](); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := demo[[32]uint64](); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	v := source[[2]uint64](1)
	copyOfV := slices.Clone(v)
	copyOfV[0][1] = 1
	p := individual(v)
	copyOfP := slices.Clone(p)
	(*copyOfP[0])[1] = 1
	fmt.Printf("after editing clones: value original=%d clone=%d pointer original=%d clone=%d\n", v[0][1], copyOfV[0][1], (*p[0])[1], (*copyOfP[0])[1])
}
