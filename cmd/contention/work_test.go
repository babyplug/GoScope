package main

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestSmooth(t *testing.T) {
	var pulse, want row
	pulse[64] = 255
	copy(want[56:], []byte{1, 2, 5, 9, 15, 23, 30, 36, 39, 36, 30, 23, 15, 9, 5, 2, 1})
	if got := smooth(pulse); got != want {
		t.Fatalf("pulse response = %v", got)
	}
	var white row
	for i := range white {
		white[i] = 255
	}
	if smooth(white) != white {
		t.Fatal("white row changed")
	}
}

func TestResults(t *testing.T) {
	for _, size := range []int{0, 1, 7, 257} {
		in := dataset(size)
		want := result{output: make([]row, size), count: size}
		for i, x := range in {
			want.output[i] = smooth(x)
			want.sum += uint64(want.output[i][64])
		}
		for _, n := range []int{1, 3, workers} {
			for _, m := range modes {
				if err := check(process(in, n, m.apply), want); err != nil {
					t.Fatalf("%s size=%d workers=%d: %v", m.name, size, n, err)
				}
			}
		}
	}
}

func TestSharedInput(t *testing.T) {
	in := dataset(131)
	original := slices.Clone(in)
	want := reference(original)
	var got [2]result
	var done sync.WaitGroup
	for i, m := range modes {
		done.Add(1)
		go func() {
			defer done.Done()
			got[i] = process(in, workers, m.apply)
		}()
	}
	done.Wait()
	for i, r := range got {
		if err := check(r, want); err != nil {
			t.Fatalf("%s: %v", modes[i].name, err)
		}
	}
	if !slices.Equal(in, original) {
		t.Fatal("input mutated")
	}
	got[0].output[0][0]++
	if !slices.Equal(got[1].output, want.output) {
		t.Fatal("results share storage")
	}
	got[1].output[1][0]++
	if !slices.Equal(in, original) {
		t.Fatal("output aliases input")
	}
}

func TestProfileOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep")
	for _, args := range [][3]string{
		{"inside", "", path}, {"", "mutex", path}, {"both", "block", path},
		{"outside", "cpu", path}, {"outside", "mutex", ""},
	} {
		if run(args[0], args[1], args[2]) == nil {
			t.Fatalf("accepted %q", args)
		}
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if save("mutex", path) == nil {
		t.Fatal("accepted existing path")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "keep" {
		t.Fatal("existing data lost")
	}
}

func BenchmarkBatch(b *testing.B) {
	in := dataset(rows)
	want := reference(in)
	for _, m := range modes {
		b.Run(m.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(rows * int64(len(row{})))
			var got result
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got = process(in, workers, m.apply)
			}
			b.StopTimer()
			if err := check(got, want); err != nil {
				b.Fatal(err)
			}
		})
	}
}
