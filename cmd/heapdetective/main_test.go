package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestChurn(t *testing.T) {
	if len(scratch(0)) != scratchBytes {
		t.Fatal("wrong scratch size")
	}
	for _, tc := range []struct{ n, want int }{{0, 0}, {4, 6}, {258, 32641}, {requests, 522240}} {
		if got := churn(tc.n); got != tc.want {
			t.Fatalf("churn(%d)=%d want %d", tc.n, got, tc.want)
		}
	}
}

func TestCache(t *testing.T) {
	if len(cache(0)) != 0 {
		t.Fatal("nonempty cache")
	}
	kept := cache(pages)
	if len(kept) != pages {
		t.Fatal("wrong page count")
	}
	for i, p := range kept {
		if len(p) != pageBytes || p[0] != byte(i) {
			t.Fatalf("bad page %d", i)
		}
		p[len(p)-1] = byte(i + 1)
	}
	for i, p := range kept {
		if p[len(p)-1] != byte(i+1) {
			t.Fatalf("page %d aliases another", i)
		}
	}
}

func TestHeapProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "heap.pprof")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	kept := cache(2)
	writeErr := capture(f, kept)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	if kept[1][0] != 1 {
		t.Fatal("lost retained data")
	}
	// Parse the actual profile. Do not assert sample counts, rankings or sizes.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "go", "tool", "pprof", "-raw", "-symbolize=none", path).CombinedOutput()
	if err != nil {
		t.Fatalf("pprof: %v: %s", err, raw)
	}
	for _, field := range []string{"alloc_space/bytes", "inuse_space/bytes"} {
		if !bytes.Contains(raw, []byte(field)) {
			t.Fatalf("missing %s", field)
		}
	}
	if err := run(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected overwrite protection, got %v", err)
	}
}
