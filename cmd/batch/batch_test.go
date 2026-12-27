package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type alarm struct {
	due  time.Time
	fn   func()
	live bool
}
type fake struct {
	mu     sync.Mutex
	t      time.Time
	alarms []*alarm
}

func (f *fake) now() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.t }
func (f *fake) at(d time.Time, fn func()) func() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	a := &alarm{d, fn, true}
	f.alarms = append(f.alarms, a)
	return func() bool { f.mu.Lock(); defer f.mu.Unlock(); live := a.live; a.live = false; return live }
}

// Separate timer expiry from callback execution to exercise a lost Stop race.
func (f *fake) advance(d time.Duration) func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
	var pending []func()
	for _, a := range f.alarms {
		if a.live && !f.t.Before(a.due) {
			a.live = false
			pending = append(pending, a.fn)
		}
	}
	return func() {
		for _, fn := range pending {
			fn()
		}
	}
}

func setup(t *testing.T, c config, fn lookup) (*batcher, *fake) {
	t.Helper()
	f := new(fake)
	b, err := newBatcher(c, f, fn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.close)
	return b, f
}
func add(t *testing.T, b *batcher) *ticket {
	t.Helper()
	x, err := b.submit("A")
	if err != nil {
		t.Fatal(err)
	}
	return x
}
func once(t *testing.T, x *ticket) result {
	t.Helper()
	r, ok := <-x.done
	if !ok || r.id != x.req.id {
		t.Fatal(x.req, r)
	}
	if _, more := <-x.done; more || x.cancel() {
		t.Fatal("double completion")
	}
	return r
}

func TestFillAndTimeout(t *testing.T) {
	b, f := setup(t, defaults, prices)
	var tickets []*ticket
	for range 32 {
		tickets = append(tickets, add(t, b))
	}
	for _, x := range tickets {
		r := once(t, x)
		if r.err != nil || r.size != 32 || r.wait != 0 {
			t.Fatal(r)
		}
	}
	a := add(t, b)
	f.advance(5 * time.Millisecond)()
	z := add(t, b)
	f.advance(time.Millisecond - time.Nanosecond)()
	if !a.cancel() {
		t.Fatal("already completed")
	}
	if once(t, a).err != context.Canceled {
		t.Fatal("cancel")
	}
	f.advance(time.Nanosecond)()
	if r := once(t, z); r.size != 1 || r.wait != time.Millisecond {
		t.Fatal(r)
	}
}

func TestBoundaryAndStaleTimer(t *testing.T) {
	b, f := setup(t, defaults, prices)
	x := add(t, b)
	fire := f.advance(defaults.wait)
	y := add(t, b)
	fire()
	if r := once(t, x); r.size != 1 || r.wait != defaults.wait {
		t.Fatal(r)
	}
	z := add(t, b)
	b.close()
	for _, item := range []*ticket{y, z} {
		if r := once(t, item); r.size != 2 || r.wait != 0 {
			t.Fatal(r)
		}
	}
	if _, err := b.submit("A"); err != closed {
		t.Fatal(err)
	}
}

func TestMapping(t *testing.T) {
	failed := errors.New("no price")
	b, _ := setup(t, defaults, func(_ context.Context, v []request) ([]response, error) {
		return []response{{v[4].id, 54, nil}, {v[2].id, 0, failed}, {v[3].id, 10, nil}, {v[0].id, 11, nil}, {999, 1, nil}, {v[3].id, 20, nil}}, nil
	})
	x := []*ticket{add(t, b), add(t, b), add(t, b), add(t, b), add(t, b)}
	b.close()
	for i, want := range []error{nil, missing, failed, duplicate, nil} {
		if r := once(t, x[i]); r.err != want || r.price != []int{11, 0, 0, 0, 54}[i] {
			t.Fatal(i, r)
		}
	}
	b, _ = setup(t, defaults, func(context.Context, []request) ([]response, error) { return nil, failed })
	a, z := add(t, b), add(t, b)
	b.close()
	if once(t, a).err != failed || once(t, z).err != failed {
		t.Fatal("batch error")
	}
}

func TestBoundAndCancel(t *testing.T) {
	entered := make(chan []request, 2)
	release := make(chan struct{})
	var unblock sync.Once
	resume := func() { unblock.Do(func() { close(release) }) }
	b, f := setup(t, config{2, 2, time.Second, time.Second}, func(ctx context.Context, in []request) ([]response, error) {
		entered <- in
		<-release
		return prices(ctx, in)
	})
	defer resume()
	empty := add(t, b)
	if !empty.cancel() || once(t, empty).err != context.Canceled {
		t.Fatal("empty cancellation")
	}
	f.advance(time.Second)()
	a, z := add(t, b), add(t, b)
	if in := <-entered; len(in) != 2 || in[0].id != a.req.id {
		t.Fatal(in)
	}
	if !a.cancel() || once(t, a).err != context.Canceled {
		t.Fatal("in-flight cancellation")
	}
	c, d := add(t, b), add(t, b)
	<-entered
	if _, err := b.submit("A"); err != full {
		t.Fatal(err)
	}
	f.advance(time.Millisecond)()
	resume()
	b.close()
	for _, x := range []*ticket{z, c, d} {
		if r := once(t, x); r.err != nil || r.service != time.Millisecond || r.wait != 0 {
			t.Fatal(r)
		}
	}
	if b.active != 0 || b.pending != nil {
		t.Fatal("work remains")
	}
}

func TestCloseRace(t *testing.T) {
	b, f := setup(t, defaults, prices)
	first := add(t, b)
	fire := f.advance(defaults.wait)
	gate := make(chan struct{})
	var wg sync.WaitGroup
	accepted := make(chan *ticket, 128)
	for i := range 128 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			x, err := b.submit("X")
			if err == nil {
				accepted <- x
				if i%2 == 0 {
					x.cancel()
				}
			} else if err != closed && err != full {
				t.Error(err)
			}
		}()
	}
	for _, fn := range []func(){b.close, b.close, fire, func() { first.cancel() }} {
		wg.Add(1)
		go func() { defer wg.Done(); <-gate; fn() }()
	}
	close(gate)
	wg.Wait()
	close(accepted)
	once(t, first)
	ids := map[uint64]bool{first.req.id: true}
	for x := range accepted {
		r := once(t, x)
		if ids[r.id] || (r.err != nil && r.err != context.Canceled) {
			t.Fatal(r)
		}
		ids[r.id] = true
	}
	if uint64(len(ids)) != b.next || b.active != 0 || b.pending != nil {
		t.Fatal("ledger mismatch")
	}
}

func TestConfig(t *testing.T) {
	for _, c := range []config{{0, 1, 1, 1}, {33, 1, 1, 1}, {1, 0, 1, 1}, {1, 17, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, -1}} {
		if _, err := newBatcher(c, wall{}, prices); err == nil {
			t.Fatal(c)
		}
	}
	b, _ := setup(t, defaults, prices)
	if _, err := b.submit(""); err == nil {
		t.Fatal("empty SKU")
	}
}
