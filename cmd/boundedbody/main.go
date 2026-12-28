// Command boundedbody sends known-length and chunked JSON to a loopback API.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

func server() *httptest.Server {
	s := httptest.NewUnstartedServer(http.HandlerFunc(handler))
	s.Config.ReadTimeout = 5 * time.Second
	s.Config.WriteTimeout = 5 * time.Second
	s.Start()
	s.Client().Timeout = 5 * time.Second
	return s
}

func post(s *httptest.Server, payload string, chunked bool) (int, report, error) {
	var out report
	var src io.Reader = strings.NewReader(payload)
	if chunked {
		// Hide the known size from NewRequest, even for an empty POST.
		src = io.NopCloser(src)
	}
	req, err := http.NewRequest(http.MethodPost, s.URL+"/stock", src)
	if err != nil {
		return 0, out, err
	}
	req.Header.Set("Content-Type", "application/json")
	if chunked {
		req.ContentLength = -1
		req.TransferEncoding = []string{"chunked"}
	}
	resp, err := s.Client().Do(req)
	if err != nil {
		return 0, out, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return 0, out, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return 0, out, err
	}
	return resp.StatusCode, out, nil
}

func run() error {
	s := server()
	defer s.Close()
	const valid = `{"sku":"A","units":3}`
	exact := valid + strings.Repeat(" ", limit-len(valid))
	fmt.Printf("limit=%d bytes\n", limit)
	for _, tc := range []struct {
		name, payload string
	}{
		{"exact", exact},
		{"over", exact + " "},
		{"malformed", `{"sku":`},
		{"empty", ""},
	} {
		for _, chunked := range []bool{false, true} {
			status, o, err := post(s, tc.payload, chunked)
			if err != nil {
				return err
			}
			if o.Chunked != chunked || o.HasLength == chunked {
				return fmt.Errorf("%s unexpected framing: %+v", tc.name, o)
			}
			fmt.Printf("%s sent=%d length=%d chunked=%t read=%d delivered=%d status=%d outcome=%s calls=%d\n",
				tc.name, len(tc.payload), o.Length, o.Chunked, o.Read, o.Delivered, status, o.Outcome, o.Calls)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
