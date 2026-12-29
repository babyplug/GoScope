package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

type record struct {
	ID    *int64 `json:"id"`
	Units *int64 `json:"units"`
}

type totals struct {
	Count, Sum, LastID int64
}

var errOverflow = errors.New("units sum outside int64")

func (t *totals) add(r record) error {
	if r.ID == nil || r.Units == nil {
		return errors.New("id and units required")
	}
	v := *r.Units
	if (v > 0 && t.Sum > math.MaxInt64-v) || (v < 0 && t.Sum < math.MinInt64-v) {
		return errOverflow
	}
	t.Count++
	t.Sum += v
	t.LastID = *r.ID
	return nil
}

// More returns only a bool. Preserve even a one-shot read failure so the
// following Token or EOF check cannot mistake it for clean end of input.
type terminalReader struct {
	src io.Reader
	err error
}

func (r *terminalReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	// A broken reader can otherwise spin the decoder indefinitely.
	for range 100 {
		n, err := r.src.Read(p)
		if n != 0 || err != nil {
			r.err = err
			return n, err
		}
	}
	r.err = io.ErrNoProgress
	return 0, r.err
}

func checkEnd(d *json.Decoder) error {
	var extra json.RawMessage
	err := d.Decode(&extra)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return fmt.Errorf("after array: %w", err)
	}
	return errors.New("extra JSON value after array")
}

type checkpoint func(count int64)

func full(src io.Reader, sample checkpoint) (totals, error) {
	d := json.NewDecoder(&terminalReader{src: src})
	var rows []record
	if err := d.Decode(&rows); err != nil {
		return totals{}, fmt.Errorf("array: %w", err)
	}
	if rows == nil {
		return totals{}, errors.New("expected array")
	}
	if err := checkEnd(d); err != nil {
		return totals{}, err
	}
	var t totals
	for i, r := range rows {
		if err := t.add(r); err != nil {
			return totals{}, fmt.Errorf("item %d: %w", i+1, err)
		}
		if sample != nil {
			sample(t.Count)
		}
	}
	return t, nil
}

func stream(src io.Reader, sample checkpoint) (totals, error) {
	d := json.NewDecoder(&terminalReader{src: src})
	start, err := d.Token()
	if err != nil {
		return totals{}, fmt.Errorf("opening array: %w", err)
	}
	if start != json.Delim('[') {
		return totals{}, errors.New("expected array")
	}
	var t totals
	for d.More() {
		var r record
		if err := d.Decode(&r); err != nil {
			return t, fmt.Errorf("item %d: %w", t.Count+1, err)
		}
		if err := t.add(r); err != nil {
			return t, fmt.Errorf("item %d: %w", t.Count+1, err)
		}
		if sample != nil {
			sample(t.Count)
		}
	}
	end, err := d.Token()
	if err != nil {
		return t, fmt.Errorf("closing array: %w", err)
	}
	if end != json.Delim(']') {
		return t, errors.New("expected closing bracket")
	}
	return t, checkEnd(d)
}

type method struct {
	name string
	run  func(io.Reader, checkpoint) (totals, error)
}

var methods = []method{{"full", full}, {"stream", stream}}
