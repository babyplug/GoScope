// Command cpuprof contrasts parsing a report on every request with parsing once.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

const maxRequests = 2_000_000

// StopCPUProfile waits for pending writes. Flush after Stop and before Close
// to surface buffered write errors even though Stop has no error return.
func profile(path string, work func() error) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
		if err != nil {
			err = errors.Join(err, os.Remove(path))
		}
	}()
	w := bufio.NewWriter(f)
	if err := pprof.StartCPUProfile(w); err != nil {
		return err
	}
	defer func() {
		pprof.StopCPUProfile()
		err = errors.Join(err, w.Flush())
	}()
	return work()
}

func run(mode, path string, n int) error {
	if n < 1 || n > maxRequests {
		return fmt.Errorf("-n must be between 1 and %d", maxRequests)
	}
	modes := []string{mode}
	if mode == "both" {
		if path != "" {
			return errors.New("-cpuprofile requires -mode each or -mode once")
		}
		modes = []string{"each", "once"}
	}
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d items=%d bytes/response=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), len(input.Items), len(expected))
	for _, variant := range modes {
		parsed, err := prepare(variant)
		if err != nil {
			return err
		}
		var total int64
		work := func() error {
			var runErr error
			total, runErr = requests(parsed, n)
			return runErr
		}
		if path != "" {
			err = profile(path, work)
		} else {
			err = work()
		}
		if err != nil {
			return fmt.Errorf("%s: %w", variant, err)
		}
		fmt.Printf("mode=%s verified=%d bytes=%d profile=%q\n", variant, n, total, path)
	}
	return nil
}

func main() {
	mode := flag.String("mode", "both", "parse each request (each), reuse (once), or compare (both)")
	path := flag.String("cpuprofile", "", "new CPU profile file for a single mode")
	n := flag.Int("n", 1000, "requests per mode (1 to 2000000)")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*mode, *path, *n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
