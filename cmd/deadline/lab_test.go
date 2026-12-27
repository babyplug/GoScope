package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

const ms = time.Millisecond

func TestNormal(t *testing.T) {
	for _, p := range policies {
		r, _, _ := run(p, scenarios[0], false)
		budgets := [3]time.Duration{300 * ms, 210 * ms, 130 * ms}
		if p == capped {
			budgets = limits
		}
		if p == independent {
			budgets = [3]time.Duration{total, total, total}
		}
		if r.callerErr != nil || r.workerErr != nil || r.late != 0 || len(r.stages) != 3 {
			t.Fatal(p, r)
		}
		for i, row := range r.stages {
			want := stage{names[i], []time.Duration{300 * ms, 210 * ms, 130 * ms}[i], budgets[i], []int{9, 8, 3}[i], 0, nil}
			if row != want {
				t.Fatalf("%s got %+v want %+v", p, row, want)
			}
		}
	}
}

func TestSlowStock(t *testing.T) {
	deadline := context.DeadlineExceeded
	stock := stage{"stock", total, total, 25, 0, nil}
	for _, tc := range []struct {
		p      policy
		rows   []stage
		late   int
		worker error
	}{
		{independent, []stage{stock, {"price", 50 * ms, total, 8, 3, nil}, {"combine", 0, total, 3, 3, nil}}, 6, nil},
		{parent, []stage{stock, {"price", 50 * ms, 50 * ms, 4, 0, deadline}}, 0, deadline},
		{capped, []stage{{"stock", total, 150 * ms, 14, 0, deadline}}, 0, deadline},
	} {
		r, _, _ := run(tc.p, scenarios[1], false)
		if !slices.Equal(r.stages, tc.rows) || r.callerErr != deadline || r.workerErr != tc.worker || r.late != tc.late {
			t.Fatalf("%s %+v", tc.p, r)
		}
	}
}

func TestCancelDuringEachStage(t *testing.T) {
	for i, at := range []time.Duration{20 * ms, 120 * ms, 180 * ms} {
		s := scenarios[0]
		s.cancelAt = at
		for _, p := range policies {
			r, _, _ := run(p, s, false)
			if r.callerErr != context.Canceled {
				t.Fatal(p, r)
			}
			if p == independent {
				if r.workerErr != nil || len(r.stages) != 3 || r.late != 20-int(at/unit) {
					t.Fatal(p, r)
				}
				continue
			}
			if r.workerErr != context.Canceled || r.late != 0 || len(r.stages) != i+1 || r.stages[i].err != context.Canceled || r.stages[i].completed != []int{1, 2, 0}[i] {
				t.Fatal(p, r)
			}
		}
	}
}

func TestDeadlineWinsTie(t *testing.T) {
	for _, tc := range []struct {
		p     policy
		work  [3]int
		stage int
	}{
		{independent, [3]int{30, 1, 1}, 0},
		{parent, [3]int{20, 9, 1}, 2},
		{capped, [3]int{15, 1, 1}, 0},
		{capped, [3]int{1, 10, 1}, 1},
		{capped, [3]int{1, 1, 5}, 2},
	} {
		r, _, _ := run(tc.p, scenario{units: tc.work}, false)
		if len(r.stages) != tc.stage+1 || r.stages[tc.stage].completed != tc.work[tc.stage]-1 || r.workerErr != context.DeadlineExceeded || r.callerErr != r.workerErr || r.late != 0 {
			t.Fatal(tc, r)
		}
	}
}

func TestAlreadyStopped(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, p := range []policy{parent, capped} {
		r := pipeline(&clock{}, ctx, nil, p, scenarios[0])
		if len(r.stages) != 0 || r.workerErr != context.Canceled {
			t.Fatal(p, r)
		}
	}
	// Exercise the runtime deadline path with a deadline already in the past.
	c := clock{real: true, start: time.Unix(0, 0)}
	expired, stop := c.until(context.Background(), total)
	defer stop()
	if err := c.step(expired, total); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
}
