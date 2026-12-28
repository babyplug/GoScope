package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

const four = "ORD-000001,0001\nORD-000002,0002\nORD-000003,0003\nORD-000004,0004\n"

func TestExport(t *testing.T) {
	for _, tc := range []struct {
		orders, size, calls, tail int
	}{
		{0, 0, 0, 0}, {0, 64, 0, 0},
		{1, 64, 1, 16}, {4, 0, 4, 0}, {4, 8, 4, 0},
		{4, 16, 4, 16}, {4, 40, 2, 24}, {4, 64, 1, 64},
		{4, 65, 1, 64}, {4, maxBuffer, 1, 64},
	} {
		t.Run(fmt.Sprintf("orders=%d/size=%d", tc.orders, tc.size), func(t *testing.T) {
			var dst bytes.Buffer
			got, err := export(&dst, tc.orders, tc.size)
			n := 16 * tc.orders
			want := stats{attempts: tc.orders, accepted: n, calls: tc.calls, written: n, tail: tc.tail}
			if err != nil || got != want || dst.String() != four[:n] {
				t.Fatalf("got %+v err=%v data=%q, want %+v and %q", got, err, dst.String(), want, four[:n])
			}
		})
	}
}

func TestBatch(t *testing.T) {
	// Construct a separate oracle without the exporter's formatting code.
	const orders = 1001
	var want strings.Builder
	for id := 1; id <= orders; id++ {
		digits := strconv.Itoa(id)
		want.WriteString("ORD-" + strings.Repeat("0", 6-len(digits)) + digits)
		want.WriteString(",000" + strconv.Itoa((id-1)%9+1) + "\n")
	}
	for _, tc := range []struct{ size, calls, tail int }{
		{0, 1001, 0}, {64, 251, 16}, {256, 63, 144}, {4096, 4, 3728},
	} {
		t.Run(strconv.Itoa(tc.size), func(t *testing.T) {
			t.Parallel()
			var dst bytes.Buffer
			s, err := export(&dst, orders, tc.size)
			if err != nil || s.attempts != orders || s.written != want.Len() || s.accepted != s.written ||
				s.calls != tc.calls || s.tail != tc.tail || dst.String() != want.String() {
				t.Fatalf("size=%d: %+v err=%v", tc.size, s, err)
			}
		})
	}
}

func TestFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		size, cut int
		stage     string
		want      stats
	}{
		{"direct-zero", 0, 0, "write row 1", stats{attempts: 1, calls: 1}},
		{"direct-partial", 0, 19, "write row 2", stats{attempts: 2, accepted: 19, calls: 2, written: 19}},
		{"bypass", 8, 19, "write row 2", stats{attempts: 2, accepted: 19, calls: 2, written: 19}},
		{"automatic", 40, 19, "write row 3", stats{attempts: 3, accepted: 40, calls: 1, written: 19}},
		{"final-zero", 64, 0, "final flush", stats{attempts: 4, accepted: 64, calls: 1, tail: 64}},
		{"final-partial", 64, 19, "final flush", stats{attempts: 4, accepted: 64, calls: 1, written: 19, tail: 64}},
		{"final-after-write", 40, 43, "final flush", stats{attempts: 4, accepted: 64, calls: 2, written: 43, tail: 24}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := &cutSink{cut: tc.cut}
			got, err := export(dst, 4, tc.size)
			if !errors.Is(err, errSink) || !strings.HasPrefix(err.Error(), tc.stage+": ") ||
				got != tc.want || dst.data.String() != four[:tc.cut] {
				t.Fatalf("got %+v err=%v data=%q, want %+v at %s and %q", got, err, dst.data.String(), tc.want, tc.stage, four[:tc.cut])
			}
		})
	}
}

type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

func TestWriterResults(t *testing.T) {
	for _, size := range []int{0, 8, 64} {
		for _, tc := range []struct {
			n         int
			err, want error
		}{
			{0, nil, io.ErrShortWrite}, {3, nil, io.ErrShortWrite}, {16, errSink, errSink},
		} {
			// A broken short writer must not cause a retry loop. Also preserve
			// errors that arrive alongside a full byte count.
			called := false
			dst := writeFunc(func(p []byte) (int, error) {
				if called || string(p) != four[:16] {
					t.Fatalf("unexpected write %q", p)
				}
				called = true
				return tc.n, tc.err
			})
			got, err := export(dst, 1, size)
			if !errors.Is(err, tc.want) || got.calls != 1 || got.written != tc.n {
				t.Fatalf("size=%d n=%d got %+v err=%v want %v", size, tc.n, got, err, tc.want)
			}
		}
	}
}

func TestBounds(t *testing.T) {
	for _, tc := range []struct{ orders, size int }{
		{-1, 0}, {maxOrders + 1, 64}, {1, -1}, {1, maxBuffer + 1},
	} {
		if got, err := export(io.Discard, tc.orders, tc.size); err == nil || got != (stats{}) {
			t.Fatalf("accepted %+v: %+v err=%v", tc, got, err)
		}
	}
	got, err := export(io.Discard, maxOrders, maxBuffer)
	if err != nil || got.written != 16*maxOrders || got.accepted != got.written {
		t.Fatalf("at bounds: %+v err=%v", got, err)
	}
}
