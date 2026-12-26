// Command omission compares one synchronous caller with a fixed-rate source.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
)

func demo(w io.Writer, c config, trace bool) error {
	fmt.Fprintf(w, "MODELED ms | interval=%d service=%d pause=[%d,%d) open capacity=%d\n", c.interval, c.service, c.pauseAt, c.pauseAt+c.pauseFor, c.capacity)
	for _, m := range []mode{closed, open} {
		rows, err := simulate(c, m)
		if err != nil {
			return err
		}
		s, err := reconcile(rows, c.offers)
		if err != nil {
			return err
		}
		rate := "n/a"
		if c.offers > 0 {
			rate = fmt.Sprintf("%.2f%%", 100*float64(s.missed)/float64(c.offers))
		}
		fmt.Fprintf(w, "%s offered=%d submitted=%d completed=%d missed=%d (%s) sent_late=%d\n", m, c.offers, s.submitted, s.completed, s.missed, rate, s.late)
		for i, values := range [][]int{s.fromDue, s.fromSend, s.queue, s.service} {
			label := []string{"due->done", "sent->done", "sent->start", "start->done"}[i]
			q, ok := ranks(values)
			if !ok {
				fmt.Fprintf(w, "  %s n=0 n/a\n", label)
				continue
			}
			fmt.Fprintf(w, "  %-11s n=%d p50=%d p95=%d p99=%d max=%d\n", label, len(values), q[0], q[1], q[2], slices.Max(values))
		}
		if trace {
			fmt.Fprintln(w, "mode id due sent start done status")
			for _, e := range rows {
				if e.missed != "" {
					fmt.Fprintf(w, "%s %d %d - - - %s\n", m, e.id, e.due, e.missed)
					continue
				}
				fmt.Fprintf(w, "%s %d %d %d %d %d completed\n", m, e.id, e.due, e.sent, e.start, e.done)
			}
		}
	}
	return nil
}

func main() {
	c := standard
	flag.IntVar(&c.capacity, "capacity", c.capacity, "open-loop outstanding limit including service (1..10000)")
	trace := flag.Bool("trace", false, "show all offered IDs and timestamps")
	flag.Parse()
	if err := demo(os.Stdout, c, *trace); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
