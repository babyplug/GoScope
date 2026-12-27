// Command stockstream compares whole-array and incremental stock aggregation.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"
)

const stride = 4096

type metrics struct {
	elapsed                   time.Duration
	allocated, baseline, high uint64
	samples                   int
}

// Time and memory use separate passes. The memory pass measures reachable
// heap at aggregation checkpoints after GC, not a continuous high-water mark.
func measure(file *os.File, m method, want totals, probe bool) (metrics, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return metrics{}, err
	}
	var stats runtime.MemStats
	var x metrics
	var sample checkpoint
	if probe {
		sample = func(count int64) {
			if count%stride != 0 {
				return
			}
			runtime.GC()
			runtime.ReadMemStats(&stats)
			x.high = max(x.high, stats.HeapAlloc)
			x.samples++
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&stats)
	x.baseline = stats.HeapAlloc
	before := stats.TotalAlloc
	start := time.Now()
	got, err := m.run(file, sample)
	x.elapsed = time.Since(start)
	runtime.ReadMemStats(&stats)
	x.allocated = stats.TotalAlloc - before
	if err != nil {
		return metrics{}, err
	}
	if got != want {
		return metrics{}, fmt.Errorf("%s got %+v want %+v", m.name, got, want)
	}
	if probe && x.samples != records/stride {
		return metrics{}, fmt.Errorf("unexpected sample count %d", x.samples)
	}
	return x, nil
}

func replay(file *os.File, f fixture) error {
	if _, err := file.WriteAt([]byte("!"), f.badByte); err != nil {
		return err
	}
	fmt.Printf("malformed item=%d byte=%d (one-based)\n", badItem, f.badByte+1)
	for _, m := range methods {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		got, err := m.run(file, nil)
		var syntax *json.SyntaxError
		want := totals{}
		if m.name == "stream" {
			want = f.prefix
		}
		if !errors.As(err, &syntax) || got != want {
			return fmt.Errorf("%s unexpected replay %+v err=%v", m.name, got, err)
		}
		// Only the whole-array decoder reports a syntax offset relative
		// to the complete file. Token and Decode can use different offsets.
		if m.name == "full" && syntax.Offset != f.badByte+1 {
			return fmt.Errorf("syntax byte %d, injected at %d", syntax.Offset, f.badByte+1)
		}
		fmt.Printf("%s count=%d sum=%d lastID=%d error=%v\n", m.name, got.Count, got.Sum, got.LastID, err)
	}
	return nil
}

func run() error {
	file, err := os.CreateTemp("", "stock-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	f, err := generate(file)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	fmt.Printf("%s %s/%s P=%d bytes=%d count=%d sum=%d lastID=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), info.Size(), f.complete.Count, f.complete.Sum, f.complete.LastID)
	// Warm both paths, including file cache and JSON type metadata.
	for _, m := range methods {
		if _, err := measure(file, m, f.complete, false); err != nil {
			return err
		}
	}
	for trial := 0; trial < 5; trial++ {
		for j := range methods {
			m := methods[(j+trial)%len(methods)]
			timed, err := measure(file, m, f.complete, false)
			if err != nil {
				return err
			}
			mem, err := measure(file, m, f.complete, true)
			if err != nil {
				return err
			}
			fmt.Printf("trial=%d %s ms=%.3f allocated=%d baseline=%d high=%d delta=%d samples=%d\n",
				trial+1, m.name, float64(timed.elapsed)/1e6, timed.allocated, mem.baseline, mem.high, int64(mem.high)-int64(mem.baseline), mem.samples)
		}
	}
	return replay(file, f)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
