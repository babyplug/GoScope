package main

import (
	"io"
	"slices"
	"testing"
	"time"
)

func TestDailyReports(t *testing.T) {
	cases := []struct {
		start, end      string
		hours           int
		calendarIDs     []int
		fixedIDs        [][]int
		daily, anchored total
	}{
		{"2024-02-28T17:00:00Z", "2024-02-29T17:00:00Z", 24,
			[]int{0, 1, 1, 2}, [][]int{{0}, {1}, {1}, {2}}, total{2, 500}, total{2, 500}},
		{"2024-03-10T05:00:00Z", "2024-03-11T04:00:00Z", 23,
			[]int{0, 1, 1, 1, 1, 2, 2, 2}, [][]int{{0}, {1}, {1}, {1}, {1}, {1, 2}, {1, 2}, {2}}, total{4, 1400}, total{6, 2700}},
		{"2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z", 25,
			[]int{0, 1, 1, 1, 1, 1, 2}, [][]int{{0}, {1}, {1}, {1}, {}, {}, {2}}, total{5, 2000}, total{3, 900}},
	}
	if len(examples) != len(cases) {
		t.Fatal("missing fixture")
	}
	for i, tc := range cases {
		e := examples[i]
		t.Run(e.date, func(t *testing.T) {
			t.Parallel()
			day, orders, err := e.load()
			if err != nil {
				t.Fatal(err)
			}
			windows := days(day, calendar)
			w := windows[1]
			if w.start.UTC().Format(time.RFC3339) != tc.start || w.end.UTC().Format(time.RFC3339) != tc.end || w.end.Sub(w.start) != time.Duration(tc.hours)*time.Hour {
				t.Fatalf("bounds %+v", w)
			}
			a, b := aggregate(orders, windows), aggregate(orders, days(day, fixed))
			if a.totals[1] != tc.daily || b.totals[1] != tc.anchored {
				t.Fatalf("calendar %+v fixed %+v", a.totals, b.totals)
			}
			if len(orders) != len(tc.calendarIDs) || len(a.owners) != len(orders) {
				t.Fatal("missing order or duplicate ID")
			}
			var input, sum total
			for j, o := range orders {
				input.count++
				input.amount += o.amount
				if !slices.Equal(a.owners[o.id], []int{tc.calendarIDs[j]}) || !slices.Equal(b.owners[o.id], tc.fixedIDs[j]) {
					t.Errorf("%s calendar %v fixed %v", o.id, a.owners[o.id], b.owners[o.id])
				}
			}
			for _, v := range a.totals {
				sum.count += v.count
				sum.amount += v.amount
			}
			if sum != input {
				t.Fatalf("sum %+v input %+v", sum, input)
			}
			slices.Reverse(orders)
			if aggregate(orders, windows).totals != a.totals {
				t.Fatal("input order changed totals")
			}
		})
	}
}

func TestClockChanges(t *testing.T) {
	for _, tc := range []struct {
		index         int
		before, after string
		delta         time.Duration
	}{
		{1, "01:59:59-05:00", "03:00:00-04:00", time.Second},
		{2, "01:30:00-04:00", "01:30:00-05:00", time.Hour},
	} {
		day, orders, err := examples[tc.index].load()
		if err != nil {
			t.Fatal(err)
		}
		a, b := orders[2].at.In(day.Location()), orders[3].at.In(day.Location())
		const layout = "15:04:05Z07:00"
		if a.Format(layout) != tc.before || b.Format(layout) != tc.after || b.Sub(a) != tc.delta {
			t.Fatalf("%v to %v", a, b)
		}
		// Adjacent rolling 24h windows stay disjoint but shift off midnight.
		first := fixed(day)
		second := fixed(first.end)
		if first.contains(first.end) || !second.contains(first.end) || second.start.Hour() == 0 {
			t.Fatalf("unexpected rolling boundary %v", second.start)
		}
	}
}

func TestAllMidnights2024(t *testing.T) {
	for _, zone := range []string{"Asia/Bangkok", "America/New_York"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		jan := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
		for i := range 366 {
			// Normalize the day-of-month independently of the window end.
			start := time.Date(2024, 1, i+1, 0, 0, 0, 0, loc)
			end := time.Date(2024, 1, i+2, 0, 0, 0, 0, loc)
			ws := days(start, calendar)
			if !ws[1].end.Equal(end) || !ws[0].end.Equal(start) || !ws[2].start.Equal(end) {
				t.Fatalf("discontinuous %v", start)
			}
			for _, at := range []time.Time{start.Add(-time.Nanosecond), start, end.Add(-time.Nanosecond), end} {
				matches := 0
				for _, w := range ws {
					if w.contains(at.UTC()) {
						matches++
						if w.start.Format(time.DateOnly) != at.In(loc).Format(time.DateOnly) {
							t.Fatalf("wrong day %v", at)
						}
					}
				}
				if matches != 1 {
					t.Fatalf("%v matches %d", at, matches)
				}
			}
		}
		if got := aggregate(nil, days(jan, calendar)); got.totals != [3]total{} || len(got.owners) != 0 {
			t.Fatal("nonempty report")
		}
	}
}

func TestRun(t *testing.T) {
	if err := run(io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []example{{"UTC", "2023-02-29", nil}, {"UTC", "2024-02-29", []string{"01:30"}}} {
		if _, _, err := bad.load(); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}
