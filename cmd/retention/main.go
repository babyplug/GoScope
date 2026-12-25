// Command retention compares two ways to keep a small part of a large buffer.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"
)

const (
	bufferSize = 8 << 20
	keepSize   = 64
)

type sample struct {
	Before, After uint64
	Data          []byte
}

func retain(buf []byte, clone bool) []byte {
	// Limit capacity in both cases. A full slice expression still aliases buf.
	part := buf[:keepSize:keepSize]
	if clone {
		dst := make([]byte, keepSize)
		copy(dst, part)
		return dst
	}
	return part
}

func create(clone bool) []byte {
	buf := make([]byte, bufferSize)
	for i := range buf {
		buf[i] = byte(i + 1)
	}
	return retain(buf, clone)
}

func snapshot() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

func saveProfile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	writeErr := pprof.WriteHeapProfile(f)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}

func measure(mode, path string, out io.Writer) error {
	if mode != "slice" && mode != "copy" {
		return fmt.Errorf("unknown mode %q", mode)
	}
	runtime.GC()
	before := snapshot()
	data := create(mode == "copy")
	// Give the sampled profile another GC cycle to account for frees.
	runtime.GC()
	runtime.GC()
	after := snapshot()
	var err error
	if path != "" {
		err = saveProfile(path)
	}
	runtime.KeepAlive(data)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(sample{before, after, data})
}

// Output starts and waits for exactly one child, including on timeout.
func child(ctx context.Context, exe, mode, dir string) (sample, error) {
	path := ""
	if dir != "" {
		path = filepath.Join(dir, mode+".pprof")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-child", mode, path)
	raw, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return sample{}, ctx.Err()
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return sample{}, fmt.Errorf("%s: %w: %s", mode, err, exit.Stderr)
		}
		return sample{}, err
	}
	var s sample
	if err := json.Unmarshal(raw, &s); err != nil {
		return sample{}, err
	}
	return s, nil
}

func compare(ctx context.Context, exe, dir string, out io.Writer) error {
	a, err := child(ctx, exe, "slice", dir)
	if err != nil {
		return err
	}
	b, err := child(ctx, exe, "copy", dir)
	if err != nil {
		return err
	}
	if len(a.Data) != keepSize || !bytes.Equal(a.Data, b.Data) {
		return fmt.Errorf("retained data mismatch")
	}
	fmt.Fprintf(out, "%s %s/%s | HeapAlloc (bytes) | 8 MiB source\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	for i, s := range []sample{a, b} {
		fmt.Fprintf(out, "%s before=%d after=%d delta=%+d\n", []string{"slice", "copy"}[i], s.Before, s.After, int64(s.After)-int64(s.Before))
	}
	fmt.Fprintln(out, "content equal: 64 bytes")
	return nil
}

func run() error {
	if len(os.Args) == 4 && os.Args[1] == "-child" {
		return measure(os.Args[2], os.Args[3], os.Stdout)
	}
	dir := flag.String("profiles", "", "directory for slice.pprof and copy.pprof (never overwrite)")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if *dir != "" {
		if err := os.MkdirAll(*dir, 0700); err != nil {
			return err
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return compare(context.Background(), exe, *dir, os.Stdout)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
