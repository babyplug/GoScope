package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/trace"
	"testing"
)

func TestTraceParity(t *testing.T) {
	for _, slow := range []string{slowWorker, slowCollector} {
		t.Run(slow, func(t *testing.T) {
			plain, err := measure(slow, "")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "trace.out")
			recorded, err := measure(slow, path)
			if err != nil {
				t.Fatal(err)
			}
			if recorded.sum != plain.sum || plain.sum != 38024 {
				t.Fatalf("checksums plain=%d traced=%d", plain.sum, recorded.sum)
			}
			if trace.IsEnabled() {
				t.Fatal("trace still active")
			}
			cmd := exec.Command("go", "tool", "trace", "-pprof=sync", path)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			profile, err := cmd.Output()
			if err != nil || len(profile) == 0 {
				t.Fatalf("sync profile: %v %s", err, stderr.String())
			}
		})
	}
}

func TestOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.out")
	if err := run("both", path); err == nil {
		t.Fatal("ambiguous trace selection accepted")
	}
	if _, err := measure("invalid", path); err == nil {
		t.Fatal("unknown stage accepted")
	}
	fail := errors.New("failed run")
	if err := record(path, func() error { return fail }); !errors.Is(err, fail) {
		t.Fatalf("got %v", err)
	}
	if trace.IsEnabled() {
		t.Fatal("trace still active after error")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial file: %v", err)
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := measure(slowWorker, path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("want existing file error, got %v", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "keep" {
		t.Fatalf("file changed: %q %v", b, err)
	}
}

func TestVerify(t *testing.T) {
	valid := make([]result, jobs)
	for i := range valid {
		valid[jobs-1-i] = result{i, (i + 1) * (i + 1)}
	}
	if _, err := verify(valid); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(valid[1:]); err == nil {
		t.Fatal("missing ID accepted")
	}
	for _, bad := range []result{valid[1], {-1, 0}, {jobs, 0}, {jobs - 1, 1}} {
		valid[0] = bad
		if _, err := verify(valid); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}
