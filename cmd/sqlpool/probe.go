package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A held lease prevents the second caller reaching ExecContext regardless
// of scheduling. Keep the lease until the second caller has returned.
func probe(ctx context.Context) (err error) {
	entered := make(chan struct{})
	var first sync.Once
	release := make(chan struct{})
	sim := &simulator{service: func(ctx context.Context) error {
		first.Do(func() { close(entered) })
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
			return nil
		}
	}}
	db := sim.pool(1)
	defer func() { err = errors.Join(err, sim.shutdown(db)) }()
	held, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	deadline, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	_, blocked := request(deadline, db)
	stop()
	if err := held.Close(); err != nil {
		return err
	}
	if !errors.Is(blocked, context.DeadlineExceeded) || sim.calls.Load() != 0 || db.Stats().InUse != 0 {
		return fmt.Errorf("expected deadline before execution, got %v, calls=%d InUse=%d", blocked, sim.calls.Load(), db.Stats().InUse)
	}

	active, cancel := context.WithCancel(ctx)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		_, err := request(active, db)
		finished <- err
	}()
	select {
	case <-entered:
		cancel()
	case err := <-finished:
		return fmt.Errorf("request ended before driver signal: %v", err)
	}
	canceled := <-finished
	if !errors.Is(canceled, context.Canceled) || sim.calls.Load() != 1 || db.Stats().InUse != 0 {
		return fmt.Errorf("expected driver cancellation, got %v, calls=%d InUse=%d", canceled, sim.calls.Load(), db.Stats().InUse)
	}

	close(release)
	if _, err := request(ctx, db); err != nil {
		return fmt.Errorf("recovery: %w", err)
	}
	if sim.calls.Load() != 2 {
		return fmt.Errorf("expected two driver entries, got %d", sim.calls.Load())
	}
	return nil
}
