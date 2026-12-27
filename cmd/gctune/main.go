// Command gctune runs fixed GC workloads in isolated, sequential processes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const trials = 5

var levels = []int{50, 100, 200}

func validate(r result, gc int, mode string) error {
	const count = slots + rounds
	if r.Mode != mode || r.GOGC != gc || r.Limit != memoryLimit || r.Procs != procs {
		return fmt.Errorf("unexpected child configuration: %+v", r)
	}
	if r.LiveBytes != slots*blockSize || r.Checksum != count*(count+1)/2 {
		return fmt.Errorf("invalid live bytes or checksum: %+v", r)
	}
	switch mode {
	case timed:
		if r.Elapsed <= 0 || r.Samples != 0 || r.MaxHeapAlloc != 0 || r.TotalAlloc < rounds*blockSize {
			return fmt.Errorf("invalid timing result: %+v", r)
		}
	case sampled:
		if r.Samples != 1+rounds/every || r.MaxHeapAlloc == 0 || r.Elapsed != 0 {
			return fmt.Errorf("invalid sampling result: %+v", r)
		}
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
	return nil
}

func child(ctx context.Context, exe string, gc int, mode string) (result, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-child", mode)
	// Last value wins for duplicate environment keys. The parent stays unchanged.
	cmd.Env = append(os.Environ(), fmt.Sprintf("GOGC=%d", gc), fmt.Sprintf("GOMEMLIMIT=%d", memoryLimit), fmt.Sprintf("GOMAXPROCS=%d", procs))
	raw, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return result{}, ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return result{}, fmt.Errorf("%w: %s", err, exit.Stderr)
		}
		return result{}, err
	}
	var r result
	if err := json.Unmarshal(raw, &r); err != nil {
		return result{}, fmt.Errorf("decode child: %w", err)
	}
	return r, validate(r, gc, mode)
}

func compare(ctx context.Context, exe string) error {
	fmt.Printf("%s %s/%s NumCPU=%d child GOMAXPROCS=%d GOMEMLIMIT=%d B trials=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), procs, memoryLimit, trials)
	fmt.Printf("slots=%d blockBytes=%d replacements=%d sampleEvery=%d\n", slots, blockSize, rounds, every)
	fmt.Println("GOGC trial liveB checksum blocks/s NumGC_delta TotalAlloc_delta_B PauseTotalNs_delta samples sampledMaxHeapAlloc_B")
	for t := 0; t < trials; t++ {
		for i := range levels {
			gc := levels[(i+t)%len(levels)]
			a, err := child(ctx, exe, gc, timed)
			if err != nil {
				return fmt.Errorf("GOGC=%d trial=%d timed: %w", gc, t+1, err)
			}
			b, err := child(ctx, exe, gc, sampled)
			if err != nil {
				return fmt.Errorf("GOGC=%d trial=%d sampled: %w", gc, t+1, err)
			}
			fmt.Printf("%d %d %d %d %.1f %d %d %d %d %d\n", gc, t+1, a.LiveBytes, a.Checksum, rounds/a.Elapsed.Seconds(), a.NumGC, a.TotalAlloc, a.PauseTotalNs, b.Samples, b.MaxHeapAlloc)
		}
	}
	return nil
}

func run() error {
	if len(os.Args) == 3 && os.Args[1] == "-child" {
		r, err := measure(os.Args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	if len(os.Args) != 1 {
		return errors.New("usage: gctune")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return compare(ctx, exe)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
