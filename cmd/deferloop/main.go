// Command deferloop measures simulated resource lifetimes, not OS handles.
package main

import (
	"errors"
	"fmt"
	"os"
)

const items = 10_000

func run() error {
	for _, failAt := range []int{0, 5_001} {
		for _, method := range []struct {
			name  string
			batch func(*meter, int) error
		}{
			{"outer", outer},
			{"per-item", perItem},
		} {
			m := &meter{failAt: failAt}
			err := method.batch(m, items)
			wantOpened, wantCompleted := items, items
			var wantErr error
			if failAt != 0 {
				wantOpened, wantCompleted = failAt, failAt-1
				wantErr = errProcess
			}
			if !errors.Is(err, wantErr) || m.opened != wantOpened || m.completed != wantCompleted || m.live() != 0 {
				return fmt.Errorf("%s failAt=%d opened=%d completed=%d live=%d err=%v",
					method.name, failAt, m.opened, m.completed, m.live(), err)
			}
			for i, id := range m.closedIDs {
				want := i + 1
				if method.name == "outer" {
					want = m.opened - i
				}
				if id != want {
					return fmt.Errorf("%s close #%d: got ID %d, want %d", method.name, i+1, id, want)
				}
			}
			fmt.Printf("%s failAt=%d opened=%d completed=%d peak=%d closed=%d live=%d err=%v\n",
				method.name, failAt, m.opened, m.completed, m.peak, len(m.closedIDs), m.live(), err)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
