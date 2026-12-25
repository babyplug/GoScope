package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestConnections(t *testing.T) {
	for _, mode := range modes {
		for _, n := range []int{1, 6} {
			for _, serverClose := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/n%d/close%t", mode, n, serverClose), func(t *testing.T) {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					s, err := trial(ctx, mode, n, serverClose)
					if err != nil {
						t.Fatal(err)
					}
					want := int64(1)
					if serverClose || mode == newTransport {
						want = int64(n)
					}
					if s.requests != int64(n) || s.connections != want || s.closed != want || s.reused != int64(n)-want || len(s.later) != n-1 {
						t.Fatalf("got %+v, want %d connections, all closed", s, want)
					}
				})
			}
		}
	}
}

type trackedBody struct {
	reader   io.Reader
	eof      bool
	closes   int
	closeErr error
}

func (b *trackedBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	if err == io.EOF {
		b.eof = true
	}
	return n, err
}
func (b *trackedBody) Close() error { b.closes++; return b.closeErr }

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestConsume(t *testing.T) {
	for _, tc := range []struct {
		name        string
		status      int
		proto, body string
		valid       bool
	}{
		{"ok", 200, "HTTP/1.1", payload, true},
		{"status", 500, "HTTP/1.1", payload, false},
		{"body", 200, "HTTP/1.1", payload + "extra", false},
		{"protocol", 200, "HTTP/1.0", payload, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &trackedBody{reader: strings.NewReader(tc.body)}
			err := consume(&http.Response{StatusCode: tc.status, Proto: tc.proto, Body: body})
			if (err == nil) != tc.valid || !body.eof || body.closes != 1 {
				t.Fatalf("err=%v EOF=%v closes=%d", err, body.eof, body.closes)
			}
		})
	}
	closeErr := errors.New("close failed")
	body := &trackedBody{reader: brokenReader{}, closeErr: closeErr}
	err := consume(&http.Response{StatusCode: 200, Proto: "HTTP/1.1", Body: body})
	if !errors.Is(err, io.ErrUnexpectedEOF) || !errors.Is(err, closeErr) || body.closes != 1 {
		t.Fatalf("err=%v closes=%d", err, body.closes)
	}
}

func TestCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := trial(ctx, newTransport, 2, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
