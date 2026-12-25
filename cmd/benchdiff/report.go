package main

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"slices"
	"strconv"
	"strings"
)

type stats struct {
	n                int
	min, median, max float64
}

func summarize(values []float64) stats {
	n := len(values)
	if n == 0 {
		return stats{}
	}
	slices.Sort(values)
	lo, hi := values[(n-1)/2], values[n/2]
	return stats{n, values[0], lo + (hi-lo)/2, values[n-1]}
}

func number(v float64) string {
	return strconv.FormatFloat(v, 'g', 12, 64)
}

func (s stats) String() string {
	if s.n == 0 {
		return "0 | — | —"
	}
	return fmt.Sprintf("%d | %s | %s–%s", s.n, number(s.median), number(s.min), number(s.max))
}

var better = map[string]string{"ns/op": "lower", "B/op": "lower", "allocs/op": "lower", "inc/s": "higher"}

func change(a, b stats, direction string) string {
	switch {
	case a.n == 0:
		return "added"
	case b.n == 0:
		return "removed"
	case direction == "":
		return "N/A (unsupported unit)"
	case a.median == 0:
		return "N/A (zero baseline)"
	case a.median == b.median:
		return "0.00% (same)"
	}
	pct := (b.median - a.median) / a.median * 100
	if math.IsInf(pct, 0) {
		return "N/A (overflow)"
	}
	label := "worse"
	if (pct > 0) == (direction == "higher") {
		label = "better"
	}
	return fmt.Sprintf("%+.2f%% (%s)", pct, label)
}

func cell(s string) string {
	if s == "" {
		return "—"
	}
	return "<code>" + strings.ReplaceAll(html.EscapeString(s), "|", "&#124;") + "</code>"
}

func report(a, b input) string {
	var out strings.Builder
	out.WriteString("# Benchmark comparison\n\nMedian changes are descriptive only. No significance test or speed threshold.\n\n")
	out.WriteString("| Environment | Before | After | Check |\n|---|---|---|---|\n")
	for _, k := range fields {
		x, y := a.env[k], b.env[k]
		check := "same"
		if x == "" || y == "" {
			check = "**Warning: missing**"
		} else if x != y {
			check = "**Warning: mismatch**"
		}
		fmt.Fprintf(&out, "| %s | %s | %s | %s |\n", k, cell(x), cell(y), check)
	}

	type key struct {
		benchmark
		unit string
	}
	var keys []key
	for id, metrics := range a.samples {
		for unit := range metrics {
			keys = append(keys, key{id, unit})
		}
	}
	for id, metrics := range b.samples {
		for unit := range metrics {
			if a.samples[id][unit] == nil {
				keys = append(keys, key{id, unit})
			}
		}
	}
	slices.SortFunc(keys, func(x, y key) int {
		return cmp.Or(cmp.Compare(x.pkg, y.pkg), cmp.Compare(x.name, y.name), cmp.Compare(x.unit, y.unit))
	})

	out.WriteString("\n| Package | Benchmark | Unit | Better | Before n | Median | Min–max | After n | Median | Min–max | Change |\n")
	out.WriteString("|---|---|---|---|---:|---:|---:|---:|---:|---:|---|\n")
	for _, k := range keys {
		x, y := a.samples[k.benchmark], b.samples[k.benchmark]
		before, after := summarize(x[k.unit]), summarize(y[k.unit])
		dir := better[k.unit]
		delta := change(before, after, dir)
		if x != nil && y != nil && (before.n == 0 || after.n == 0) {
			delta += " unit (unmatched)"
		}
		fmt.Fprintf(&out, "| %s | %s | %s | %s | %s | %s | %s |\n",
			cell(k.pkg), cell(k.name), cell(k.unit), dir, before, after, delta)
	}
	return out.String()
}
