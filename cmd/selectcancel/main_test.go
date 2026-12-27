package main

import (
	"context"
	"sync"
	"testing"
)

func TestConsume(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		check, canceled, closeData bool
		input                      []int
		want                       result
	}{
		{"empty closed", false, false, true, nil, result{reason: closed}},
		{"zero is data", true, false, true, []int{0}, result{1, 0, closed}},
		{"drain before EOF", false, false, true, []int{1, 2, 3}, result{3, 6, closed}},
		{"drain checked", true, false, true, []int{5, 6}, result{2, 11, closed}},
		{"only done", false, true, false, nil, result{reason: doneCase}},
		{"skip empty", true, true, false, nil, result{reason: precheck}},
		{"skip ready", true, true, false, []int{1}, result{reason: precheck}},
		{"skip closed", true, true, true, nil, result{reason: precheck}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			data := make(chan int, len(tc.input))
			for _, v := range tc.input {
				data <- v
			}
			if tc.closeData {
				close(data)
			} else {
				defer close(data)
			}
			if tc.canceled {
				cancel()
				<-ctx.Done()
			}
			entered := false
			got := consume(ctx, data, tc.check, func() { entered = true })
			if got != tc.want || entered != (tc.want.reason != precheck) || len(data) != len(tc.input)-got.jobs {
				t.Fatalf("got %+v entered=%t remaining=%d", got, entered, len(data))
			}
		})
	}
}

func TestCancellationBetweenCheckAndSelect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	data := make(chan int, 2)
	defer close(data)
	data <- 7
	data <- 11
	checked := make(chan struct{})
	resume := make(chan struct{})
	finished := make(chan result, 1)
	go func() {
		finished <- consume(ctx, data, true, func() {
			close(checked)
			<-resume
		})
	}()
	<-checked
	cancel()
	<-ctx.Done()
	close(resume)
	got := <-finished
	switch got {
	case result{reason: doneCase}, result{1, 7, precheck}:
	default:
		t.Fatalf("unexpected outcome %+v", got)
	}
	if len(data) != 2-got.jobs {
		t.Fatal("queue accounting")
	}
}

func TestTrial(t *testing.T) {
	const n = 1000
	for _, mode := range []struct{ check, late bool }{{false, false}, {true, false}, {true, true}} {
		c := trial(n, mode.check, mode.late)
		if mode.check && !mode.late {
			if c != (counts{skipped: n}) {
				t.Fatal(c)
			}
			continue
		}
		limit := backlog
		if mode.check {
			limit = 1
		}
		if c.skipped != 0 || c.firstData+c.firstDone != n || c.maxExtra > limit ||
			c.extra < c.firstData || c.extra > c.firstData*limit {
			t.Fatalf("check=%t late=%t counts=%+v", mode.check, mode.late, c)
		}
	}
}

func TestConcurrentRuns(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 128 {
				check := i%2 == 0
				r := experiment(check, true)
				wantStop := doneCase
				if check && r.jobs > 0 {
					wantStop = precheck
				}
				if r.reason != wantStop || r.jobs > backlog || (check && r.jobs > 1) || r.sum != r.jobs*(r.jobs+1)/2 {
					t.Errorf("check=%t result=%+v", check, r)
					return
				}
			}
		}()
	}
	wg.Wait()
}
