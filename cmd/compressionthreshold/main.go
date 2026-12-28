package main

import (
	"compress/gzip"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

const (
	rounds = 5
	batch  = 64
)

type method struct {
	name  string
	level int
}

var methods = []method{{"plain", identity}, {"speed", gzip.BestSpeed}, {"default", gzip.DefaultCompression}, {"best", gzip.BestCompression}}

type sample struct {
	bytes     int
	wall, cpu float64 // microseconds per body
	cpuOK     bool
}

func measure(src []byte, level int) (sample, error) {
	bodies := make([][]byte, batch)
	before, ok := processCPU()
	start := time.Now()
	for i := range bodies {
		body, err := encode(src, level)
		if err != nil {
			return sample{}, err
		}
		bodies[i] = body
	}
	elapsed := time.Since(start)
	after, available := processCPU()
	s := sample{len(bodies[0]), float64(elapsed) / batch / 1000, float64(after-before) / batch / 1000, ok && available && after >= before}
	for _, body := range bodies {
		if len(body) != s.bytes {
			return sample{}, fmt.Errorf("encoded length changed")
		}
		if err := verify(src, body, level); err != nil {
			return sample{}, err
		}
	}
	return s, nil
}

type summary struct {
	bytes     int
	wall, cpu [rounds]float64
	cpuOK     bool
}

func collect(src []byte) ([]summary, error) {
	results := make([]summary, len(methods))
	for r := range rounds {
		// Rotate the starting method so plain does not always go first.
		for j := range methods {
			i := (r + j) % len(methods)
			s, err := measure(src, methods[i].level)
			if err != nil {
				return nil, err
			}
			t := &results[i]
			if r > 0 && t.bytes != s.bytes {
				return nil, fmt.Errorf("inconsistent size across rounds")
			}
			t.bytes = s.bytes
			t.wall[r], t.cpu[r] = s.wall, s.cpu
			t.cpuOK = (r == 0 || t.cpuOK) && s.cpuOK
		}
	}
	for i := range results {
		slices.Sort(results[i].wall[:])
		slices.Sort(results[i].cpu[:])
	}
	return results, nil
}

func stats(a [rounds]float64) string {
	return fmt.Sprintf("%.3f[%.3f,%.3f]", a[rounds/2], a[0], a[rounds-1])
}

// Decimal Mbps equals bits per microsecond. Model serial encoding then
// body transfer; bandwidth is positive. No decode, latency or headers.
func transferUS(n int, mbps float64) float64 { return 8 * float64(n) / mbps }

// Return the bandwidths at which this method beats plain in the model.
// Exact ties are excluded. A negative delta can be measurement noise.
func wins(saved int, extraUS float64) string {
	if extraUS == 0 {
		if saved > 0 {
			return "all"
		}
		return "none"
	}
	if extraUS > 0 {
		if saved <= 0 {
			return "none"
		}
		return fmt.Sprintf("<%.3f", 8*float64(saved)/extraUS)
	}
	if saved >= 0 {
		return "all"
	}
	return fmt.Sprintf(">%.3f", 8*float64(saved)/extraUS)
}

func run() error {
	fmt.Printf("%s %s/%s P=%d seed=%d rounds=%d batch=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), seed, rounds, batch)
	fmt.Println("shape input method bytes elapsed_us_med[min,max] process_cpu_us_med[min,max] win_Mbps model_us_transfer/total@1 @10 @100")
	for _, shape := range []string{"repeat", "random"} {
		for _, size := range []int{128, 4096, maxSize} {
			src, err := payload(size, shape == "random")
			if err != nil {
				return err
			}
			results, err := collect(src)
			if err != nil {
				return err
			}
			for i, s := range results {
				wall := s.wall[rounds/2]
				limit := "base"
				if i != 0 {
					limit = wins(size-s.bytes, wall-results[0].wall[rounds/2])
				}
				cpu := "n/a"
				if s.cpuOK {
					cpu = stats(s.cpu)
				}
				fmt.Printf("%s %d %s %d %s %s %s", shape, size, methods[i].name, s.bytes, stats(s.wall), cpu, limit)
				for _, rate := range []float64{1, 10, 100} {
					wire := transferUS(s.bytes, rate)
					fmt.Printf(" %.2f/%.2f", wire, wall+wire)
				}
				fmt.Println()
			}
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
