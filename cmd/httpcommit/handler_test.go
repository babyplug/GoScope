package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type testCase struct {
	path  string
	want  observation
	valid bool
}

// Expected wire bytes are independent of the handler constants.
var cases = []testCase{
	{"/early", observation{200, "application/json", "success", "", "{\"ok\":true}\n"}, true},
	{"/early?fail=1", observation{200, "application/json", "success", "", "{\"ok\":true}\n{\"error\":\"final step failed\"}\n"}, false},
	{"/prepared", observation{200, "application/json", "success", "done", "{\"ok\":true}\n"}, true},
	{"/prepared?fail=1", observation{500, "application/json", "failure", "done", "{\"error\":\"final step failed\"}\n"}, true},
}

func check(t *testing.T, s *httptest.Server, tc testCase) {
	t.Helper()
	got, err := get(s, tc.path)
	if err != nil {
		t.Errorf("%s: %v", tc.path, err)
		return
	}
	if got != tc.want {
		t.Errorf("%s got %+v want %+v", tc.path, got, tc.want)
	}
	if json.Valid([]byte(got.body)) != tc.valid {
		t.Errorf("%s unexpected JSON validity: %q", tc.path, got.body)
	}
}

func TestClient(t *testing.T) {
	s := newServer()
	defer s.Close()
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) { check(t, s, tc) })
	}
}

func TestConcurrentClients(t *testing.T) {
	s := newServer()
	defer s.Close()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		for _, tc := range cases {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				check(t, s, tc)
			}()
		}
	}
	close(start)
	wg.Wait()
}

// A recorder lets us observe handler order without making assumptions about
// when buffers reach the network. Track explicit status writes separately.
type traceWriter struct {
	*httptest.ResponseRecorder
	statuses []int
}

func (w *traceWriter) WriteHeader(code int) {
	w.statuses = append(w.statuses, code)
	w.ResponseRecorder.WriteHeader(code)
}

func TestCommitOrder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler func(finalStep) http.HandlerFunc
		atStep  string
		status  int
		result  string
	}{
		{"early", early, "{\"ok\":true}\n", 200, "success"},
		{"prepared", prepared, "", 500, "failure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &traceWriter{ResponseRecorder: httptest.NewRecorder()}
			calls := 0
			step := func(*http.Request) error {
				calls++
				if len(w.statuses) != 0 || w.Body.String() != tc.atStep {
					t.Fatalf("before final step: statuses=%v body=%q", w.statuses, w.Body.String())
				}
				return errors.New("private operation detail")
			}
			tc.handler(step).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			if calls != 1 || len(w.statuses) != 1 || w.statuses[0] != 500 {
				t.Fatalf("calls=%d explicit status attempts=%v", calls, w.statuses)
			}
			res := w.Result()
			defer res.Body.Close()
			if res.StatusCode != tc.status || res.Header.Get("X-Result") != tc.result {
				t.Fatal(res.StatusCode, res.Header)
			}
			if w.Header().Get("X-Result") != "failure" || w.Header().Get("X-Final") != "done" {
				t.Fatal("expected header edits")
			}
		})
	}
}
