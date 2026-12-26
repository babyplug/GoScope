package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type state string

const (
	closed   state = "closed"
	open     state = "open"
	halfOpen state = "half-open"
)

var rejected = errors.New("rejected")

type config struct {
	threshold, quota int
	cooldown         time.Duration
}

type snapshot struct {
	state                       state
	epoch                       uint64
	failures, successes, active int
}

type breaker struct {
	mu      sync.Mutex
	cfg     config
	now     func() time.Time
	retryAt time.Time
	s       snapshot
}

func newBreaker(cfg config, now func() time.Time) (*breaker, error) {
	if cfg.threshold < 1 || cfg.quota < 1 || cfg.cooldown <= 0 || now == nil {
		return nil, errors.New("positive threshold, quota, cooldown and a clock required")
	}
	return &breaker{cfg: cfg, now: now, s: snapshot{state: closed}}, nil
}

func (b *breaker) view() snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.s
}

// Called under mu. Active probes still consume real capacity across epochs.
func (b *breaker) transition(next state) {
	b.s.state = next
	b.s.epoch++
	b.s.failures, b.s.successes = 0, 0
	if next == open {
		b.retryAt = b.now().Add(b.cfg.cooldown)
	}
}

type ticket struct {
	epoch uint64
	probe bool
}

func (b *breaker) admit(ctx context.Context) (ticket, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return ticket{}, err
	}
	if b.s.state == open {
		if b.now().Before(b.retryAt) {
			return ticket{}, rejected
		}
		b.transition(halfOpen)
	}
	t := ticket{epoch: b.s.epoch, probe: b.s.state == halfOpen}
	if t.probe {
		if b.s.active >= b.cfg.quota {
			return ticket{}, rejected
		}
		b.s.active++
	}
	return t, nil
}

type outcome int

const (
	failure outcome = iota
	success
	neutral
)

func (b *breaker) finish(t ticket, result outcome) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if t.probe {
		b.s.active--
	}
	if t.epoch != b.s.epoch || result == neutral {
		return
	}
	if t.probe {
		if result == failure {
			b.transition(open)
			return
		}
		b.s.successes++
		if b.s.successes == b.cfg.quota {
			b.transition(closed)
		}
		return
	}
	if result == success {
		b.s.failures = 0
		return
	}
	b.s.failures++
	if b.s.failures == b.cfg.threshold {
		b.transition(open)
	}
}

func (b *breaker) call(ctx context.Context, upstream func(context.Context) error) error {
	t, err := b.admit(ctx)
	if err != nil {
		return err
	}
	// Panic propagates after releasing the slot and recording failure.
	result := failure
	defer func() { b.finish(t, result) }()
	err = upstream(ctx)
	if err == nil {
		result = success
	} else if cause := ctx.Err(); cause != nil && errors.Is(err, cause) {
		result = neutral
	}
	return err
}
