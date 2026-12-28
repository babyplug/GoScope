package main

import "time"

type window struct {
	start, end time.Time
}

// day must be a local midnight. The lab uses dates with unique midnights.
func calendar(day time.Time) window {
	return window{day, day.AddDate(0, 0, 1)}
}

func fixed(start time.Time) window {
	return window{start, start.Add(24 * time.Hour)}
}

func (w window) contains(at time.Time) bool {
	return !at.Before(w.start) && at.Before(w.end)
}

type order struct {
	id     string
	at     time.Time
	amount int64 // synthetic minor units
}

type total struct {
	count  int
	amount int64
}

type report struct {
	totals [3]total         // previous, target, next
	owners map[string][]int // all matching buckets for each unique order ID
}

// Scan every window independently so gaps and overlaps stay observable.
func aggregate(orders []order, windows [3]window) report {
	r := report{owners: make(map[string][]int, len(orders))}
	for _, o := range orders {
		for i, w := range windows {
			if w.contains(o.at) {
				r.owners[o.id] = append(r.owners[o.id], i)
				r.totals[i].count++
				r.totals[i].amount += o.amount
			}
		}
	}
	return r
}

// Start each report at local midnight, even for the 24-hour comparison.
func days(day time.Time, makeWindow func(time.Time) window) [3]window {
	return [3]window{makeWindow(day.AddDate(0, 0, -1)), makeWindow(day), makeWindow(day.AddDate(0, 0, 1))}
}
