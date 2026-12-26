package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	size       = 1 << 20
	sendBuffer = 16 << 10
	readSize   = 1024
	reads      = 20
	pace       = 5 * time.Millisecond
)

var payload = func() []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = byte((i*31 + i/1024) % 251)
	}
	return b
}()

type config struct {
	chunk  int
	budget time.Duration
	slow   bool
}

type writeResult struct {
	accepted int
	stage    string
	err      error
}

// Count the n returned by Write, including partial progress on failure.
// A successful Write or Flush does not acknowledge receipt by the reader.
func stream(ctx context.Context, w io.Writer, flush func() error, data []byte, chunk int) writeResult {
	var r writeResult
	if chunk <= 0 {
		return writeResult{stage: "chunk", err: errors.New("invalid chunk")}
	}
	for len(data) > 0 {
		if err := ctx.Err(); err != nil {
			return writeResult{r.accepted, "context", err}
		}
		part := data[:min(chunk, len(data))]
		n, err := w.Write(part)
		r.accepted += n
		if err == nil && n != len(part) {
			err = io.ErrShortWrite
		}
		if err != nil {
			return writeResult{r.accepted, "write", err}
		}
		if err = flush(); err != nil {
			return writeResult{r.accepted, "flush", err}
		}
		data = data[n:]
	}
	r.stage = "complete"
	return r
}

type sample struct {
	writeResult
	read                  int
	afterClose, afterJoin int32
	elapsed               time.Duration
}
type socketKey struct{}

func serve(w http.ResponseWriter, req *http.Request, c config) writeResult {
	conn := req.Context().Value(socketKey{}).(*net.TCPConn)
	if err := conn.SetWriteBuffer(sendBuffer); err != nil {
		return writeResult{stage: "buffer", err: err}
	}
	ctrl := http.NewResponseController(w)
	if err := ctrl.SetWriteDeadline(time.Now().Add(c.budget)); err != nil {
		return writeResult{stage: "deadline setup", err: err}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.Header().Set("Content-Type", "application/octet-stream")
	return stream(req.Context(), w, ctrl.Flush, payload, c.chunk)
}

func consume(ctx context.Context, resp *http.Response, slow bool) (int, error) {
	if resp.StatusCode != 200 || resp.Proto != "HTTP/1.1" || resp.ContentLength != size {
		return 0, fmt.Errorf("unexpected response %s %d length=%d", resp.Proto, resp.StatusCode, resp.ContentLength)
	}
	if !slow {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return len(data), err
		}
		if !bytes.Equal(data, payload) {
			return len(data), errors.New("payload mismatch")
		}
		return len(data), nil
	}
	buf := make([]byte, readSize)
	total := 0
	for range reads {
		timer := time.NewTimer(pace)
		select {
		case <-ctx.Done():
			timer.Stop()
			return total, ctx.Err()
		case <-timer.C:
		}
		n, err := io.ReadFull(resp.Body, buf)
		if !bytes.Equal(buf[:n], payload[total:total+n]) {
			return total, errors.New("prefix mismatch")
		}
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func outcome(err error) string {
	switch {
	case err == nil:
		return "complete"
	case errors.Is(err, os.ErrDeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, syscall.EPIPE), errors.Is(err, syscall.ECONNRESET), errors.Is(err, net.ErrClosed):
		return "disconnected"
	default:
		return "unexpected"
	}
}

func trial(parent context.Context, c config) (sample, error) {
	var s sample
	if c.chunk <= 0 || c.chunk > size || c.budget <= 0 || c.budget > 3*time.Second {
		return s, errors.New("invalid chunk or deadline")
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	var active atomic.Int32
	finished := make(chan sample, 1)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		active.Add(1)
		start := time.Now()
		result := serve(w, req, c)
		active.Add(-1)
		finished <- sample{writeResult: result, elapsed: time.Since(start)}
	}))
	srv.Config.ConnContext = func(ctx context.Context, conn net.Conn) context.Context {
		return context.WithValue(ctx, socketKey{}, conn)
	}
	srv.Config.WriteTimeout = 4 * time.Second
	srv.Start()
	shutdown := sync.OnceFunc(srv.Close)
	defer shutdown()
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	if err != nil {
		return s, err
	}
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return s, err
	}
	n, readErr := consume(ctx, resp, c.slow)
	closeErr := resp.Body.Close()
	atClose := active.Load()
	select {
	case s = <-finished:
	case <-ctx.Done():
		return s, ctx.Err()
	}
	shutdown()
	s.afterClose, s.afterJoin, s.read = atClose, active.Load(), n
	if s.afterJoin != 0 {
		return s, errors.New("active handler after shutdown")
	}
	if err := errors.Join(readErr, closeErr); err != nil {
		return s, err
	}
	if s.err != nil && (!c.slow || outcome(s.err) == "unexpected" || s.stage == "deadline setup" || s.stage == "buffer") {
		return s, fmt.Errorf("%s: %w", s.stage, s.err)
	}
	if s.err == nil && s.accepted != size {
		return s, io.ErrShortWrite
	}
	return s, nil
}
