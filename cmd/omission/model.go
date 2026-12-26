package main

import (
	"errors"
	"slices"
)

// All timestamps are logical milliseconds. IDs are zero-based schedule slots.
type config struct {
	offers, interval, service int
	pauseAt, pauseFor         int
	capacity                  int // open-loop outstanding limit, including the active job
}

var standard = config{offers: 1000, interval: 10, service: 5, pauseAt: 2000, pauseFor: 500, capacity: 64}

type mode string

const (
	closed mode = "closed"
	open   mode = "open"
)

type event struct {
	id, due, sent, start, done int
	missed                     string
}

// A job ending exactly at the pause boundary is already complete.
// If interrupted after starting, it resumes with its remaining work.
func (c config) serve(ready int) (int, int) {
	start := ready
	if ready >= c.pauseAt && ready < c.pauseAt+c.pauseFor {
		start = c.pauseAt + c.pauseFor
	}
	done := start + c.service
	if start < c.pauseAt && done > c.pauseAt {
		done += c.pauseFor
	}
	return start, done
}

func simulate(c config, m mode) ([]event, error) {
	if m != closed && m != open {
		return nil, errors.New("unknown caller")
	}
	if c.offers < 0 || c.offers > 10000 || c.interval < 1 || c.interval > 60000 || c.service < 1 || c.service > 60000 ||
		c.pauseAt < 0 || c.pauseAt > 600000000 || c.pauseFor < 0 || c.pauseFor > 60000 || c.capacity < 1 || c.capacity > 10000 {
		return nil, errors.New("invalid schedule or capacity")
	}
	rows := make([]event, c.offers)
	// FIFO completion times in a bounded ring. Drain all admitted work,
	// including responses that finish beyond the final offer window.
	pending := make([]int, c.capacity)
	head, size, free := 0, 0, 0
	for id := range rows {
		due := id * c.interval
		e := event{id: id, due: due, sent: -1, start: -1, done: -1}
		sent := due
		if m == closed {
			// One synchronous caller. Expired slots are never replayed.
			sent = max(due, free)
			if sent >= due+c.interval {
				e.missed = "busy"
			}
		} else {
			for size > 0 && pending[head] <= due {
				head = (head + 1) % len(pending)
				size--
			}
			if size == len(pending) {
				e.missed = "full"
			}
		}
		if e.missed == "" {
			e.sent = sent
			e.start, e.done = c.serve(max(sent, free))
			free = e.done
			if m == open {
				pending[(head+size)%len(pending)] = e.done
				size++
			}
		}
		rows[id] = e
	}
	return rows, nil
}

type stats struct {
	submitted, completed, missed, late int
	fromDue, fromSend, queue, service  []int
}

func reconcile(rows []event, offered int) (stats, error) {
	var s stats
	if len(rows) != offered {
		return s, errors.New("missing offers")
	}
	for i, e := range rows {
		if e.id != i {
			return s, errors.New("duplicate or out-of-order offer")
		}
		if e.missed != "" {
			if e.sent != -1 || e.start != -1 || e.done != -1 {
				return s, errors.New("missed offer has work")
			}
			s.missed++
			continue
		}
		if e.due < 0 || e.sent < e.due || e.start < e.sent || e.done <= e.start {
			return s, errors.New("incomplete or invalid timeline")
		}
		s.submitted++
		if e.sent > e.due {
			s.late++
		}
		s.fromDue = append(s.fromDue, e.done-e.due)
		s.fromSend = append(s.fromSend, e.done-e.sent)
		s.queue = append(s.queue, e.start-e.sent)
		s.service = append(s.service, e.done-e.start)
		s.completed++
	}
	return s, nil
}

func ranks(values []int) ([3]int, bool) {
	var q [3]int
	if len(values) == 0 {
		return q, false
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	for i, p := range []int{50, 95, 99} {
		q[i] = sorted[(p*len(sorted)-1)/100]
	}
	return q, true
}
