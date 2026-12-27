package main

import "fmt"

const (
	capacity    = 8
	maxJobs     = 512
	maxArrival  = 1000
	maxDuration = 100
)

type policy int

const (
	fifo policy = iota
	firstFit
)

// The input index identifies the job and breaks ties on arrival.
type job struct {
	arrival, weight, duration int
}

type run struct {
	id, start, end int
}

type report struct {
	starts                                                   []run
	completed, elapsed, busy, idle, queuedIdle, maxLargeWait int
}

func (r report) utilization() float64 {
	if r.elapsed == 0 {
		return 0
	}
	return 100 * float64(r.busy) / float64(capacity*r.elapsed)
}

func choose(p policy, queue []int, jobs []job, free int) int {
	for i, id := range queue {
		if jobs[id].weight <= free {
			return i
		}
		if p == fifo {
			break
		}
	}
	return -1
}

// simulate uses half-open intervals [start,end). There are no real timers,
// background workers or arrivals after the finite trace ends.
func simulate(jobs []job, p policy) (report, error) {
	if p != fifo && p != firstFit {
		return report{}, fmt.Errorf("unknown policy %d", p)
	}
	if len(jobs) > maxJobs {
		return report{}, fmt.Errorf("more than %d jobs", maxJobs)
	}
	work := 0
	for i, j := range jobs {
		if j.arrival < 0 || j.arrival > maxArrival || (i > 0 && j.arrival < jobs[i-1].arrival) ||
			(j.weight != 1 && j.weight != capacity) || j.duration < 1 || j.duration > maxDuration {
			return report{}, fmt.Errorf("invalid job at index %d: %+v", i, j)
		}
		work += j.weight * j.duration
	}
	var r report
	if len(jobs) == 0 {
		return r, nil
	}
	queue := make([]int, 0, len(jobs))
	active := make([]run, 0, capacity)
	next, free := 0, capacity
	begin := jobs[0].arrival
	for now := begin; ; now++ {
		// Release all simultaneous completions before considering new arrivals.
		live := active[:0]
		for _, a := range active {
			if a.end == now {
				free += jobs[a.id].weight
				r.completed++
			} else {
				live = append(live, a)
			}
		}
		active = live
		if r.completed == len(jobs) {
			r.elapsed = now - begin
			break
		}
		for next < len(jobs) && jobs[next].arrival == now {
			queue = append(queue, next)
			next++
		}
		for free > 0 {
			pos := choose(p, queue, jobs, free)
			if pos < 0 {
				break
			}
			id := queue[pos]
			queue = append(queue[:pos], queue[pos+1:]...)
			j := jobs[id]
			free -= j.weight
			a := run{id, now, now + j.duration}
			active = append(active, a)
			r.starts = append(r.starts, a)
			if j.weight == capacity {
				r.maxLargeWait = max(r.maxLargeWait, now-j.arrival)
			}
		}
		if free < 0 || free > capacity || (len(active) == 0 && len(queue) > 0) {
			return report{}, fmt.Errorf("invalid capacity or stalled queue at tick %d", now)
		}
		r.busy += capacity - free
		r.idle += free
		if len(queue) > 0 {
			r.queuedIdle += free
		}
	}
	if free != capacity || len(active)+len(queue) != 0 || len(r.starts) != len(jobs) ||
		r.busy != work || r.busy+r.idle != capacity*r.elapsed {
		return report{}, fmt.Errorf("inconsistent final accounting")
	}
	return r, nil
}
