// Command timeboundary compares local daily reports with 24-hour windows.
package main

import (
	"fmt"
	"io"
	"os"
	"time"
	_ "time/tzdata"
)

type example struct {
	zone, date string
	// Independent UTC instants avoid choosing an ambiguous local hour.
	instants []string
}

var examples = []example{
	{"Asia/Bangkok", "2024-02-29", []string{
		"2024-02-28T16:59:59.999999999Z", "2024-02-28T17:00:00Z",
		"2024-02-29T16:59:59.999999999Z", "2024-02-29T17:00:00Z",
	}},
	{"America/New_York", "2024-03-10", []string{
		"2024-03-10T04:59:59.999999999Z", "2024-03-10T05:00:00Z",
		"2024-03-10T06:59:59Z", "2024-03-10T07:00:00Z",
		"2024-03-11T03:59:59.999999999Z", "2024-03-11T04:00:00Z",
		"2024-03-11T04:30:00Z", "2024-03-11T05:00:00Z",
	}},
	{"America/New_York", "2024-11-03", []string{
		"2024-11-03T03:59:59.999999999Z", "2024-11-03T04:00:00Z",
		"2024-11-03T05:30:00Z", "2024-11-03T06:30:00Z",
		"2024-11-04T04:00:00Z", "2024-11-04T04:59:59.999999999Z",
		"2024-11-04T05:00:00Z",
	}},
}

func (e example) load() (time.Time, []order, error) {
	loc, err := time.LoadLocation(e.zone)
	if err != nil {
		return time.Time{}, nil, err
	}
	day, err := time.ParseInLocation(time.DateOnly, e.date, loc)
	if err != nil {
		return time.Time{}, nil, err
	}
	orders := make([]order, len(e.instants))
	for i, s := range e.instants {
		at, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return time.Time{}, nil, err
		}
		orders[i] = order{fmt.Sprintf("O%d", i+1), at, int64(i+1) * 100}
	}
	return day, orders, nil
}

func run(out io.Writer) error {
	for _, e := range examples {
		day, orders, err := e.load()
		if err != nil {
			return err
		}
		local := days(day, calendar)
		anchored := days(day, fixed)
		cal, span := aggregate(orders, local), aggregate(orders, anchored)
		fmt.Fprintf(out, "%s %s start=%s calendarEnd=%s (%v) fixedEnd=%s\n", e.zone, e.date, day.Format(time.RFC3339), local[1].end.Format(time.RFC3339), local[1].end.Sub(day), anchored[1].end.Format(time.RFC3339))
		fmt.Fprintln(out, "id UTC local calendar fixed24 (0=previous 1=target 2=next)")
		for _, o := range orders {
			owners := cal.owners[o.id]
			wall := o.at.In(day.Location())
			if len(owners) != 1 || local[owners[0]].start.Format(time.DateOnly) != wall.Format(time.DateOnly) {
				return fmt.Errorf("%s %s calendar mismatch for %s", e.zone, e.date, o.id)
			}
			fmt.Fprintln(out, o.id, o.at.Format(time.RFC3339Nano), wall.Format(time.RFC3339Nano), owners, span.owners[o.id])
		}
		c, f := cal.totals[1], span.totals[1]
		fmt.Fprintf(out, "target count/amount calendar=%d/%d fixed24=%d/%d\n", c.count, c.amount, f.count, f.amount)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
