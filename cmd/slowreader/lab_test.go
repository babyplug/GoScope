package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func noFlush() error { return nil }

// The peer consumes only a prefix. Expiring the deadline while the rest
// has no reader unblocks Write without relying on scheduler timing.
func TestBlockedWrite(t *testing.T) {
	server, peer := net.Pipe()
	defer server.Close()
	defer peer.Close()
	var wg sync.WaitGroup
	var r writeResult
	wg.Add(1)
	go func() { defer wg.Done(); r = stream(context.Background(), server, noFlush, []byte("abcdefgh"), 8) }()
	buf := make([]byte, 3)
	_, readErr := io.ReadFull(peer, buf)
	deadlineErr := server.SetWriteDeadline(time.Unix(0, 0))
	wg.Wait()
	if readErr != nil || deadlineErr != nil || string(buf) != "abc" || r.accepted != 3 || r.stage != "write" || !errors.Is(r.err, os.ErrDeadlineExceeded) {
		t.Fatal(readErr, deadlineErr, r)
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 1, nil }

func TestStream(t *testing.T) {
	data := []byte("abcdefgh")
	var buf bytes.Buffer
	flushes := 0
	r := stream(context.Background(), &buf, func() error { flushes++; return nil }, data, 3)
	if r.err != nil || r.accepted != 8 || flushes != 3 || !bytes.Equal(buf.Bytes(), data) {
		t.Fatal(r, flushes)
	}
	r = stream(context.Background(), shortWriter{}, noFlush, data, 3)
	if r.accepted != 1 || r.err != io.ErrShortWrite {
		t.Fatal(r)
	}
	r = stream(context.Background(), io.Discard, func() error { return os.ErrDeadlineExceeded }, data, 3)
	if r.stage != "flush" || r.accepted != 3 || outcome(r.err) != "timeout" {
		t.Fatal(r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r = stream(ctx, io.Discard, func() error { cancel(); return nil }, data, 3)
	if r.stage != "context" || r.accepted != 3 || r.err != context.Canceled {
		t.Fatal(r)
	}
	if stream(ctx, io.Discard, noFlush, data, 0).err == nil {
		t.Fatal("accepted zero chunk")
	}
}

// Flush the first chunk, then gate the next write on client cancellation.
func TestClientCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan writeResult, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctrl := http.NewResponseController(w)
		done <- stream(req.Context(), w, func() error {
			if err := ctrl.Flush(); err != nil {
				return err
			}
			<-req.Context().Done()
			return nil
		}, []byte("abcd"), 2)
	}))
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 5 * time.Second
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2)
	_, err = io.ReadFull(resp.Body, buf)
	cancel()
	resp.Body.Close()
	r := <-done
	if err != nil || string(buf) != "ab" || r.accepted != 2 || r.err != context.Canceled {
		t.Fatal(err, r)
	}
}

func TestFastReader(t *testing.T) {
	for _, chunk := range []int{1024, 32768} {
		s, err := trial(context.Background(), config{chunk, 2 * time.Second, false})
		if err != nil || s.accepted != size || s.read != size || s.afterJoin != 0 || s.stage != "complete" {
			t.Fatal(err, s)
		}
	}
}

func TestInvalidAndCanceled(t *testing.T) {
	for _, c := range []config{{0, time.Second, true}, {1, 0, false}, {size + 1, time.Second, false}} {
		if _, err := trial(context.Background(), c); err == nil {
			t.Fatal(c)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := trial(ctx, config{1024, time.Second, true}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
