package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const maxPayload = 64 * 1024

var errOversize = errors.New("frame exceeds 64 KiB")

// This protocol treats all source errors as terminal. ReadFull drops an
// error returned with a complete buffer, so remember it for the next read.
type input struct {
	src      io.Reader
	terminal error
}

func (r *input) Read(p []byte) (int, error) {
	if r.terminal != nil {
		return 0, r.terminal
	}
	if len(p) == 0 {
		return 0, nil
	}
	for range 100 {
		n, err := r.src.Read(p)
		if n != 0 || err != nil {
			r.terminal = err
			return n, err
		}
	}
	r.terminal = io.ErrNoProgress
	return 0, r.terminal
}

type decoder struct {
	in      input
	stopped error
}

// next returns only complete frames. A zero-length frame is a success.
// Once framing fails, the remaining bytes cannot safely be reinterpreted.
func (d *decoder) next() ([]byte, error) {
	if d.stopped != nil {
		return nil, d.stopped
	}
	if d.in.terminal != nil {
		return nil, d.in.terminal
	}
	payload, err := d.readFrame()
	d.stopped = err
	return payload, err
}

func (d *decoder) readFrame() ([]byte, error) {
	var header [4]byte
	n, err := io.ReadFull(&d.in, header[:])
	if err == io.EOF {
		return nil, io.EOF
	}
	if err != nil {
		return nil, fmt.Errorf("header %d/4: %w", n, err)
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxPayload {
		return nil, fmt.Errorf("%w: %d bytes", errOversize, size)
	}
	body := make([]byte, size)
	n, err = io.ReadFull(&d.in, body)
	if err == io.EOF {
		// Even zero body bytes are a truncation once a nonempty frame started.
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, fmt.Errorf("body %d/%d: %w", n, size, err)
	}
	return body, nil
}
