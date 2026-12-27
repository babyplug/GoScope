package main

import (
	"math/rand"
	"slices"
	"testing"
)

func TestMaxBeforeRank(t *testing.T) {
	// Row maxima are 130,120,15,20. Both column medians are smaller.
	a := []int{130, 10, 15, 18}
	b := []int{11, 120, 14, 20}
	got, err := analyze([][]int{a, b})
	if err != nil || got != (stats{20, 130, 2}) {
		t.Fatal(got, err)
	}
	aligned, err := align(b, a)
	if err != nil || !slices.Equal(aligned, []int{120, 11, 14, 20}) {
		t.Fatal(aligned, err)
	}
	got, err = analyze([][]int{a, aligned})
	if err != nil || got != (stats{15, 130, 1}) {
		t.Fatal(got, err)
	}
	if !slices.Equal(b, []int{11, 120, 14, 20}) {
		t.Fatal("input modified")
	}
}

func TestRanks(t *testing.T) {
	values := make([]int, 100)
	for i := range values {
		values[i] = 100 - i
	}
	got, err := summarize(values)
	if err != nil || got != (stats{50, 99, 1}) || values[0] != 100 {
		t.Fatal(got, err)
	}
	got, err = analyze([][]int{{0}})
	if err != nil || got != (stats{}) {
		t.Fatal(got, err)
	}
	if summary([]int{5, 3, 2, 1, 4}) != "3 [1,5]" {
		t.Fatal("trial summary")
	}
}

func TestInvalid(t *testing.T) {
	for _, cols := range [][][]int{nil, {{}}, {{1}, {1, 2}}, {{5}, {-1}}, make([][]int, 51)} {
		if _, err := analyze(cols); err == nil {
			t.Fatal("accepted", cols)
		}
	}
	for _, bad := range [][]int{nil, {-1}} {
		if _, err := summarize(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range [][]int{nil, {10}, {100, 101}, {1, 2}} {
		if _, err := align(bad, []int{1, 100}); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestSeed(t *testing.T) {
	a := draw(rand.New(rand.NewSource(21)))
	if !slices.Equal(a, draw(rand.New(rand.NewSource(21)))) || slices.Equal(a, draw(rand.New(rand.NewSource(22)))) {
		t.Fatal("seed ignored or not reproducible")
	}
}

func TestPairedTrial(t *testing.T) {
	tr, err := generate(21)
	if err != nil {
		t.Fatal(err)
	}
	if tr.individual != (stats{20, 149, 200}) || len(tr.independent) != 50 || len(tr.correlated) != 50 {
		t.Fatal(tr.individual)
	}
	ref := tr.independent[0]
	if !slices.Equal(ref, tr.correlated[0]) {
		t.Fatal("width 1 must be identical")
	}
	for j, x := range tr.independent {
		y := tr.correlated[j]
		if len(x) != samples || len(y) != samples {
			t.Fatal("sample count", j)
		}
		var balance [200]int
		for i, v := range x {
			balance[v]++
			balance[y[i]]--
			if (y[i] >= slowMS) != (ref[i] >= slowMS) {
				t.Fatal("episode mismatch", i, j)
			}
		}
		if balance != ([200]int{}) {
			t.Fatal("changed marginal", j)
		}
	}
	for _, width := range widths {
		a, err := analyze(tr.independent[:width])
		if err != nil {
			t.Fatal(err)
		}
		b, err := analyze(tr.correlated[:width])
		if err != nil || b.slow != 200 || (width > 1 && a.slow <= b.slow) {
			t.Fatal(width, a, b, err)
		}
	}
}
