package main

import (
	"reflect"
	"slices"
	"sync"
	"testing"
)

func TestExample(t *testing.T) {
	for _, tc := range []struct {
		p    policy
		want report
	}{
		{fifo, report{
			starts:    []run{{0, 0, 4}, {1, 4, 6}, {2, 6, 12}, {3, 6, 12}, {4, 6, 12}, {5, 6, 12}, {6, 6, 12}, {7, 6, 12}, {8, 6, 12}},
			completed: 9, elapsed: 12, busy: 62, idle: 34, queuedIdle: 21, maxLargeWait: 3,
		}},
		{firstFit, report{
			starts:    []run{{0, 0, 4}, {2, 1, 7}, {3, 1, 7}, {4, 1, 7}, {5, 1, 7}, {6, 1, 7}, {7, 1, 7}, {8, 1, 7}, {1, 7, 9}},
			completed: 9, elapsed: 9, busy: 62, idle: 10, queuedIdle: 3, maxLargeWait: 6,
		}},
	} {
		r, err := simulate(example(), tc.p)
		if err != nil || !reflect.DeepEqual(r, tc.want) {
			t.Fatalf("policy %d: %+v, %v", tc.p, r, err)
		}
	}
}

func TestBoundaries(t *testing.T) {
	for _, p := range []policy{fifo, firstFit} {
		empty, err := simulate(nil, p)
		if err != nil || empty.utilization() != 0 || empty.elapsed != 0 {
			t.Fatal(empty, err)
		}
		// A queued full-capacity job wins the tie with a new arrival.
		jobs := []job{{5, 8, 2}, {6, 8, 1}, {7, 1, 1}, {11, 1, 1}}
		r, err := simulate(jobs, p)
		if err != nil || !slices.Equal(r.starts, []run{{0, 5, 7}, {1, 7, 8}, {2, 8, 9}, {3, 11, 12}}) ||
			r.elapsed != 7 || r.idle != 30 || r.queuedIdle != 0 || r.maxLargeWait != 1 {
			t.Fatal(r, err)
		}
		full := make([]job, maxJobs)
		for i := range full {
			full[i] = job{maxArrival, capacity, maxDuration}
		}
		r, err = simulate(full, p)
		if err != nil || r.completed != maxJobs || r.utilization() != 100 || r.elapsed != maxJobs*maxDuration {
			t.Fatal(err)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, jobs := range [][]job{
		{{0, -1, 1}}, {{0, 0, 1}}, {{0, 2, 1}}, {{0, 9, 1}}, {{0, 1, 0}}, {{0, 1, -1}},
		{{-1, 1, 1}}, {{1, 1, 1}, {0, 8, 1}}, {{maxArrival + 1, 1, 1}}, {{0, 1, maxDuration + 1}}, make([]job, maxJobs+1),
	} {
		if _, err := simulate(jobs, fifo); err == nil {
			t.Fatal("accepted invalid trace")
		}
	}
	if _, err := simulate(nil, policy(2)); err == nil {
		t.Fatal("accepted unknown policy")
	}
}

func TestBypass(t *testing.T) {
	for _, n := range []int{1, 8, 64, 256} {
		for _, p := range []policy{fifo, firstFit} {
			r, err := simulate(stream(n), p)
			want := 2
			if p == firstFit {
				want += n
			}
			if err != nil || r.maxLargeWait != want || r.completed != n+2 {
				t.Fatal(n, p, r, err)
			}
		}
	}
}

// Reconstruct occupancy from the returned intervals, independently of the
// simulator's queue, running set and permit releases.
func verify(t *testing.T, jobs []job, p policy, r report) {
	t.Helper()
	if len(r.starts) != len(jobs) || r.completed != len(jobs) {
		t.Fatal("missing work")
	}
	seen := make([]bool, len(jobs))
	begin := jobs[0].arrival
	load := make([]int, r.elapsed)
	last, maxWait := begin, 0
	for _, a := range r.starts {
		j := jobs[a.id]
		if seen[a.id] || a.start < last || a.start < j.arrival || a.end != a.start+j.duration || a.end > begin+r.elapsed {
			t.Fatal(a)
		}
		// No earlier job still waiting could have been chosen instead.
		for id := 0; id < a.id; id++ {
			if !seen[id] && (p == fifo || jobs[id].weight <= capacity-load[a.start-begin]) {
				t.Fatalf("skipped %d at %+v", id, a)
			}
		}
		seen[a.id] = true
		last = a.start
		if j.weight == 8 {
			maxWait = max(maxWait, a.start-j.arrival)
		}
		for tick := a.start; tick < a.end; tick++ {
			load[tick-begin] += j.weight
			if load[tick-begin] > capacity {
				t.Fatalf("over capacity at %d", tick)
			}
		}
	}
	idle, queued := 0, 0
	for i, used := range load {
		idle += capacity - used
		waiting := false
		for _, a := range r.starts {
			j := jobs[a.id]
			if j.arrival <= begin+i && begin+i < a.start {
				if (p == firstFit || !waiting) && j.weight <= capacity-used {
					t.Fatal("admissible job left waiting")
				}
				waiting = true
			}
		}
		if waiting {
			queued += capacity - used
		}
	}
	if load[len(load)-1] == 0 || queued != r.queuedIdle || idle != r.idle || r.busy != capacity*r.elapsed-idle || maxWait != r.maxLargeWait {
		t.Fatalf("bad metrics %+v", r)
	}
}

func TestSeeded(t *testing.T) {
	for _, seed := range []int64{34, 101, 2026, 0, 7, 99} {
		jobs := seeded(seed)
		for _, p := range []policy{fifo, firstFit} {
			r, err := simulate(jobs, p)
			if err != nil {
				t.Fatal(err)
			}
			verify(t, jobs, p, r)
		}
		if !slices.Equal(jobs, seeded(seed)) {
			t.Fatal("input mutated")
		}
	}
}

func TestConcurrentReplay(t *testing.T) {
	jobs := seeded(34)
	var want [2]report
	for p := range want {
		r, err := simulate(jobs, policy(p))
		if err != nil {
			t.Fatal(err)
		}
		want[p] = r
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 8 {
				p := (i + j) % 2
				r, err := simulate(jobs, policy(p))
				if err != nil || !reflect.DeepEqual(r, want[p]) {
					t.Error("inconsistent replay")
					return
				}
			}
		}()
	}
	wg.Wait()
}
