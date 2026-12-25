// Command backpressure compares waiting and immediate rejection for the same burst.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"time"
)

const (
	burst   = 96
	service = 2 * time.Millisecond
	trials  = 5
)

func process(ctx context.Context, _ int) bool {
	timer := time.NewTimer(service)
	defer timer.Stop()
	return await(ctx, timer.C)
}

func await(ctx context.Context, tick <-chan time.Time) bool {
	select {
	case <-ctx.Done():
		return false
	case <-tick:
		return true
	}
}

// Nearest rank on one trial's successful jobs.
func percentiles(d []time.Duration) string {
	if len(d) == 0 {
		return "N/A"
	}
	slices.Sort(d)
	at := func(p int) time.Duration { return d[(len(d)*p-1)/100] }
	return fmt.Sprintf("%s/%s", at(50), at(95))
}

func (r report) latency() string {
	var send, queue, total []time.Duration
	for _, s := range r.successes {
		send = append(send, s.send)
		queue = append(queue, s.queue)
		total = append(total, s.total)
	}
	return fmt.Sprintf("n=%d send=%s queue=%s total=%s", len(total), percentiles(send), percentiles(queue), percentiles(total))
}

func main() {
	fmt.Printf("%s %s/%s CPUs=%d GOMAXPROCS=%d workers=%d burst=%d service=%s trials=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), workers, burst, service, trials)
	fmt.Println("before/after = canceled before/after admission. Latencies = successful jobs only, p50/p95.")
	for _, mode := range []policy{wait, reject} {
		for _, capacity := range []int{0, 8, 64} {
			for t := 1; t <= trials; t++ {
				p := newPool(capacity, process)
				start := time.Now()
				for i := 0; i < burst; i++ {
					p.offer(context.Background(), mode)
				}
				r, err := p.finish(start)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Printf("mode=%s cap=%d trial=%d offered=%d accepted=%d rejected=%d completed=%d before=%d after=%d wall=%s jobs/s=%.1f %s\n", mode, capacity, t, r.offered, r.accepted, r.rejected, len(r.successes), r.before, r.after, r.wall, float64(len(r.successes))/r.wall.Seconds(), r.latency())
			}
		}
	}
}
