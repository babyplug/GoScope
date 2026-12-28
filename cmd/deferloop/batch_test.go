package main

import (
	"errors"
	"slices"
	"testing"
)

func TestLifetime(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		n, failAt, completed  int
		outerOrder, itemOrder []int
	}{
		{"empty", 0, 0, 0, nil, nil},
		{"one", 1, 0, 1, []int{1}, []int{1}},
		{"success", 4, 0, 4, []int{4, 3, 2, 1}, []int{1, 2, 3, 4}},
		{"first", 4, 1, 0, []int{1}, []int{1}},
		{"middle", 5, 3, 2, []int{3, 2, 1}, []int{1, 2, 3}},
		{"last", 4, 4, 3, []int{4, 3, 2, 1}, []int{1, 2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var cause error
			if tc.failAt != 0 {
				cause = errProcess
			}
			for _, method := range []struct {
				name  string
				batch func(*meter, int) error
				order []int
				peak  int
			}{
				{"outer", outer, tc.outerOrder, len(tc.outerOrder)},
				{"per-item", perItem, tc.itemOrder, min(1, len(tc.itemOrder))},
			} {
				m := &meter{failAt: tc.failAt}
				err := method.batch(m, tc.n)
				if !errors.Is(err, cause) || m.opened != len(method.order) || m.completed != tc.completed ||
					m.peak != method.peak || m.live() != 0 || !slices.Equal(m.closedIDs, method.order) {
					t.Errorf("%s: got %+v err=%v, want peak=%d completed=%d close order=%v cause=%v",
						method.name, m, err, method.peak, tc.completed, method.order, cause)
				}
			}
		})
	}
}

func TestLargeBatch(t *testing.T) {
	for _, failAt := range []int{0, 5001} {
		a, b := &meter{failAt: failAt}, &meter{failAt: failAt}
		errA, errB := outer(a, items), perItem(b, items)
		want, done := items, items
		var cause error
		if failAt > 0 {
			want, done, cause = failAt, failAt-1, errProcess
		}
		if !errors.Is(errA, cause) || !errors.Is(errB, cause) || a.peak != want || b.peak != 1 {
			t.Fatalf("failAt=%d peaks=%d/%d errors=%v/%v", failAt, a.peak, b.peak, errA, errB)
		}
		for _, m := range []*meter{a, b} {
			if m.opened != want || m.completed != done || m.live() != 0 {
				t.Fatalf("failAt=%d opened=%d completed=%d live=%d", failAt, m.opened, m.completed, m.live())
			}
			seen := make([]bool, want+1)
			for _, id := range m.closedIDs {
				if id < 1 || id > want || seen[id] {
					t.Fatalf("unexpected or repeated close of ID %d", id)
				}
				seen[id] = true
			}
		}
	}
}
