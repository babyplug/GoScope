package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

const validJSON = `{"sku":"A","units":3}`

func TestLoopback(t *testing.T) {
	s := server()
	defer s.Close()
	exact := validJSON + strings.Repeat(" ", 64-len(validJSON))
	for _, tc := range []struct {
		name, data    string
		status, calls int
		outcome       string
	}{
		{"short", validJSON, 200, 1, "accepted"},
		{"exact", exact, 200, 1, "accepted"},
		{"over", exact + " ", 413, 0, "read-over"},
		{"empty", "", 400, 0, "invalid-payload"},
		{"syntax", `{"sku":`, 400, 0, "invalid-payload"},
		{"syntax-exact", strings.Repeat("!", 64), 400, 0, "invalid-payload"},
		{"invalid-utf8", strings.Replace(validJSON, "A", "\xff", 1), 400, 0, "invalid-payload"},
		{"trailing", validJSON + "{}", 400, 0, "invalid-payload"},
		{"wrong-type", `{"sku":"A","units":"3"}`, 400, 0, "invalid-payload"},
		{"zero-units", `{"sku":"A","units":0}`, 400, 0, "invalid-payload"},
		{"missing", `{"sku":"A"}`, 400, 0, "invalid-payload"},
		{"null", "null", 400, 0, "invalid-payload"},
		{"malformed-over", strings.Repeat("!", 65), 413, 0, "read-over"},
	} {
		for _, chunked := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/chunked=%t", tc.name, chunked), func(t *testing.T) {
				status, got, err := post(s, tc.data, chunked)
				if err != nil {
					t.Fatal(err)
				}
				n := len(tc.data)
				want := report{Length: int64(n), HasLength: !chunked, Chunked: chunked, Read: n, Delivered: min(n, 64), Calls: tc.calls, Outcome: tc.outcome}
				if chunked {
					want.Length = -1
				} else if n > 64 {
					want.Read, want.Delivered, want.Outcome = 0, 0, "length-over"
				}
				if status != tc.status || got != want {
					t.Fatalf("got %d %+v, want %d %+v", status, got, tc.status, want)
				}
			})
		}
	}
}

// Send headers only. A client waiting for 100 Continue must be able to
// receive a final 413 without first transmitting the promised payload.
func TestRejectBeforeUpload(t *testing.T) {
	s := server()
	defer s.Close()
	conn, err := net.DialTimeout("tcp", s.Listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, err = io.WriteString(conn, "POST /stock HTTP/1.1\r\nHost: localhost\r\nContent-Length: 65\r\nExpect: 100-continue\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 413 || !res.Close || res.ContentLength <= 0 || res.ContentLength > 1024 {
		t.Fatalf("status=%d close=%t length=%d", res.StatusCode, res.Close, res.ContentLength)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 1024))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if json.Unmarshal(data, &got) != nil || got != (report{Length: 65, HasLength: true, Outcome: "length-over"}) {
		t.Fatalf("unexpected response %q", data)
	}
}

type trackedBody struct {
	io.Reader
	reads, bytes, closes int
}

func (b *trackedBody) Read(p []byte) (int, error) {
	b.reads++
	n, err := b.Reader.Read(p)
	b.bytes += n
	return n, err
}

func (b *trackedBody) Close() error {
	b.closes++
	return nil
}

// Return a complete, valid object alongside an error. The object alone
// must not authorize a write when the stream failed.
type interrupted struct{}

func (interrupted) Read(p []byte) (int, error) {
	return copy(p, validJSON), io.ErrUnexpectedEOF
}

// A long stream with a hard stop keeps even a broken implementation bounded.
func longBody() io.Reader {
	return strings.NewReader(strings.Repeat("x", 4096))
}

func TestBodyLifecycle(t *testing.T) {
	n := len(validJSON)
	for _, tc := range []struct {
		name                           string
		length                         int64
		src                            io.Reader
		read, delivered, status, calls int
		reason                         string
	}{
		{"huge-header", math.MaxInt64, longBody(), 0, 0, 413, 0, "length-over"},
		{"long-stream", -1, longBody(), 65, 64, 413, 0, "read-over"},
		{"understated", 1, longBody(), 65, 64, 413, 0, "read-over"},
		{"single-byte", -1, iotest.OneByteReader(strings.NewReader(validJSON)), n, n, 200, 1, "accepted"},
		{"bytes-with-eof", -1, iotest.DataErrReader(strings.NewReader(validJSON)), n, n, 200, 1, "accepted"},
		{"bytes-with-error", -1, interrupted{}, n, n, 400, 0, "read-error"},
		{"read-error", -1, iotest.ErrReader(errors.New("broken stream")), 0, 0, 400, 0, "read-error"},
		{"short-body", int64(n + 1), strings.NewReader(validJSON), n, n, 400, 0, "read-error"},
		{"empty", 0, strings.NewReader(""), 0, 0, 400, 0, "invalid-payload"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &trackedBody{Reader: tc.src}
			req := httptest.NewRequest(http.MethodPost, "/stock", body)
			req.ContentLength = tc.length
			rec := httptest.NewRecorder()
			handler(rec, req)
			var got report
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if body.closes != 1 || body.bytes != tc.read || (tc.length > 64 && body.reads != 0) ||
				rec.Code != tc.status || got.Outcome != tc.reason || got.Read != tc.read || got.Delivered != tc.delivered || got.Calls != tc.calls {
				t.Fatalf("status=%d result=%+v reads=%d bytes=%d closes=%d", rec.Code, got, body.reads, body.bytes, body.closes)
			}
		})
	}
}

func TestBusinessInput(t *testing.T) {
	const payload = `{"sku":"ชา","units":3}`
	data := payload + strings.Repeat(" ", 64-len(payload))
	req := httptest.NewRequest(http.MethodPost, "/stock", strings.NewReader(data))
	defer req.Body.Close()
	var out report
	var calls []update
	status, reason := ingest(httptest.NewRecorder(), req, &out, func(u update) { calls = append(calls, u) })
	if status != 200 || reason != "accepted" || out.Read != 64 || out.Delivered != 64 ||
		len(calls) != 1 || calls[0] != (update{SKU: "ชา", Units: 3}) {
		t.Fatalf("status=%d reason=%s counters=%+v calls=%v", status, reason, out, calls)
	}
}
