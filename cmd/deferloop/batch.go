package main

import (
	"errors"
	"fmt"
)

var errProcess = errors.New("injected processing failure")

// Each sequential batch owns one meter. IDs start at 1. A zero failAt
// means success, otherwise processing fails after opening that ID.
type meter struct {
	failAt    int
	opened    int
	completed int
	peak      int
	closedIDs []int
}

func (m *meter) live() int { return m.opened - len(m.closedIDs) }

type resource struct {
	id int
	m  *meter
}

func (m *meter) open() resource {
	m.opened++
	m.peak = max(m.peak, m.live())
	return resource{id: m.opened, m: m}
}

func (r resource) process() error {
	if r.id == r.m.failAt {
		return fmt.Errorf("item %d: %w", r.id, errProcess)
	}
	r.m.completed++
	return nil
}

// Record every call, including duplicates, so a repeated close cannot hide
// a missing one behind matching totals.
func (r resource) Close() {
	r.m.closedIDs = append(r.m.closedIDs, r.id)
}

// Intentionally retains every resource until the batch returns.
func outer(m *meter, n int) error {
	for range n {
		r := m.open()
		defer r.Close()
		if err := r.process(); err != nil {
			return err
		}
	}
	return nil
}

func one(m *meter) error {
	r := m.open()
	defer r.Close()
	return r.process()
}

func perItem(m *meter, n int) error {
	for range n {
		if err := one(m); err != nil {
			return err
		}
	}
	return nil
}
