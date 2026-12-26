package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Check the exact event prefix while the selected resource is still held.
// No timer or latency threshold determines whether these tests pass.
func TestGates(t *testing.T) {
	for _, p := range cases {
		t.Run(string(p), func(t *testing.T) {
			held := 0
			s, err := trial(context.Background(), p, func(_ context.Context, s sample) {
				held++
				prefix := map[phase]int{connection: 1, header: 3, body: 5}[p]
				for i, ts := range []time.Time{s.get, s.got, s.wrote, s.first, s.headers, s.eof} {
					if ts.IsZero() != (i >= prefix) {
						t.Errorf("event %d at %s gate: %+v", i, p, s)
					}
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if !s.reused || s.eof.IsZero() || (p == baseline && held != 0) || (p != baseline && held != 1) {
				t.Fatal(held, s)
			}
		})
	}
}

func TestCancel(t *testing.T) {
	for _, p := range []phase{connection, header, body} {
		t.Run(string(p), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			reached := false
			_, err := trial(ctx, p, func(_ context.Context, _ sample) { reached = true; cancel() })
			if !reached || !errors.Is(err, context.Canceled) {
				t.Fatal(reached, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := trial(ctx, baseline, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

type trackedBody struct {
	io.Reader
	closed   bool
	closeErr error
}

func (b *trackedBody) Close() error { b.closed = true; return b.closeErr }

func TestConsume(t *testing.T) {
	for _, tc := range []struct {
		status      int
		proto, data string
		closeErr    error
		valid       bool
	}{
		{200, "HTTP/1.1", payload, nil, true},
		{500, "HTTP/1.1", payload, nil, false},
		{200, "HTTP/1.1", "truncated", nil, false},
		{200, "HTTP/2.0", payload, nil, false},
		{200, "HTTP/1.1", payload, io.ErrClosedPipe, false},
	} {
		reader := strings.NewReader(tc.data)
		b := &trackedBody{Reader: reader, closeErr: tc.closeErr}
		end, err := consume(&http.Response{Body: b, StatusCode: tc.status, Proto: tc.proto})
		if !b.closed || reader.Len() != 0 || (err == nil) != tc.valid || end.IsZero() == tc.valid {
			t.Fatal(tc, err)
		}
	}
}

func TestTraceValidation(t *testing.T) {
	if (sample{}).validate() == nil {
		t.Fatal("missing events accepted")
	}
	now := time.Now()
	s := sample{get: now, got: now, wrote: now, first: now, headers: now, eof: now}
	if s.validate() == nil {
		t.Fatal("fresh connection accepted")
	}
	s.reused = true
	if err := s.validate(); err != nil {
		t.Fatal(err)
	}
	s.first = now.Add(-time.Second)
	if s.validate() == nil {
		t.Fatal("unordered events accepted")
	}
	if summary([]time.Duration{9, 4, 3, 2, 8}) != "4ns [2ns,9ns]" {
		t.Fatal("summary")
	}
}
