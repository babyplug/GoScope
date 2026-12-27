package main

import (
	"errors"
	"io"
	"net/http"
)

// Pre-encoded, bounded JSON responses shared by both handlers.
const (
	successBody = "{\"ok\":true}\n"
	failureBody = "{\"error\":\"final step failed\"}\n"
)

type finalStep func(*http.Request) error

func finish(r *http.Request) error {
	if r.URL.Query().Get("fail") == "1" {
		return errors.New("synthetic failure")
	}
	return nil
}

// early deliberately breaks the one-document contract on late failure.
func early(step finalStep) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Result", "success")
		// No explicit status. The first Write implicitly commits 200.
		if _, err := io.WriteString(w, successBody); err != nil {
			return
		}

		err := step(r)
		w.Header().Set("X-Final", "done") // too late even on success
		if err != nil {
			w.Header().Set("X-Result", "failure")
			w.WriteHeader(http.StatusInternalServerError) // ignored
			io.WriteString(w, failureBody)                // appends, cannot replace prior bytes
		}
	}
}

func prepared(step finalStep) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, result, body := http.StatusOK, "success", successBody
		if err := step(r); err != nil {
			status, result, body = http.StatusInternalServerError, "failure", failureBody
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Result", result)
		w.Header().Set("X-Final", "done")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}
