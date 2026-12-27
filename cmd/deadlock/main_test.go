package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Re-exec the test binary without starting another test run.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == childFlag {
		switch os.Args[2] {
		case "opposite", "ordered":
			child(os.Args[2] == "opposite")
		case "failure":
			fmt.Fprintln(os.Stdout, "W1 hold A")
			fmt.Fprintln(os.Stderr, "synthetic failure")
			os.Exit(7)
		case "hang":
			// No lock evidence. The parent must cut this short.
			<-time.After(time.Minute)
		default:
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestReplay(t *testing.T) {
	for _, tc := range []struct {
		events, want string
	}{
		{"W1 hold A\nW2 hold B\nW2 blocked A\n", ""},
		{"W2 hold B\nW1 hold A\nW1 blocked B\nW2 blocked A\n", "W1 -> B -> W2 -> A -> W1"},
		{"W1 hold B\nW2 hold A\nW2 blocked B\nW1 blocked A\n", "W1 -> A -> W2 -> B -> W1"},
	} {
		got, err := replay(tc.events)
		if err != nil || got.cycle() != tc.want || got.complete() {
			t.Fatal(got, err)
		}
	}
	for _, bad := range []string{"", "W1 hold", "W3 hold A", "W1 hold A\nW2 hold A", "W1 hold A\nW1 blocked B", "W2 release B", "W1 hold A\nW2 hold B\nW1 blocked A", "W1 wait A"} {
		if _, err := replay(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestFragmentedOutput(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	c := capture{stop: stop}
	for _, p := range []string{"W2 ho", "ld B\nW1 hold A\nW2 blocked A\n", "W1 blocked B"} {
		if _, err := c.Write([]byte(p)); err != nil || ctx.Err() != nil {
			t.Fatal("premature stop", err)
		}
	}
	if _, err := c.Write([]byte("\n")); err != nil || ctx.Err() == nil {
		t.Fatal("missed cycle", err)
	}
}

func checkPair(t *testing.T) {
	t.Helper()
	for _, mode := range []string{"opposite", "ordered"} {
		o, err := runChild(context.Background(), mode)
		if err != nil || !o.reaped {
			t.Errorf("%s: %v %+v", mode, err, o)
			return
		}
		tr, err := replay(o.events)
		if err != nil {
			t.Error(err)
			return
		}
		if mode == "opposite" {
			if o.cycle != "W1 -> B -> W2 -> A -> W1" || len(strings.Fields(o.events)) != 12 {
				t.Error(o.events)
			}
		} else if o.cycle != "" || !tr.complete() || o.detected {
			t.Error(o.events)
		}
	}
}

func TestChildren(t *testing.T) { checkPair(t) }

func TestConcurrentParents(t *testing.T) {
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checkPair(t)
		}()
	}
	wg.Wait()
}

func TestFailureReaped(t *testing.T) {
	o, err := runChild(context.Background(), "failure")
	if err == nil || !o.reaped || o.cycle != "" || !strings.Contains(o.stderr, "synthetic failure") {
		t.Fatal(o, err)
	}
}

func TestTimeoutIsNotEvidence(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	o, err := runChild(ctx, "hang")
	if !errors.Is(err, context.DeadlineExceeded) || !o.reaped || o.cycle != "" {
		t.Fatal(o, err)
	}
}

func TestAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o, err := runChild(ctx, "ordered")
	if !errors.Is(err, context.Canceled) || o.reaped {
		t.Fatal(o, err)
	}
}
