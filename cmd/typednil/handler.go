package main

import (
	"io"
	"net/http"
)

type lookupError struct {
	detail string
}

func (e *lookupError) Error() string {
	if e == nil {
		return "<nil lookupError>"
	}
	return e.detail
}

// A local stand-in for a lookup that returns a concrete pointer.
func lookup(r *http.Request) *lookupError {
	if r.URL.Query().Get("sku") == "offline" {
		return &lookupError{detail: "catalog backend unavailable"}
	}
	return nil
}

type endpoint func(*http.Request) error

func broken(r *http.Request) error {
	// Converting a nil *lookupError to error still supplies a dynamic type.
	return lookup(r)
}

func fixed(r *http.Request) error {
	if problem := lookup(r); problem != nil {
		return problem
	}
	return nil
}

// Only the middleware writes the response. Keep internal details private.
func middleware(next endpoint) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := next(r)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, "internal error\n")
			return
		}
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok\n")
	})
}
