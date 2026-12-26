// Command breaker exercises a local dependency using a manually advanced clock.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

var unavailable = errors.New("unavailable")

// Every caller signals either entry or rejection. Hold admitted calls until
// every admission decision is observable, then release and join the cohort.
func burst(b *breaker, n int) (snapshot, int, int) {
	events := make(chan bool, n)
	release := make(chan struct{})
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := b.call(context.Background(), func(context.Context) error {
				events <- true
				<-release
				return nil
			})
			if err != nil {
				events <- false
			}
		}()
	}
	entered := 0
	for range n {
		if <-events {
			entered++
		}
	}
	held := b.view()
	close(release)
	wg.Wait()
	return held, entered, n - entered
}

func demo(w io.Writer, quota int) error {
	if quota < 1 || quota > 32 {
		return errors.New("-probes must be between 1 and 32")
	}
	const cooldown = 5 * time.Second
	var elapsed time.Duration
	b, err := newBreaker(config{threshold: 3, quota: quota, cooldown: cooldown}, func() time.Time { return time.Unix(0, 0).Add(elapsed) })
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "logical time | threshold=3 cooldown=%s quota=%d success target=%d\n", cooldown, quota, quota)
	show := func(label string, s snapshot) {
		fmt.Fprintf(w, "%6s %-22s %-9s epoch=%d failures=%d successes=%d active=%d\n", elapsed, label, s.state, s.epoch, s.failures, s.successes, s.active)
	}
	calls, denied := 0, 0
	send := func(upstreamErr error) {
		err := b.call(context.Background(), func(context.Context) error { calls++; return upstreamErr })
		label := "ok"
		if err != nil {
			label = err.Error()
		}
		if err == rejected {
			denied++
		}
		show(label, b.view())
	}
	send(nil)
	for range 3 {
		send(unavailable)
	}
	elapsed = cooldown - time.Millisecond
	send(nil)
	elapsed = cooldown
	err = b.call(context.Background(), func(context.Context) error {
		calls++
		show("probe started", b.view())
		return unavailable
	})
	if err != unavailable {
		return fmt.Errorf("expected failed probe, got %v", err)
	}
	show("probe failed", b.view())
	send(nil)
	elapsed += cooldown
	held, entered, blocked := burst(b, quota*2)
	show("burst held", held)
	show("burst completed", b.view())
	fmt.Fprintf(w, "burst offered=%d admitted=%d rejected=%d\n", quota*2, entered, blocked)
	calls += entered
	denied += blocked
	send(nil)
	fmt.Fprintf(w, "upstream=%d rejected=%d\n", calls, denied)
	if held.state != halfOpen || held.active != quota || entered != quota || b.view().state != closed || b.view().active != 0 || calls != 6+quota || denied != 2+quota {
		return errors.New("unexpected admission or recovery")
	}
	return nil
}

func main() {
	quota := flag.Int("probes", 2, "maximum concurrent probes and successes needed to recover (1..32)")
	flag.Parse()
	if err := demo(os.Stdout, *quota); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
