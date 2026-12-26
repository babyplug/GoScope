package main

import (
	"errors"
	"math/rand"
	"slices"
)

const (
	samples  = 10000
	slowMS   = 100
	maxWidth = 50
)

type stats struct{ p50, p99, slow int }

// summarize uses nearest ranks and preserves the request order of the input.
func summarize(ms []int) (stats, error) {
	if len(ms) == 0 {
		return stats{}, errors.New("empty latency sample")
	}
	sorted := slices.Clone(ms)
	slices.Sort(sorted)
	if sorted[0] < 0 {
		return stats{}, errors.New("negative latency")
	}
	n := len(sorted)
	first, _ := slices.BinarySearch(sorted, slowMS)
	return stats{sorted[(50*n-1)/100], sorted[(99*n-1)/100], n - first}, nil
}

// Each endpoint has exactly 490 observations per fast value and two per
// slow value. Shuffling independently changes only their request indices.
func draw(rng *rand.Rand) []int {
	ms := make([]int, samples)
	for i := range ms {
		if i < 9800 {
			ms[i] = 10 + i%20
		} else {
			ms[i] = slowMS + i%100
		}
	}
	rng.Shuffle(len(ms), func(i, j int) { ms[i], ms[j] = ms[j], ms[i] })
	return ms
}

// Align the slow episodes to endpoint 1, retaining each endpoint's own
// shuffled order within each class. No sample is created or discarded.
func align(ms, reference []int) ([]int, error) {
	if len(ms) == 0 || len(ms) != len(reference) {
		return nil, errors.New("incompatible sample lengths")
	}
	out := make([]int, len(ms))
	fast, slow := 0, 0
	for i, v := range reference {
		cursor := &fast
		if v >= slowMS {
			cursor = &slow
		}
		for *cursor < len(ms) && (ms[*cursor] >= slowMS) != (v >= slowMS) {
			*cursor++
		}
		if *cursor == len(ms) {
			return nil, errors.New("different slow counts")
		}
		out[i] = ms[*cursor]
		*cursor++
	}
	return out, nil
}

// All modeled calls start together and succeed. Each row finishes at its
// last response. This is a maximum per request, before taking percentiles.
func analyze(columns [][]int) (stats, error) {
	if len(columns) == 0 || len(columns) > maxWidth {
		return stats{}, errors.New("fan-out must be 1..50")
	}
	maxima := make([]int, len(columns[0]))
	for _, col := range columns {
		if len(col) != len(maxima) {
			return stats{}, errors.New("missing response")
		}
		for i, v := range col {
			if v < 0 {
				return stats{}, errors.New("negative latency")
			}
			maxima[i] = max(maxima[i], v)
		}
	}
	return summarize(maxima)
}

type trial struct {
	individual              stats
	independent, correlated [][]int
}

func generate(seed int64) (trial, error) {
	rng := rand.New(rand.NewSource(seed))
	var t trial
	for i := range maxWidth {
		col := draw(rng)
		t.independent = append(t.independent, col)
		paired, err := align(col, t.independent[0])
		if err != nil {
			return trial{}, err
		}
		t.correlated = append(t.correlated, paired)
		for mode, values := range [][]int{col, paired} {
			observed, err := summarize(values)
			if err != nil {
				return trial{}, err
			}
			if i == 0 && mode == 0 {
				t.individual = observed
			}
			if observed != t.individual {
				return trial{}, errors.New("endpoint distribution changed")
			}
		}
	}
	return t, nil
}
