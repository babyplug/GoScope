package main

import (
	"strings"
	"testing"
)

func fixture(t *testing.T, data string) input {
	t.Helper()
	in, err := parse(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func contains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in\n%s", s, got)
		}
	}
}

func TestMediansAndDirections(t *testing.T) {
	a := fixture(t, `BenchmarkJob/a-4 100 110 ns/op 100 inc/s 20 B/op 2 allocs/op
BenchmarkJob/a-4 1 90 ns/op 100 inc/s 20 B/op 2 allocs/op
`)
	b := fixture(t, `BenchmarkJob/a-4 1 120 inc/s 80 ns/op 21 B/op 1 allocs/op
BenchmarkJob/a-4 2 70 ns/op
BenchmarkJob/a-4 5 9e1 ns/op
`)
	got := report(a, b)
	contains(t, got,
		"ns/op</code> | lower | 2 | 100 | 90–110 | 3 | 80 | 70–90 | -20.00% (better)",
		"inc/s</code> | higher | 2 | 100 | 100–100 | 1 | 120 | 120–120 | +20.00% (better)",
		"B/op</code> | lower | 2 | 20 | 20–20 | 1 | 21 | 21–21 | +5.00% (worse)",
		"allocs/op</code> | lower | 2 | 2 | 2–2 | 1 | 1 | 1–1 | -50.00% (better)")
	contains(t, report(b, a), " -16.67% (worse)", "+25.00% (worse)")
}

func TestIdentityAndUnits(t *testing.T) {
	a := fixture(t, `pkg: one
BenchmarkA/x-2 1 1 ns/op
BenchmarkA/y-4 1 2 ns/op
BenchmarkB-4 1 0 B/op 0 allocs/op
BenchmarkC-4 1 100 ns/op
pkg: two
BenchmarkC-4 1 99 ns/op
`)
	b := fixture(t, `pkg: one
BenchmarkA/x-4 1 1 ns/op
BenchmarkB-4 1 1 B/op 0 allocs/op
BenchmarkC-4 1 1 us/op
`)
	got := report(a, b)
	contains(t, got, "BenchmarkA/x-2", "BenchmarkA/x-4", "BenchmarkA/y-4",
		"added unit (unmatched)", "removed unit (unmatched)")
	if strings.Count(got, "| removed |") != 3 || strings.Count(got, "| added |") != 1 ||
		strings.Count(got, "N/A (zero baseline)") != 2 || strings.Contains(got, "%") {
		t.Fatal(got)
	}
}

func TestEnvironment(t *testing.T) {
	a := fixture(t, "go version go1.22 linux/amd64\ncpu: A | B\nBenchmarkPipe/a|b 3 1 ns/op\n")
	b := fixture(t, "Go version: go1.23\ngoos: linux\ngoarch: arm64\nGOMAXPROCS: 4\nBenchmarkPipe/a|b 1 1 ns/op\n")
	got := report(a, b)
	contains(t, got, "A &#124; B", "BenchmarkPipe/a&#124;b", "0.00% (same)")
	if strings.Count(got, "Warning: mismatch") != 2 || strings.Count(got, "Warning: missing") != 2 {
		t.Fatal(got)
	}
}

func TestBadInput(t *testing.T) {
	for _, s := range []string{"", "PASS", "BenchmarkX", "BenchmarkX 0 1 ns/op", "BenchmarkX bad 1 ns/op",
		"BenchmarkX 1 12", "BenchmarkX 1 12 13", "BenchmarkX 1 bad ns/op", "BenchmarkX 1 -1 ns/op", "BenchmarkX 1 NaN ns/op",
		"BenchmarkX 1 +Inf ns/op", "BenchmarkX 1 1 ns/op 2 ns/op", "BenchmarkX 1 1 ns/op\nFAIL",
		"cpu: A\ncpu: B\nBenchmarkX 1 1 ns/op"} {
		if _, err := parse(strings.NewReader(s)); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	if run(nil) == nil || run([]string{"testdata/before.txt", "testdata/missing.txt"}) == nil {
		t.Fatal("expected usage or file error")
	}
}

func TestGoScopeSamples(t *testing.T) {
	a, err := read("testdata/before.txt")
	if err != nil {
		t.Fatal(err)
	}
	b, err := read("testdata/after.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := report(a, b)
	contains(t, got, "BenchmarkAppend/make/n=1024-9", "BenchmarkCounter/P2/atomic-9",
		"5 | 2316 | 1918–2521 | 5 | 2147 | 2095–2590 | -7.30%",
		"5 | 195466675 | 182412906–203937848 | 5 | 201043338 | 196322835–202919959 | +2.85%")
	if strings.Contains(got, "Warning") || got != report(a, b) {
		t.Fatal(got)
	}
}
