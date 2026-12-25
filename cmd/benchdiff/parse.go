package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

type benchmark struct{ pkg, name string }

type input struct {
	env map[string]string
	// Each result line contributes one observation per unit, regardless of b.N.
	samples map[benchmark]map[string][]float64
}

var fields = []string{"goversion", "goos", "goarch", "cpu", "gomaxprocs"}

func (in input) set(key, value string) error {
	if old := in.env[key]; old != "" && old != value {
		return fmt.Errorf("conflicting %s values %q and %q", key, old, value)
	}
	in.env[key] = value
	return nil
}

// A file may contain several packages but must describe one environment.
func (in input) version(s string) error {
	last := strings.LastIndexByte(s, ' ')
	if last < 0 {
		return in.set("goversion", s)
	}
	osName, arch, ok := strings.Cut(s[last+1:], "/")
	if !ok {
		return in.set("goversion", s)
	}
	if err := in.set("goos", osName); err != nil {
		return err
	}
	if err := in.set("goarch", arch); err != nil {
		return err
	}
	return in.set("goversion", strings.TrimSpace(s[:last]))
}

func (in input) row(pkg string, f []string) error {
	if len(f) < 4 || len(f)%2 != 0 {
		return fmt.Errorf("expected benchmark name, iterations and value/unit pairs")
	}
	n, err := strconv.ParseUint(f[1], 10, 64)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid iteration count %q", f[1])
	}
	id := benchmark{pkg, f[0]}
	if in.samples[id] == nil {
		in.samples[id] = make(map[string][]float64)
	}
	seen := make(map[string]bool)
	for i := 2; i < len(f); i += 2 {
		v, err := strconv.ParseFloat(f[i], 64)
		unit := f[i+1]
		if err != nil || v < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
			return fmt.Errorf("invalid measurement %q", f[i])
		}
		if _, err := strconv.ParseFloat(unit, 64); err == nil {
			return fmt.Errorf("expected unit, got %q", unit)
		}
		if seen[unit] {
			return fmt.Errorf("duplicate unit %q", unit)
		}
		seen[unit] = true
		in.samples[id][unit] = append(in.samples[id][unit], v)
	}
	return nil
}

func parse(r io.Reader) (input, error) {
	in := input{make(map[string]string), make(map[benchmark]map[string][]float64)}
	sc := bufio.NewScanner(r)
	var pkg string
	for line := 1; sc.Scan(); line++ {
		s := strings.TrimSpace(sc.Text())
		var err error
		switch {
		case strings.HasPrefix(s, "Benchmark"):
			err = in.row(pkg, strings.Fields(s))
		case strings.HasPrefix(s, "FAIL") || strings.HasPrefix(s, "--- FAIL"):
			err = fmt.Errorf("failed benchmark run")
		case strings.HasPrefix(s, "go version "):
			err = in.version(strings.TrimSpace(strings.TrimPrefix(s, "go version ")))
		default:
			k, v, ok := strings.Cut(s, ":")
			if !ok {
				continue // PASS, ok, blank lines and other go test output
			}
			v = strings.TrimSpace(v)
			k = strings.ToLower(strings.TrimSpace(k))
			switch k {
			case "pkg":
				pkg = v
			case "go version", "goversion", "go":
				err = in.set("goversion", v)
			case "goos", "goarch", "cpu", "gomaxprocs":
				err = in.set(k, v)
			}
		}
		if err != nil {
			return input{}, fmt.Errorf("line %d: %w", line, err)
		}
	}
	if err := sc.Err(); err != nil {
		return input{}, err
	}
	if len(in.samples) == 0 {
		return input{}, fmt.Errorf("no benchmark results")
	}
	return in, nil
}
