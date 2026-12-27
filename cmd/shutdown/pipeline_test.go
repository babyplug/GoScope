package main

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
)

func checkJoined(t *testing.T, r report, want int) {
	t.Helper()
	if r.started != want || r.joined != want {
		t.Fatalf("joined %d/%d, want %d", r.joined, r.started, want)
	}
}

func TestSuccess(t *testing.T) {
	for _, size := range []int{0, 1, 2, 129} {
		in := make([]int, size)
		for i := range in {
			in[i] = i % 7
		}
		for _, buffer := range []int{0, 1, 16} {
			opt := options{producers: 5, workers: 4, consumers: 3, buffer: buffer}
			r, err := pipeline(context.Background(), in, opt, double, accept)
			checkJoined(t, r, 14)
			if err != nil || len(r.accepted) != size {
				t.Fatal(r, err)
			}
			slices.SortFunc(r.accepted, func(a, b item) int { return a.id - b.id })
			for i, x := range r.accepted {
				if x != (item{i, 2 * in[i]}) {
					t.Fatal(i, x)
				}
			}
		}
	}
}

func TestInjected(t *testing.T) {
	r, err := demo(context.Background(), true)
	checkJoined(t, r, 9)
	if !errors.Is(err, injected) || !slices.Equal(r.accepted, []item{{0, 20}}) {
		t.Fatal(r, err)
	}
}

func TestCompetingFailures(t *testing.T) {
	first, second := errors.New("first"), errors.New("second")
	entered := make(chan struct{})
	apply := func(ctx context.Context, x item) (int, error) {
		if x.id == 0 {
			<-entered
			return 0, first
		}
		close(entered)
		<-ctx.Done()
		return 0, second
	}
	r, err := pipeline(context.Background(), []int{1, 2}, options{producers: 2, workers: 2, consumers: 2}, apply, accept)
	checkJoined(t, r, 8)
	if !errors.Is(err, first) || errors.Is(err, second) || len(r.accepted) != 0 {
		t.Fatal(r, err)
	}
}

func TestBlockedSends(t *testing.T) {
	for _, b := range []int{0, 1, 4} {
		for _, external := range []bool{false, true} {
			ctx, cancel := context.WithCancelCause(context.Background())
			failure := errors.New("sink failed")
			parentErr := errors.New("parent stopped")
			jobsFull, resultsFull := make(chan struct{}), make(chan struct{})
			// With one goroutine per stage and item 0 in the sink,
			// the next b results fit, then b more jobs can queue.
			opt := options{producers: 1, workers: 1, consumers: 1, buffer: b, blocked: func(name string, id int) {
				if name == "results" && id == 1+b {
					close(resultsFull)
				}
				if name == "jobs" && id == 2+2*b {
					close(jobsFull)
				}
			}}
			sink := func(child context.Context, x item) error {
				<-jobsFull
				<-resultsFull
				if external {
					cancel(parentErr)
					<-child.Done()
				}
				return failure
			}
			r, err := pipeline(ctx, make([]int, 32), opt, double, sink)
			cancel(nil)
			checkJoined(t, r, 5)
			want := failure
			if external {
				want = parentErr
			}
			if !errors.Is(err, want) || len(r.accepted) != 0 {
				t.Fatal(b, external, r, err)
			}
		}
	}
}

// An open, empty channel cannot wake the receiver. Signal when select
// evaluates Done so cancellation cannot be satisfied by the initial Err check.
type observedContext struct {
	context.Context
	entered chan struct{}
}

func (c observedContext) Done() <-chan struct{} {
	close(c.entered)
	return c.Context.Done()
}

func TestReceiveCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	end := make(chan bool)
	go func() {
		_, ok := receive(observedContext{ctx, entered}, make(chan item))
		end <- ok
	}()
	<-entered
	cancel()
	if <-end {
		t.Fatal("received phantom item")
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opt := options{producers: 2, workers: 3, consumers: 2}
	entered := make(chan struct{})
	apply := func(ctx context.Context, _ item) (int, error) {
		close(entered)
		<-ctx.Done()
		return 0, ctx.Err()
	}
	stopper := make(chan struct{})
	go func() { <-entered; cancel(); close(stopper) }()
	r, err := pipeline(ctx, []int{1}, opt, apply, accept)
	<-stopper
	checkJoined(t, r, 9)
	if !errors.Is(err, context.Canceled) || len(r.accepted) != 0 {
		t.Fatal(r, err)
	}
	r, err = pipeline(ctx, nil, opt, double, accept)
	checkJoined(t, r, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConcurrentShutdown(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fail := i%2 == 0
			r, err := demo(context.Background(), fail)
			if r.started != 9 || r.joined != 9 || (fail && (!errors.Is(err, injected) || len(r.accepted) != 1)) ||
				(!fail && (err != nil || len(r.accepted) != 4)) {
				t.Errorf("report=%+v err=%v", r, err)
			}
		}()
	}
	wg.Wait()
}

func TestInvalid(t *testing.T) {
	for _, opt := range []options{{}, {producers: 1, workers: 65, consumers: 1}, {producers: 1, workers: 1, consumers: 1, buffer: -1}} {
		r, err := pipeline(context.Background(), nil, opt, double, accept)
		checkJoined(t, r, 0)
		if err == nil {
			t.Fatal("accepted invalid options")
		}
	}
}
