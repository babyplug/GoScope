// Command contention compares two critical sections with identical work.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"time"
)

var modes = []struct {
	name  string
	apply variant
}{
	{"inside", (*batch).inside},
	{"outside", (*batch).outside},
}

func reference(in []row) result {
	r := result{output: make([]row, len(in))}
	for i, x := range in {
		r.record(i, smooth(x))
	}
	return r
}

func check(got, want result) error {
	if got.count != want.count || got.sum != want.sum || !slices.Equal(got.output, want.output) {
		return fmt.Errorf("output differs from serial reference (count=%d sum=%d)", got.count, got.sum)
	}
	return nil
}

func timing(in []row, want result) error {
	const trials = 5
	var times [2][trials]time.Duration
	for trial := range trials {
		for j := range modes {
			i := (trial + j) % len(modes)
			start := time.Now()
			got := process(in, workers, modes[i].apply)
			times[i][trial] = time.Since(start)
			if err := check(got, want); err != nil {
				return err
			}
		}
	}
	for i, m := range modes {
		t := times[i][:]
		slices.Sort(t)
		fmt.Printf("%s median=%v range=[%v,%v] trials=%d\n", m.name, t[trials/2], t[0], t[trials-1], trials)
	}
	return nil
}

// One kind and one variant per process. Profiles accumulate even after disabling.
func collect(in []row, apply variant, kind string) result {
	if kind == "mutex" {
		old := runtime.SetMutexProfileFraction(1)
		defer runtime.SetMutexProfileFraction(old)
	} else {
		runtime.SetBlockProfileRate(1)
		defer runtime.SetBlockProfileRate(0)
	}
	return process(in, workers, apply)
}

func run(mode, kind, out string) error {
	timed := mode == "" && kind == "" && out == ""
	var apply variant
	for _, m := range modes {
		if mode == m.name {
			apply = m.apply
		}
	}
	if !timed && (apply == nil || (kind != "mutex" && kind != "block") || out == "") {
		return fmt.Errorf("use no flags for timing or supply -mode inside|outside -profile mutex|block -out FILE")
	}
	in := dataset(rows)
	want := reference(in)
	if timed {
		if err := timing(in, want); err != nil {
			return err
		}
	} else {
		if err := check(collect(in, apply, kind), want); err != nil {
			return err
		}
		if err := save(kind, out); err != nil {
			return err
		}
		fmt.Printf("%s %s rate=1 file=%s\n", mode, kind, out)
	}
	fmt.Printf("matched serial output count=%d sum=%d (center pixels)\n", want.count, want.sum)
	return nil
}

func save(kind, out string) error {
	f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = pprof.Lookup(kind).WriteTo(f, 0)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func main() {
	mode := flag.String("mode", "", "profile variant: inside or outside")
	kind := flag.String("profile", "", "mutex or block")
	out := flag.String("out", "", "new profile file")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	fmt.Printf("%s %s/%s GOMAXPROCS=%d workers=%d rows=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), workers, rows)
	if err := run(*mode, *kind, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
