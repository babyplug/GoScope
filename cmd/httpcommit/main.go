// Command httpcommit compares final responses over loopback HTTP.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

func newServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/early", early(finish))
	mux.HandleFunc("/prepared", prepared(finish))
	s := httptest.NewUnstartedServer(mux)
	// The intentional duplicate WriteHeader generates a server warning.
	// Keep this lab's output limited to what the client actually sees.
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.Start()
	s.Client().Timeout = 5 * time.Second
	return s
}

type observation struct {
	status                           int
	contentType, result, final, body string
}

func get(s *httptest.Server, path string) (observation, error) {
	res, err := s.Client().Get(s.URL + path)
	if err != nil {
		return observation{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return observation{}, err
	}
	return observation{
		status:      res.StatusCode,
		contentType: res.Header.Get("Content-Type"),
		result:      res.Header.Get("X-Result"),
		final:       res.Header.Get("X-Final"),
		body:        string(body),
	}, nil
}

func run() error {
	s := newServer()
	defer s.Close()
	for _, path := range []string{"/early", "/early?fail=1", "/prepared", "/prepared?fail=1"} {
		got, err := get(s, path)
		if err != nil {
			return err
		}
		fmt.Printf("%s status=%d Content-Type=%s X-Result=%s X-Final=%q validJSON=%t body=%q\n",
			path, got.status, got.contentType, got.result, got.final, json.Valid([]byte(got.body)), got.body)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
