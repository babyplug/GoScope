// Command deadline compares three ways to spend a 300 ms API budget.
package main

import (
	"flag"
	"fmt"
	"runtime"
	"slices"
	"time"
)

func outcome(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

func summary[T ~int | ~int64](v []T) string {
	slices.Sort(v)
	return fmt.Sprintf("%v [%v,%v]", v[len(v)/2], v[0], v[len(v)-1])
}

func timings() {
	fmt.Printf("%s %s/%s P=%d slow stock, 5 trials, median [min,max]\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0))
	for _, p := range policies {
		var callers, joins []time.Duration
		var late []int
		outcomes := map[string]int{}
		for range 5 {
			r, caller, join := run(p, scenarios[1], true)
			callers = append(callers, caller.Round(time.Microsecond))
			joins = append(joins, join.Round(time.Microsecond))
			late = append(late, r.late)
			outcomes[outcome(r.callerErr)]++
		}
		fmt.Printf("%-11s caller=%s joined=%s late=%s outcomes=%v\n", p, summary(callers), summary(joins), summary(late), outcomes)
	}
}

func main() {
	timing := flag.Bool("timing", false, "run five real-time slow-stock trials per policy")
	flag.Parse()
	if *timing {
		timings()
		return
	}
	fmt.Println("Logical clock | API 300ms | one unit 10ms | remaining / stage budget / completed / late")
	for _, s := range scenarios {
		for _, p := range policies {
			r, _, _ := run(p, s, false)
			fmt.Printf("%s %-11s caller=%s worker=%s late=%d\n", s.name, p, outcome(r.callerErr), outcome(r.workerErr), r.late)
			for _, row := range r.stages {
				fmt.Printf("  %-7s %5s / %5s / %2d / %2d  %s\n", row.name, row.remaining, row.budget, row.completed, row.late, outcome(row.err))
			}
		}
	}
}
