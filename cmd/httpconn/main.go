// Command httpconn measures sequential HTTP/1.1 requests on loopback.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"time"
)

const (
	shared       = "shared-client"
	newClient    = "new-client"
	newTransport = "new-transport"
	payload      = "GoScope connection reuse\n"
	requests     = 20
	trials       = 5
)

var modes = []string{shared, newClient, newTransport}

// Always consume before validating, including non-200 responses.
func consume(resp *http.Response) error {
	body, readErr := io.ReadAll(resp.Body)
	if err := errors.Join(readErr, resp.Body.Close()); err != nil {
		return err
	}
	if resp.Proto != "HTTP/1.1" || resp.StatusCode != http.StatusOK || string(body) != payload {
		return fmt.Errorf("unexpected response: %s status=%d body=%q", resp.Proto, resp.StatusCode, body)
	}
	return nil
}

type sample struct {
	requests, connections, reused, closed int64
	first                                 time.Duration
	later                                 []time.Duration
}

func trial(ctx context.Context, mode string, n int, serverClose bool) (sample, error) {
	if n < 1 || !slices.Contains(modes, mode) {
		return sample{}, fmt.Errorf("invalid trial %q n=%d", mode, n)
	}
	var handled, opened, closed, got, reused atomic.Int64
	changed := make(chan struct{}, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handled.Add(1)
		if serverClose {
			w.Header().Set("Connection", "close")
		}
		io.WriteString(w, payload)
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			opened.Add(1)
		case http.StateClosed:
			closed.Add(1)
			select {
			case changed <- struct{}{}:
			default:
			}
		}
	}
	server.Start()
	defer server.Close()

	trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) {
		got.Add(1)
		if info.Reused {
			reused.Add(1)
		}
	}}
	ctx = httptrace.WithClientTrace(ctx, trace)
	s, err := sequence(ctx, server.URL+"/item", mode, n)
	if err != nil {
		return s, err
	}
	// Observe client cleanup before server.Close can close sockets itself.
	for closed.Load() != opened.Load() {
		select {
		case <-changed:
		case <-ctx.Done():
			return s, fmt.Errorf("waiting for idle cleanup: %w", ctx.Err())
		}
	}
	s.requests = handled.Load()
	s.connections = opened.Load()
	s.closed = closed.Load()
	s.reused = reused.Load()
	if s.requests != int64(n) || got.Load() != int64(n) || s.connections+s.reused != int64(n) {
		return s, fmt.Errorf("want %d requests, handled=%d GotConn=%d TCP=%d reused=%d", n, s.requests, got.Load(), s.connections, s.reused)
	}
	return s, nil
}

// Each transport belongs to this bounded sequence. Close all idle sockets
// on return, including when a request or response validation fails.
func sequence(ctx context.Context, url, mode string, n int) (sample, error) {
	transport := &http.Transport{}
	client := &http.Client{Transport: transport}
	defer transport.CloseIdleConnections()
	var s sample
	for i := 0; i < n; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return s, err
		}
		switch {
		case i > 0 && mode == newClient:
			client = &http.Client{Transport: transport}
		case i > 0 && mode == newTransport:
			transport = &http.Transport{}
			defer transport.CloseIdleConnections()
			client = &http.Client{Transport: transport}
		}
		start := time.Now()
		resp, err := client.Do(req)
		if err == nil {
			err = consume(resp)
		}
		elapsed := time.Since(start)

		if err != nil {
			return s, fmt.Errorf("request %d: %w", i+1, err)
		}
		if i == 0 {
			s.first = elapsed
		} else {
			s.later = append(s.later, elapsed)
		}
	}
	return s, nil
}

// Both the later sample (19) and the across-trial sample (5) have odd sizes.
func summary[T int64 | time.Duration](values [trials]T) string {
	slices.Sort(values[:])
	return fmt.Sprintf("%v [%v, %v]", values[trials/2], values[0], values[trials-1])
}

func run(ctx context.Context) error {
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d HTTP/1.1 loopback GET /item bytes=%d requests=%d trials=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), len(payload), requests, trials)
	for _, mode := range modes {
		var first, later [trials]time.Duration
		var tcp, reuses [trials]int64
		for i := range first {
			s, err := trial(ctx, mode, requests, false)
			if err != nil {
				return fmt.Errorf("%s trial %d: %w", mode, i+1, err)
			}
			slices.Sort(s.later)
			first[i], later[i] = s.first, s.later[len(s.later)/2]
			tcp[i], reuses[i] = s.connections, s.reused
			fmt.Printf("%s trial=%d requests=%d TCP=%d reused=%d closed=%d first=%s laterMedian=%s\n", mode, i+1, s.requests, s.connections, s.reused, s.closed, s.first, later[i])
		}
		fmt.Printf("%s median [min, max]: TCP=%s reused=%s first=%s laterMedian=%s\n", mode, summary(tcp), summary(reuses), summary(first), summary(later))
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
