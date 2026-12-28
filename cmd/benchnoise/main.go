// Command benchnoise runs independent samples of one Go benchmark.
// Run from the module root with GOMAXPROCS=1.
package main

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const repetitions = 5

type trial struct{ phase, order, side, method string }

func (t trial) file() string { return t.phase + "-" + t.order + "-" + t.side + ".txt" }

func schedule() []trial {
	var trials []trial
	for _, phase := range []string{"control", "compare"} {
		for range repetitions {
			for _, order := range []string{"AB", "BA"} {
				for _, label := range order {
					side := string(label)
					method := side
					if phase == "control" {
						method = "A"
					}
					trials = append(trials, trial{phase, order, side, method})
				}
			}
		}
	}
	return trials
}

// Extract one standard -benchmem observation without changing its name,
// iteration count or measurements. The runner pins P=1 (no -N suffix).
func observation(raw string) (string, error) {
	var row string
	for _, line := range strings.Split(raw, "\n") {
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		f := strings.Fields(line)
		if row != "" || len(f) != 8 || f[0] != "BenchmarkOrders" || f[3] != "ns/op" || f[5] != "B/op" || f[7] != "allocs/op" {
			return "", fmt.Errorf("unexpected benchmark line %q", line)
		}
		if n, err := strconv.Atoi(f[1]); err != nil || n <= 0 {
			return "", fmt.Errorf("bad iteration count %q", f[1])
		}
		for _, pos := range []int{2, 4, 6} {
			x, err := strconv.ParseFloat(f[pos], 64)
			if err != nil || x < 0 || math.IsNaN(x) || math.IsInf(x, 0) {
				return "", fmt.Errorf("bad measurement %q", f[pos])
			}
		}
		row = strings.TrimSpace(line)
	}
	if row == "" {
		return "", fmt.Errorf("no benchmark result in %q", raw)
	}
	return row, nil
}

func gather(sample func(string) (string, error)) (map[string]*bytes.Buffer, error) {
	logs := make(map[string]*bytes.Buffer)
	for i, t := range schedule() {
		raw, err := sample(t.method)
		if err != nil {
			return nil, fmt.Errorf("sample %d %v: %w", i+1, t, err)
		}
		row, err := observation(raw)
		if err != nil {
			return nil, err
		}
		name := t.file()
		if logs[name] == nil {
			buf := new(bytes.Buffer)
			fmt.Fprintf(buf, "goversion: %s\ngomaxprocs: 1\n", runtime.Version())
			for _, line := range strings.Split(raw, "\n") {
				key, _, _ := strings.Cut(line, ":")
				switch key {
				case "goos", "goarch", "pkg", "cpu":
					fmt.Fprintln(buf, strings.TrimSpace(line))
				}
			}
			logs[name] = buf
		}
		fmt.Fprintln(logs[name], row)
	}
	return logs, nil
}

func run(dest string) error {
	if runtime.GOMAXPROCS(0) != 1 {
		return fmt.Errorf("set GOMAXPROCS=1")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("choose a new output directory: %s", dest)
	}
	tmp, err := os.MkdirTemp("", "benchnoise-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "orders.test")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "test", "-c", "-o", bin, "./cmd/benchnoise")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return err
	}
	logs, err := gather(func(method string) (string, error) {
		cmd := exec.CommandContext(ctx, bin, "-test.run=^$", "-test.bench=^BenchmarkOrders$", "-test.benchmem", "-test.benchtime=150ms", "-test.count=1")
		cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "G58_METHOD="+method)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("%w: %s", err, out)
		}
		return string(out), nil
	})
	if err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0755); err != nil {
		return err
	}
	for name, log := range logs {
		if err := os.WriteFile(filepath.Join(dest, name), log.Bytes(), 0644); err != nil {
			return err
		}
	}
	fmt.Printf("%d samples, %d files in %s\n", len(schedule()), len(logs), dest)
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: GOMAXPROCS=1 go run ./cmd/benchnoise NEW_DIR")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
