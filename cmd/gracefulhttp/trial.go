package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"syscall"
	"time"
)

const (
	safetyLimit = 10 * time.Second
	reply       = "stock checked\n"
)

// Publish the result only after the underlying Close returns. httptest's
// final cleanup may call Close again.
type watchedListener struct {
	net.Listener
	once   sync.Once
	closed chan struct{}
	err    error
}

func (l *watchedListener) Close() error {
	l.once.Do(func() {
		l.err = l.Listener.Close()
		close(l.closed)
	})
	return l.err
}

// A fresh TCP dial cannot reuse the in-flight HTTP connection. A timeout
// or a canceled dial is not evidence of a refused connection.
func probe(ctx context.Context, addr string) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err == nil {
		conn.Close()
		return errors.New("fresh TCP connection succeeded after listener close")
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("unexpected dial error: %w", err)
	}
	return nil
}

type response struct {
	status int
	body   string
	err    error
}

func get(ctx context.Context, s *httptest.Server) response {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return response{err: err}
	}
	res, err := s.Client().Do(req)
	if err != nil {
		return response{err: err}
	}
	body, err := io.ReadAll(res.Body)
	return response{res.StatusCode, string(body), errors.Join(err, res.Body.Close())}
}

type observation struct {
	shutdownErr           error
	shutdownAt, handlerAt time.Duration
	activeAtReturn        bool
	client                response
}

// One request per server. The application gate is independent of both
// the request context and Shutdown's deadline.
type gate struct {
	entered  chan context.Context
	release  chan struct{}
	exited   chan struct{}
	exitTime time.Time // read only after exited closes
}

func newGate() *gate {
	return &gate{
		entered: make(chan context.Context, 1),
		release: make(chan struct{}),
		exited:  make(chan struct{}),
	}
}

func (g *gate) handler(app context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			g.exitTime = time.Now()
			close(g.exited)
		}()
		g.entered <- r.Context()
		select {
		case <-g.release:
			io.WriteString(w, reply)
		case <-r.Context().Done():
		case <-app.Done():
		}
	}
}

func trial(parent context.Context, budget time.Duration, releaseLate bool) (observation, error) {
	if err := parent.Err(); err != nil {
		return observation{}, err
	}
	ctx, stop := context.WithTimeout(parent, safetyLimit)
	g := newGate()
	s := httptest.NewUnstartedServer(g.handler(ctx))
	l := &watchedListener{Listener: s.Listener, closed: make(chan struct{})}
	s.Listener = l
	s.Start()
	var wg sync.WaitGroup
	defer func() {
		// Unblock the application, client and Shutdown even on early returns.
		stop()
		s.Close()
		wg.Wait()
	}()

	clientDone := make(chan response, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		clientDone <- get(ctx, s)
	}()
	var request context.Context
	select {
	case request = <-g.entered:
	case res := <-clientDone:
		if res.err != nil {
			return observation{}, res.err
		}
		return observation{}, errors.New("client finished before handler entry")
	case <-ctx.Done():
		return observation{}, ctx.Err()
	}

	start := time.Now()
	drain, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	returned := make(chan observation, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		o := observation{shutdownErr: s.Config.Shutdown(drain)}
		o.shutdownAt = time.Since(start)
		select {
		case <-g.exited:
		default:
			o.activeAtReturn = true
		}
		returned <- o
	}()

	select {
	case <-l.closed:
		if l.err != nil {
			return observation{}, l.err
		}
	case <-ctx.Done():
		return observation{}, ctx.Err()
	}
	if err := probe(ctx, l.Addr().String()); err != nil {
		return observation{}, err
	}
	// In the timeout case the handler cannot resume until the coordinator
	// has observed Shutdown return. No delay is used to infer this order.
	var o observation
	if releaseLate {
		o = <-returned
	}
	if err := request.Err(); err != nil {
		return observation{}, fmt.Errorf("request canceled before release: %w", err)
	}
	close(g.release)
	if !releaseLate {
		o = <-returned
	}
	<-g.exited
	o.handlerAt = g.exitTime.Sub(start)
	o.client = <-clientDone
	if err := ctx.Err(); err != nil {
		return observation{}, err
	}
	if o.client.err != nil {
		return observation{}, o.client.err
	}
	return o, nil
}
