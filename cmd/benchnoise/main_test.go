package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestTotals(t *testing.T) {
	rows := orders()
	if len(rows) != 4096 {
		t.Fatal("unexpected input size")
	}
	saved := slices.Clone(rows)
	for _, tc := range []struct {
		in   []order
		want int64
	}{
		{nil, 0}, {[]order{{12, 3}, {5, 2}, {12, 1}}, 58}, {rows, checksum},
	} {
		if a, b := indexed(tc.in), values(tc.in); a != tc.want || b != tc.want {
			t.Fatalf("A=%d B=%d want %d", a, b, tc.want)
		}
	}
	if !slices.Equal(saved, rows) {
		t.Fatal("mutated input")
	}
}

func TestSchedule(t *testing.T) {
	trials := schedule()
	if len(trials) != 40 {
		t.Fatal(len(trials))
	}
	for i, s := range trials {
		want := trial{"control", []string{"AB", "AB", "BA", "BA"}[i%4], string("ABBA"[i%4]), "A"}
		if i >= 20 {
			want.phase = "compare"
			want.method = want.side
		}
		if s != want {
			t.Fatalf("sample %d got %+v want %+v", i, s, want)
		}
	}
}

func TestObservation(t *testing.T) {
	const good = "BenchmarkOrders\t111 12.5 ns/op 0 B/op 0 allocs/op"
	if got, err := observation("pkg: example\n" + good + "\nPASS\n"); err != nil || got != good {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"PASS", good + "\n" + good, "BenchmarkOrders 1",
		strings.Replace(good, "111", "0", 1), strings.Replace(good, "ns/op", "ms/op", 1),
		strings.Replace(good, "Orders", "Other", 1), strings.Replace(good, "12.5", "NaN", 1),
		strings.Replace(good, "12.5", "-1", 1)} {
		if _, err := observation(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

// Use the iteration field as a sequence tag, never as timing evidence.
func TestPairRouting(t *testing.T) {
	var methods strings.Builder
	logs, err := gather(func(method string) (string, error) {
		methods.WriteString(method)
		return fmt.Sprintf("pkg: example\nBenchmarkOrders %d 1 ns/op 0 B/op 0 allocs/op\nPASS\n", methods.Len()), nil
	})
	if err != nil || len(logs) != 8 || methods.String() != strings.Repeat("A", 20)+strings.Repeat("ABBA", 5) {
		t.Fatal(methods.String(), err)
	}
	for phase, base := range map[string]int{"control": 0, "compare": 20} {
		for suffix, offset := range map[string]int{"AB-A": 1, "AB-B": 2, "BA-B": 3, "BA-A": 4} {
			name := phase + "-" + suffix + ".txt"
			if logs[name] == nil {
				t.Fatal(name)
			}
			_, rows, ok := strings.Cut(logs[name].String(), "pkg: example\n")
			var want strings.Builder
			for i := range 5 {
				fmt.Fprintf(&want, "BenchmarkOrders %d 1 ns/op 0 B/op 0 allocs/op\n", base+offset+4*i)
			}
			if !ok || rows != want.String() {
				t.Fatalf("%s got %q", name, rows)
			}
		}
	}
}

func TestFailedSample(t *testing.T) {
	fail := errors.New("child failed")
	logs, err := gather(func(string) (string, error) { return "", fail })
	if !errors.Is(err, fail) || logs != nil {
		t.Fatal(logs, err)
	}
}
