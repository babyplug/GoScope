package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Re-execute the test binary with the CLI child protocol.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "-child" {
		if os.Args[2] == "malformed" {
			fmt.Print("invalid JSON")
			return
		}
		main()
		return
	}
	os.Exit(m.Run())
}

func TestChildren(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOGC", "77")
	t.Setenv("GOMEMLIMIT", "96MiB")
	t.Setenv("GOMAXPROCS", "2")
	for _, gc := range levels {
		for _, mode := range []string{timed, sampled} {
			r, err := child(context.Background(), exe, gc, mode)
			if err != nil {
				t.Fatalf("GOGC=%d %s: %v", gc, mode, err)
			}
			if r.LiveBytes != 8<<20 || r.Checksum != 2368576 {
				t.Fatalf("unexpected result: %+v", r)
			}
		}
	}
	if os.Getenv("GOGC") != "77" || os.Getenv("GOMEMLIMIT") != "96MiB" || os.Getenv("GOMAXPROCS") != "2" {
		t.Fatal("child configuration leaked into parent")
	}
}

func TestChildErrors(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := child(ctx, exe, 100, timed); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	if _, err := child(expired, exe, 100, sampled); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline: %v", err)
	}
	for mode, msg := range map[string]string{"bad": "unknown child mode", "malformed": "decode child"} {
		if _, err := child(context.Background(), exe, 100, mode); err == nil || !strings.Contains(err.Error(), msg) {
			t.Fatalf("%s: %v", mode, err)
		}
	}
}

func TestZeroCollectionsAndValidation(t *testing.T) {
	good := result{Mode: timed, GOGC: 50, Limit: memoryLimit, Procs: procs, LiveBytes: 8 << 20, Checksum: 2368576, Elapsed: time.Second, TotalAlloc: rounds * blockSize}
	if err := validate(good, 50, timed); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*result){
		func(r *result) { r.Checksum++ },
		func(r *result) { r.LiveBytes-- },
		func(r *result) { r.Limit++ },
		func(r *result) { r.GOGC++ },
		func(r *result) { r.Procs++ },
		func(r *result) { r.Samples++ },
	} {
		bad := good
		change(&bad)
		if validate(bad, 50, timed) == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

func TestCorruptLiveBlock(t *testing.T) {
	var live ring
	live[0] = block(rounds + 1)
	live[0][4096] ^= 1
	var r result
	if err := r.verifyLive(&live); err == nil || !strings.Contains(err.Error(), "offset 4096") {
		t.Fatalf("corruption: %v", err)
	}
}
