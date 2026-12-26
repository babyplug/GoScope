// Command batch compares local sparse and bursty price requests.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

var defaults = config{32, 2, 6 * time.Millisecond, time.Second}

func prices(_ context.Context, in []request) ([]response, error) {
	rows := make([]response, len(in))
	for i, r := range in {
		rows[len(in)-1-i] = response{id: r.id, price: 100 + int(r.sku[0])}
	}
	return rows, nil
}

func synthetic(ctx context.Context, in []request) ([]response, error) {
	timer := time.NewTimer(time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return prices(ctx, in)
	}
}

type metrics struct {
	batches                    int
	mean                       float64
	p50, p95, maxWait, service time.Duration
}

func measure(burst int) (metrics, error) {
	b, err := newBatcher(defaults, wall{}, synthetic)
	if err != nil {
		return metrics{}, err
	}
	defer b.close()
	var tickets []*ticket
	for i := range 64 {
		if i > 0 && i%burst == 0 {
			time.Sleep(10 * time.Millisecond)
		}
		t, err := b.submit(string(rune('A' + i%4)))
		if err != nil {
			return metrics{}, err
		}
		tickets = append(tickets, t)
	}
	var waits, services []time.Duration
	seen := map[uint64]int{}
	for _, t := range tickets {
		r := <-t.done
		if r.err != nil || r.id != t.req.id || r.price != 100+int(t.req.sku[0]) {
			return metrics{}, fmt.Errorf("bad result %+v", r)
		}
		waits = append(waits, r.wait)
		if seen[r.batch] == 0 {
			services = append(services, r.service)
		}
		seen[r.batch]++
	}
	slices.Sort(waits)
	slices.Sort(services)
	n := len(waits)
	return metrics{len(seen), float64(n) / float64(len(seen)), waits[(50*n-1)/100], waits[(95*n-1)/100], waits[n-1], services[(len(services)-1)/2]}, nil
}

func summary[T int | float64 | time.Duration](v []T) string {
	slices.Sort(v)
	return fmt.Sprintf("%v [%v,%v]", v[len(v)/2], v[0], v[len(v)-1])
}

func run() error {
	fmt.Printf("%s %s/%s P=%d | 64 offers, size=%d slots=%d wait=%s service timer=1ms | 5 trials median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), defaults.size, defaults.slots, defaults.wait)
	for _, burst := range []int{1, 32} {
		var counts []int
		var sizes []float64
		var a, b, c, d []time.Duration
		for range 5 {
			m, err := measure(burst)
			if err != nil {
				return err
			}
			counts = append(counts, m.batches)
			sizes = append(sizes, m.mean)
			a = append(a, m.p50.Round(time.Microsecond))
			b = append(b, m.p95.Round(time.Microsecond))
			c = append(c, m.maxWait.Round(time.Microsecond))
			d = append(d, m.service.Round(time.Microsecond))
		}
		fmt.Printf("burst=%d gap=10ms batches=%s mean size=%s\n", burst, summary(counts), summary(sizes))
		fmt.Printf("  wait per request p50=%s p95=%s max=%s\n  service per batch p50=%s\n", summary(a), summary(b), summary(c), summary(d))
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
