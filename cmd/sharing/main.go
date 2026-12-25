// Command sharing compares shared, adjacent and padded atomic counters.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

const (
	batchSize = 1_000_000
	trials    = 5
)

var layouts = [...]string{"shared", "adjacent", "padded"}

// Experimental spacing only. This does not request cache-line alignment.
type paddedCounter struct {
	value atomic.Int64
	_     [128 - unsafe.Sizeof(atomic.Int64{})]byte
}

type batch struct {
	gate          chan struct{}
	done          sync.WaitGroup
	slots         []*atomic.Int64
	stride, bytes uintptr
}

func share(n, workers, id int) int {
	count := n / workers
	if id < n%workers {
		count++
	}
	return count
}

// prepare returns only after every worker has signalled readiness.
func prepare(layout string, workers, n int) *batch {
	b := &batch{gate: make(chan struct{})}
	switch layout {
	case "shared":
		b.slots = []*atomic.Int64{new(atomic.Int64)}
		b.bytes = unsafe.Sizeof(atomic.Int64{})
	case "adjacent":
		counters := make([]atomic.Int64, workers)
		b.stride = unsafe.Sizeof(counters[0])
		for i := range counters {
			b.slots = append(b.slots, &counters[i])
		}
	case "padded":
		counters := make([]paddedCounter, workers)
		b.stride = unsafe.Sizeof(counters[0])
		for i := range counters {
			b.slots = append(b.slots, &counters[i].value)
		}
	default:
		panic("unknown layout")
	}
	if b.stride != 0 {
		b.bytes = uintptr(workers) * b.stride
	}

	var ready sync.WaitGroup
	ready.Add(workers)
	b.done.Add(workers)
	for i := 0; i < workers; i++ {
		counter := b.slots[i%len(b.slots)]
		count := share(n, workers, i)
		go func() {
			defer b.done.Done()
			ready.Done()
			<-b.gate
			for j := 0; j < count; j++ {
				counter.Add(1)
			}
		}()
	}
	ready.Wait()
	return b
}

func (b *batch) run() {
	close(b.gate)
	b.done.Wait()
}

// A shared batch has one slot, so that slot must contain the entire total.
func (b *batch) check(n int) error {
	var total int64
	for i, slot := range b.slots {
		got := slot.Load()
		if want := int64(share(n, len(b.slots), i)); got != want {
			return fmt.Errorf("slot %d: got %d, want %d", i, got, want)
		}
		total += got
	}
	if total != int64(n) {
		return fmt.Errorf("total: got %d, want %d", total, n)
	}
	return nil
}

func demo(workers, procs, n int) error {
	if (workers != 1 && workers != 8) || (procs != 1 && procs != 2 && procs != 4) || n < 0 || n > batchSize {
		return fmt.Errorf("want workers 1 or 8, procs 1, 2 or 4 and n in [0,%d]", batchSize)
	}
	previous := runtime.GOMAXPROCS(procs)
	defer runtime.GOMAXPROCS(previous)
	fmt.Printf("%s %s/%s GOMAXPROCS=%d workers=%d n=%d trials=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, procs, workers, n, trials)
	fmt.Println("layout   stride(B) counters(B)  ns/batch median [min,max]  inc/s median [min,max]")
	for _, layout := range layouts {
		var times [trials]time.Duration
		var b *batch
		for i := range times {
			b = prepare(layout, workers, n)
			start := time.Now()
			b.run()
			times[i] = time.Since(start)
			if err := b.check(n); err != nil {
				return fmt.Errorf("%s: %w", layout, err)
			}
		}
		slices.Sort(times[:])
		low, mid, high := times[0], times[trials/2], times[trials-1]
		rate := func(d time.Duration) string {
			if d <= 0 {
				return "n/a"
			}
			return fmt.Sprintf("%.0f", float64(n)/d.Seconds())
		}
		fmt.Printf("%-8s %9d %11d  %d [%d,%d]  %s [%s,%s]\n", layout, b.stride, b.bytes, mid, low, high, rate(mid), rate(high), rate(low))
	}
	return nil
}

func main() {
	workers := flag.Int("workers", 8, "workers (1 or 8)")
	procs := flag.Int("procs", 4, "GOMAXPROCS (1, 2 or 4)")
	n := flag.Int("n", batchSize, "total increments per batch (0 to 1000000)")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := demo(*workers, *procs, *n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
