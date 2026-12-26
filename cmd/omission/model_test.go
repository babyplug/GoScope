package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func replay(t *testing.T, c config, m mode) ([]event, stats) {
	t.Helper()
	rows, err := simulate(c, m)
	if err != nil {
		t.Fatal(err)
	}
	s, err := reconcile(rows, c.offers)
	if err != nil || s.submitted+s.missed != c.offers || s.submitted != s.completed || len(s.fromDue) != s.completed {
		t.Fatal(err, s.submitted, s.missed)
	}
	return rows, s
}

func TestPause(t *testing.T) {
	a, x := replay(t, standard, closed)
	b, y := replay(t, standard, open)
	first := event{200, 2000, 2000, 2500, 2505, ""}
	if a[200] != first || b[200] != first {
		t.Fatal(a[200], b[200])
	}
	for id := 201; id < 250; id++ {
		if a[id].missed != "busy" || b[id].sent != id*10 || b[id].start != 2500+(id-200)*5 {
			t.Fatal(a[id], b[id])
		}
	}
	if a[250] != (event{250, 2500, 2505, 2505, 2510, ""}) || x.fromDue[201] != 10 || x.fromSend[201] != 5 {
		t.Fatal(a[250])
	}
	if b[300] != (event{300, 3000, 3000, 3000, 3005, ""}) {
		t.Fatal(b[300])
	}
	if x.missed != 49 || x.late != 1 || y.missed != 0 || y.late != 0 {
		t.Fatal(x.missed, x.late, y.missed, y.late)
	}
	for _, tc := range []struct {
		v    []int
		want [3]int
	}{
		{x.fromDue, [3]int{5, 5, 5}}, {y.fromDue, [3]int{5, 255, 455}},
		{y.queue, [3]int{0, 250, 450}}, {y.service, [3]int{5, 5, 5}},
	} {
		if got, ok := ranks(tc.v); !ok || got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
}

func TestFullAndDrain(t *testing.T) {
	c := config{offers: 6, interval: 5, service: 5, pauseFor: 10, capacity: 2}
	rows, s := replay(t, c, open)
	want := []event{
		{0, 0, 0, 10, 15, ""}, {1, 5, 5, 15, 20, ""}, {2, 10, -1, -1, -1, "full"},
		{3, 15, 15, 20, 25, ""}, {4, 20, 20, 25, 30, ""}, {5, 25, 25, 30, 35, ""},
	}
	if !slices.Equal(rows, want) || s.completed != 5 || s.missed != 1 {
		t.Fatal(rows)
	}
}

func TestBoundaries(t *testing.T) {
	c := config{offers: 3, interval: 10, service: 5, pauseAt: 5, pauseFor: 10, capacity: 1}
	if a, b := c.serve(0); a != 0 || b != 5 {
		t.Fatal(a, b)
	}
	if a, b := c.serve(1); a != 1 || b != 16 {
		t.Fatal(a, b)
	}
	if a, b := c.serve(15); a != 15 || b != 20 {
		t.Fatal(a, b)
	}
	c.pauseFor = 0
	a, _ := replay(t, c, closed)
	b, _ := replay(t, c, open)
	if !slices.Equal(a, b) {
		t.Fatal(a, b)
	}
	c.service = 20
	a, _ = replay(t, c, closed)
	if a[1].missed != "busy" || a[2].sent != 20 {
		t.Fatal(a)
	}
}

func TestZeroAndInvalid(t *testing.T) {
	c := standard
	c.offers = 0
	var out bytes.Buffer
	if err := demo(&out, c, false); err != nil || strings.Count(out.String(), "n=0 n/a") != 8 || strings.Contains(out.String(), "NaN") {
		t.Fatal(err, out.String())
	}
	if _, ok := ranks(nil); ok {
		t.Fatal("empty percentile")
	}
	for _, bad := range []config{{}, {offers: -1, interval: 1, service: 1, capacity: 1}, {offers: 1, interval: 1, service: 1, capacity: 0}} {
		if _, err := simulate(bad, open); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := simulate(standard, "bad"); err == nil {
		t.Fatal("unknown mode")
	}
}

func TestRejectBrokenLedger(t *testing.T) {
	for _, rows := range [][]event{nil, {{id: 1}}, {{id: 0, missed: "busy"}}, {{id: 0, done: -1}}} {
		if _, err := reconcile(rows, 1); err == nil {
			t.Fatal(rows)
		}
	}
}

func TestTrace(t *testing.T) {
	var out bytes.Buffer
	if err := demo(&out, standard, true); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"closed 201 2010 - - - busy", "open 201 2010 2010 2505 2510 completed", "closed 250 2500 2505 2505 2510 completed"} {
		if !strings.Contains(out.String(), line) {
			t.Fatal(line)
		}
	}
}
