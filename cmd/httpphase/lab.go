package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"sync"
	"time"
)

type phase string

const (
	baseline   phase = "baseline"
	connection phase = "connection"
	header     phase = "header"
	body       phase = "body"
	payload          = "GoScope phase timing\n"
)

var cases = []phase{baseline, connection, header, body}

type sample struct {
	get, got, wrote, first, headers, eof time.Time
	reused                               bool
	writeErr                             error
}

// Trace callbacks can run on different transport goroutines.
type recorder struct {
	mu                         sync.Mutex
	s                          sample
	acquiring, written, parsed chan struct{}
}

func (r *recorder) snapshot() sample {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.s
}
func (r *recorder) trace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		GetConn: func(string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.s.get.IsZero() {
				r.s.get = time.Now()
				close(r.acquiring)
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.s.got = time.Now()
			r.s.reused = info.Reused
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.s.wrote.IsZero() {
				r.s.wrote = time.Now()
				r.s.writeErr = info.Err
				close(r.written)
			}
		},
		GotFirstResponseByte: func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.s.first = time.Now()
		},
	}
}

func consume(resp *http.Response) (time.Time, error) {
	data, err := io.ReadAll(resp.Body)
	end := time.Now()
	if err = errors.Join(err, resp.Body.Close()); err != nil {
		return time.Time{}, err
	}
	if resp.Proto != "HTTP/1.1" || resp.StatusCode != http.StatusOK || string(data) != payload {
		return time.Time{}, fmt.Errorf("unexpected response: %s status=%d body=%q", resp.Proto, resp.StatusCode, data)
	}
	return end, nil
}

func (r *recorder) fetch(client *http.Client, req *http.Request) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.s.headers = time.Now()
	close(r.parsed)
	r.mu.Unlock()
	end, err := consume(resp)
	r.mu.Lock()
	r.s.eof = end
	r.mu.Unlock()
	return err
}

func (s sample) validate() error {
	if s.writeErr != nil {
		return s.writeErr
	}
	times := []time.Time{s.get, s.got, s.wrote, s.first, s.headers, s.eof}
	for i, t := range times {
		if t.IsZero() || (i > 0 && t.Before(times[i-1])) {
			return fmt.Errorf("missing or unordered event %d", i)
		}
	}
	if !s.reused {
		return errors.New("expected warm HTTP/1.1 connection")
	}
	return nil
}

type hold func(context.Context, sample)

// Each trial owns a fresh server and one warm connection. The hold runs
// outside the trace hooks so it never sleeps under a transport lock.
func trial(parent context.Context, p phase, pause hold) (sample, error) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	r := &recorder{acquiring: make(chan struct{}), written: make(chan struct{}), parsed: make(chan struct{})}
	release := make(chan struct{})
	arrived := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/warm" {
			io.WriteString(w, payload)
			return
		}
		// Enforce ordering even when loopback replies outrun the write hook.
		select {
		case <-r.written:
		case <-ctx.Done():
			return
		}
		if p == header || p == body {
			if p == body {
				w.WriteHeader(http.StatusOK)
				w.(http.Flusher).Flush()
			}
			close(arrived)
			select {
			case <-release:
			case <-ctx.Done():
				return
			}
		}
		io.WriteString(w, payload)
	}))
	defer srv.Close()
	tr := &http.Transport{MaxConnsPerHost: 1}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr}
	warmReq, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/warm", nil)
	if err != nil {
		return sample{}, err
	}
	warm, err := client.Do(warmReq)
	if err != nil {
		return sample{}, err
	}
	// An unread, nonempty response keeps this sole connection leased.
	if p != connection {
		if _, err = consume(warm); err != nil {
			return sample{}, err
		}
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, r.trace()), http.MethodGet, srv.URL+"/read", nil)
	if err != nil {
		if p == connection {
			warm.Body.Close()
		}
		return sample{}, err
	}
	done := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); done <- r.fetch(client, req) }()
	var ready <-chan struct{}
	switch p {
	case connection:
		ready = r.acquiring
	case header:
		ready = arrived
	case body:
		ready = r.parsed
	}
	if ready != nil {
		select {
		case <-ready:
			pause(ctx, r.snapshot())
		case <-ctx.Done():
		case err = <-done:
			wg.Wait()
			if p == connection {
				warm.Body.Close()
			}
			if err == nil {
				err = errors.New("request bypassed gate")
			}
			return sample{}, err
		}
	}
	if p == connection {
		_, err = consume(warm)
	}
	close(release)
	wg.Wait()
	fetchErr := <-done
	s := r.snapshot()
	if ctx.Err() != nil {
		return s, ctx.Err()
	}
	if err != nil || fetchErr != nil {
		return s, errors.Join(err, fetchErr)
	}
	return s, s.validate()
}
