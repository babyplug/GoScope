package main

import (
	"errors"
	"maps"
	"testing"
)

func TestParse(t *testing.T) {
	const fixture = `goroutine 123 [chan receive, 4 minutes]:
main.waitForJob(0x1)
        /example/main.go:11

goroutine 99 [chan receive]:
github.com/babyplug/GoScope/cmd/stackgroups.waitForJob(0x2)
        /other/main.go:18

goroutine 44 [chan send]:
main.sendResult(0x3)

goroutine 45 [running]:
main.sendResult(0x4)

goroutine 3 [chan receive]:
other.waitForJob(0x1)
main.waitForJob(0x2)
created by main.sendResult in goroutine 1

goroutine 8 [chan send]:
main.sendResultExtra()

goroutine 10 [chan receive]:
`
	want := counts{jobs: 2, results: 1, {"running", "sendResult"}: 1}
	if got := parse([]byte(fixture)); !maps.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if len(parse(nil)) != 0 {
		t.Fatal("nonempty groups")
	}
}

func TestCapture(t *testing.T) {
	calls := 0
	data, err := capture(func(b []byte, all bool) int {
		if !all {
			t.Fatal("expected all goroutines")
		}
		calls++
		if calls == 1 {
			return len(b)
		}
		if len(b) != 8192 {
			t.Fatal(len(b))
		}
		return copy(b, "complete")
	})
	if err != nil || string(data) != "complete" || calls != 2 {
		t.Fatal(string(data), calls, err)
	}
	calls = 0
	data, err = capture(func(b []byte, _ bool) int {
		calls++
		if len(b) > maxDump {
			t.Fatal("exceeded cap")
		}
		return len(b)
	})
	if !errors.Is(err, errTruncated) || data != nil || calls != 9 {
		t.Fatal("accepted partial dump", calls, err)
	}
}

func TestActualDrain(t *testing.T) {
	r, err := observe(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		phase       string
		got         counts
		read, write int
	}{
		{"before", r.before, 0, 0}, {"waiting", r.waiting, 4, 2}, {"jobs-drained", r.drained, 0, 2}, {"after", r.after, 0, 0},
	} {
		if tc.got[jobs] != tc.read || tc.got[results] != tc.write {
			t.Errorf("%s: %v", tc.phase, tc.got)
		}
	}
	if r.joined != 6 {
		t.Fatal(r.joined)
	}
}

func TestCleanupOnError(t *testing.T) {
	for _, failAt := range []int{2, 3} {
		calls := 0
		r, err := observe(func() (counts, error) {
			calls++
			if calls == failAt {
				return nil, errTruncated
			}
			if calls == 2 {
				return counts{jobs: readers, results: writers}, nil
			}
			return counts{}, nil
		})
		if !errors.Is(err, errTruncated) || r.joined != 6 {
			t.Fatal(failAt, r.joined, err)
		}
	}
}
