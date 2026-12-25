package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Re-execute the test binary through the same child entry point as the CLI.
func TestMain(m *testing.M) {
	if len(os.Args) == 4 && os.Args[1] == "-child" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestOwnership(t *testing.T) {
	buf := make([]byte, 128)
	for i := range buf {
		buf[i] = byte(i + 1)
	}
	alias, independent := retain(buf, false), retain(buf, true)
	for _, data := range [][]byte{alias, independent} {
		if len(data) != 64 || cap(data) != 64 || !bytes.Equal(data, buf[:64]) {
			t.Fatal("expected first 64 bytes with capacity 64")
		}
	}
	buf[0] = 99
	if alias[0] != 99 || independent[0] != 1 {
		t.Fatal("unexpected backing storage")
	}
}

func TestChildrenAndProfiles(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var result bytes.Buffer
	if err := compare(context.Background(), exe, dir, &result); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(result.Bytes(), []byte("content equal: 64 bytes")) {
		t.Fatal(result.String())
	}
	for _, mode := range []string{"slice", "copy"} {
		path := filepath.Join(dir, mode+".pprof")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(io.Discard, r)
		closeErr := r.Close()
		if err != nil || closeErr != nil || n == 0 {
			t.Fatalf("%s: invalid profile", mode)
		}
		if err := saveProfile(path); !errors.Is(err, os.ErrExist) {
			t.Fatalf("overwrite check: %v", err)
		}
		unchanged, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(raw, unchanged) {
			t.Fatal("existing profile changed")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
}

func TestCanceledAndInvalid(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dir := t.TempDir()
	if _, err := child(ctx, exe, "slice", dir); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := child(context.Background(), exe, "unknown", dir); err == nil {
		t.Fatal("invalid child succeeded")
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
}
