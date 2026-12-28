package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"unicode/utf8"
)

const limit = 64 // bytes of HTTP body, after transfer framing

type update struct {
	SKU   string `json:"sku"`
	Units int64  `json:"units"`
}

// Count only reads made through this wrapper, including bytes returned
// with an error. This does not measure network traffic or server cleanup.
type countedBody struct {
	io.ReadCloser
	n int
}

func (b *countedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.n += n
	return n, err
}

type report struct {
	Length                 int64
	HasLength, Chunked     bool
	Read, Delivered, Calls int
	Outcome                string
}

// The handler owns r.Body. Never parse a prefix returned alongside a read error.
func ingest(w http.ResponseWriter, r *http.Request, out *report, apply func(update)) (int, string) {
	source := &countedBody{ReadCloser: r.Body}
	body := http.MaxBytesReader(w, source, limit)
	if r.ContentLength > limit {
		return http.StatusRequestEntityTooLarge, "length-over"
	}

	data, err := io.ReadAll(body)
	out.Read, out.Delivered = source.n, len(data)
	var over *http.MaxBytesError
	if errors.As(err, &over) {
		return http.StatusRequestEntityTooLarge, "read-over"
	}
	if err != nil || (r.ContentLength >= 0 && int64(len(data)) != r.ContentLength) {
		return http.StatusBadRequest, "read-error"
	}

	var u update
	if !utf8.Valid(data) || json.Unmarshal(data, &u) != nil || u.SKU == "" || u.Units <= 0 {
		return http.StatusBadRequest, "invalid-payload"
	}
	apply(u)
	return http.StatusOK, "accepted"
}

// The business spy and all counters belong to just this request.
func handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	out := report{
		Length:    r.ContentLength,
		HasLength: r.Header.Get("Content-Length") != "",
		Chunked:   slices.Contains(r.TransferEncoding, "chunked"),
	}
	status, reason := ingest(w, r, &out, func(update) { out.Calls++ })
	out.Outcome = reason
	data, err := json.Marshal(out)
	if err != nil {
		http.Error(w, "report unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	// Let the client finish reading the response before any request-body drain.
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if status == http.StatusRequestEntityTooLarge {
		// Do not wait for the rest of an HTTP/1 upload before sending 413.
		w.Header().Set("Connection", "close")
	}
	w.WriteHeader(status)
	w.Write(data)
	if status == http.StatusRequestEntityTooLarge {
		// Closing a server body may itself drain unread bytes.
		http.NewResponseController(w).Flush()
	}
}
