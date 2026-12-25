// Command sqlpool separates database/sql acquisition from simulated execution.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"
)

const (
	callers = 16
	trials  = 5
	delay   = 3 * time.Millisecond
)

func timedService(ctx context.Context) error {
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type timing struct{ acquire, exec time.Duration }

func request(ctx context.Context, db *sql.DB) (t timing, err error) {
	start := time.Now()
	conn, err := db.Conn(ctx)
	t.acquire = time.Since(start)
	if err != nil {
		return t, fmt.Errorf("acquire: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()

	start = time.Now()
	result, err := conn.ExecContext(ctx, "SIMULATE")
	t.exec = time.Since(start)
	if err != nil {
		return t, fmt.Errorf("execute: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return t, err
	}
	if n != 1 {
		return t, fmt.Errorf("affected %d rows, want 1", n)
	}
	return t, nil
}

type sample struct {
	mean               timing
	wall, waitDuration time.Duration
	waitCount          int64
	inUse              int
}

func batch(ctx context.Context, limit int, service func(context.Context) error) (s sample, err error) {
	sim := &simulator{service: service}
	db := sim.pool(limit)
	defer func() { err = errors.Join(err, sim.shutdown(db)) }()
	gate := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(callers)
	done.Add(callers)
	var times [callers]timing
	var errs [callers]error
	for i := 0; i < callers; i++ {
		go func() {
			defer done.Done()
			ready.Done()
			<-gate
			times[i], errs[i] = request(ctx, db)
		}()
	}
	ready.Wait()
	before := db.Stats()
	start := time.Now()
	close(gate)
	done.Wait()
	s.wall = time.Since(start)
	after := db.Stats()
	s.waitCount = after.WaitCount - before.WaitCount
	s.waitDuration = after.WaitDuration - before.WaitDuration
	s.inUse = after.InUse
	if err := errors.Join(errs[:]...); err != nil {
		return s, err
	}
	if n := sim.calls.Load(); n != callers {
		return s, fmt.Errorf("driver entries=%d, want %d", n, callers)
	}
	for _, t := range times {
		s.mean.acquire += t.acquire
		s.mean.exec += t.exec
	}
	s.mean.acquire /= callers
	s.mean.exec /= callers
	return s, nil
}

func run(ctx context.Context) error {
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d callers=%d service=%s trials=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), callers, delay, trials)
	if err := probe(ctx); err != nil {
		return err
	}
	fmt.Println("probe: acquire deadline (0 driver entries), cancel inside driver, next request OK, InUse=0")
	fmt.Println("MaxOpen trial meanConn meanExec wall deltaWaitCount deltaWaitDuration InUse")
	for _, limit := range []int{1, 4, 16} {
		for i := 1; i <= trials; i++ {
			s, err := batch(ctx, limit, timedService)
			if err != nil {
				return fmt.Errorf("limit %d trial %d: %w", limit, i, err)
			}
			fmt.Printf("%d %d %s %s %s %d %s %d\n", limit, i, s.mean.acquire, s.mean.exec, s.wall, s.waitCount, s.waitDuration, s.inUse)
		}
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
