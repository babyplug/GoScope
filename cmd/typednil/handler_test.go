package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestProducer(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		next                              endpoint
		sku                               string
		nilInterface, matched, nilPointer bool
	}{
		{"typed nil", broken, "ready", false, true, true},
		{"literal nil", fixed, "ready", true, false, true},
		{"broken failure", broken, "offline", false, true, false},
		{"fixed failure", fixed, "offline", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/product?sku="+tc.sku, nil)
			err := tc.next(req)
			if (err == nil) != tc.nilInterface {
				t.Fatalf("type=%T nil=%t", err, err == nil)
			}
			p, ok := err.(*lookupError)
			if ok != tc.matched || (p == nil) != tc.nilPointer {
				t.Fatalf("type=%T assertion=%t pointer=%p", err, ok, p)
			}
			var target *lookupError
			if errors.As(err, &target) != tc.matched || target != p {
				t.Fatalf("As target=%p want %p", target, p)
			}
			if err != nil {
				want := "catalog backend unavailable"
				if tc.nilPointer {
					want = "<nil lookupError>"
				}
				if got := err.Error(); got != want {
					t.Fatalf("Error()=%q want %q", got, want)
				}
			}
		})
	}
}

func TestWrapped(t *testing.T) {
	real := &lookupError{detail: "real"}
	for _, p := range []*lookupError{nil, real} {
		wrapped := fmt.Errorf("lookup: %w", p)
		var target *lookupError
		if !errors.As(wrapped, &target) || target != p {
			t.Fatalf("As target=%p want %p", target, p)
		}
		if _, ok := wrapped.(*lookupError); ok {
			t.Fatal("direct assertion unexpectedly unwrapped the error")
		}
	}
}

func checkResponse(t *testing.T, h http.Handler, sku string, status int, body string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/product?sku="+sku, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()
	got, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != status || string(got) != body {
		t.Errorf("sku=%s got %d %q err=%v want %d %q", sku, res.StatusCode, got, err, status, body)
	}
	if res.Header.Get("Content-Type") != "text/plain; charset=utf-8" || res.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers=%v", res.Header)
	}
}

func TestMiddleware(t *testing.T) {
	for _, tc := range []struct {
		name   string
		next   endpoint
		sku    string
		status int
		body   string
	}{
		{"typed nil", broken, "ready", 500, "internal error\n"},
		{"literal nil", fixed, "ready", 200, "ok\n"},
		{"broken failure", broken, "offline", 500, "internal error\n"},
		{"fixed failure", fixed, "offline", 500, "internal error\n"},
		{"other error", func(*http.Request) error { return errors.New("private detail") }, "ready", 500, "internal error\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := middleware(func(r *http.Request) error { calls++; return tc.next(r) })
			checkResponse(t, h, tc.sku, tc.status, tc.body)
			if calls != 1 {
				t.Fatalf("endpoint called %d times", calls)
			}
		})
	}
}

func TestIndependentRequests(t *testing.T) {
	before, after := middleware(broken), middleware(fixed)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		for _, tc := range []struct {
			h      http.Handler
			sku    string
			status int
			body   string
		}{
			{before, "ready", 500, "internal error\n"},
			{before, "offline", 500, "internal error\n"},
			{after, "ready", 200, "ok\n"},
			{after, "offline", 500, "internal error\n"},
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				checkResponse(t, tc.h, tc.sku, tc.status, tc.body)
			}()
		}
	}
	close(start)
	wg.Wait()
}
