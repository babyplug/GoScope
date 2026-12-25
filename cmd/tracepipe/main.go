// Command tracepipe moves the same simulated delay between pipeline stages.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/trace"
	"slices"
	"time"
)

const trials = 5

// O_EXCL protects existing traces. Flush also reports buffered write errors
// because runtime/trace does not return the writer's error from Stop.
func record(path string, run func() error) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	if err := trace.Start(w); err != nil {
		return err
	}
	defer func() {
		trace.Stop()
		err = errors.Join(err, w.Flush())
	}()
	return run()
}

type sample struct {
	wall time.Duration
	sum  int
}

func measure(slow, path string) (s sample, err error) {
	if slow != slowWorker && slow != slowCollector {
		return s, fmt.Errorf("choose worker or collector for one run")
	}
	run := func() error {
		start := time.Now()
		results := pipeline(slow)
		s.wall = time.Since(start)
		var checkErr error
		s.sum, checkErr = verify(results)
		return checkErr
	}
	if path != "" {
		err = record(path, run)
	} else {
		err = run()
	}
	return s, err
}

func run(slow, path string) error {
	if path != "" && slow == "both" {
		return errors.New("-trace requires -slow worker or -slow collector")
	}
	modes := []string{slow}
	if slow == "both" {
		modes = []string{slowWorker, slowCollector}
	}
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d workers=%d jobs=%d delay=%s unbuffered\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), workers, jobs, delay)
	for _, mode := range modes {
		if path != "" {
			s, err := measure(mode, path)
			if err != nil {
				return err
			}
			fmt.Printf("trace=%q slow=%s verified=%d checksum=%d instrumentedWall=%s (diagnostic only)\n", path, mode, jobs, s.sum, s.wall)
			return nil
		}
		var walls [trials]time.Duration
		for i := range walls {
			s, err := measure(mode, "")
			if err != nil {
				return err
			}
			walls[i] = s.wall
			fmt.Printf("untraced slow=%s trial=%d verified=%d checksum=%d wall=%s\n", mode, i+1, jobs, s.sum, s.wall)
		}
		slices.Sort(walls[:])
		fmt.Printf("untraced slow=%s wall median=%s range=[%s, %s]\n", mode, walls[trials/2], walls[0], walls[trials-1])
	}
	return nil
}

func main() {
	slow := flag.String("slow", "both", "slow stage: worker, collector or both")
	path := flag.String("trace", "", "new trace file for a single slow stage (one diagnostic run)")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*slow, *path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
