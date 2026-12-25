package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExactOutput(t *testing.T) {
	cases := []struct {
		data report
		want string
	}{
		{input, expected},
		{report{}, "\n(empty)\n"},
		{report{"รายการว่าง", []item{}}, "รายการว่าง\n(empty)\n"},
		{report{"", []item{{"", 0}}}, "\n- : 0\n"},
		{report{"ผล & <ไทย>", []item{{"กุ้ง", 42}, {"ชา", -1}}}, "ผล & <ไทย>\n- กุ้ง: 42\n- ชา: -1\n"},
	}
	for _, mode := range []string{"each", "once"} {
		parsed, err := prepare(mode)
		if err != nil {
			t.Fatal(err)
		}
		if (parsed == nil) != (mode == "each") {
			t.Fatalf("wrong parse policy: %s", mode)
		}
		var dst bytes.Buffer
		for _, tc := range cases {
			if err := render(&dst, parsed, &tc.data); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(dst.Bytes(), []byte(tc.want)) {
				t.Fatalf("%s got %q want %q", mode, dst.Bytes(), tc.want)
			}
		}
		for _, n := range []int{1, 17, 100} {
			size, err := requests(parsed, n)
			if err != nil || size != int64(n*len(expected)) {
				t.Fatalf("%s n=%d bytes=%d err=%v", mode, n, size, err)
			}
		}
	}
}

func TestProfiles(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, mode := range []string{"each", "once"} {
		path := filepath.Join(dir, mode+".pprof")
		if err := run(mode, path, 500); err != nil {
			t.Fatal(err)
		}
		// Check readability only. Short test profiles can have few or no samples.
		if out, err := exec.Command("go", "tool", "pprof", "-top", exe, path).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", mode, err, out)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProfileGuards(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cpu.pprof")
	for _, mode := range []string{"both", "invalid"} {
		if err := run(mode, path, 10); err == nil {
			t.Fatalf("accepted %s", mode)
		}
	}
	for _, n := range []int{-1, 0, maxRequests + 1} {
		if err := run("once", path, n); err == nil {
			t.Fatalf("accepted n=%d", n)
		}
	}
	fail := errors.New("work failed")
	if err := profile(path, func() error { return fail }); !errors.Is(err, fail) {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial profile: %v", err)
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run("each", path, 1); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing file error, got %v", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "keep" {
		t.Fatalf("existing file changed: %q %v", b, err)
	}
}

func BenchmarkReport(b *testing.B) {
	for _, mode := range []string{"each", "once"} {
		b.Run(mode, func(b *testing.B) {
			parsed, err := prepare(mode)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			size, err := requests(parsed, b.N)
			b.StopTimer()
			if err != nil || size != int64(b.N)*int64(len(expected)) {
				b.Fatalf("bytes=%d err=%v", size, err)
			}
		})
	}
}
