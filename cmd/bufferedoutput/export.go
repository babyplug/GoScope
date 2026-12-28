package main

import (
	"bufio"
	"fmt"
	"io"
)

const (
	maxOrders = 10_000
	maxBuffer = 64 << 10
)

type stats struct {
	attempts, accepted int // row Write calls and their returned byte counts
	calls, written     int // underlying Write calls and their returned byte counts
	tail               int // buffered bytes just before the explicit final Flush
}

type counter struct {
	dst io.Writer
	s   *stats
}

func (c counter) Write(p []byte) (int, error) {
	n, err := c.dst.Write(p)
	c.s.calls++
	c.s.written += n
	// A writer must report an error on a short write. Guard both paths,
	// including a large row bufio may pass straight through to the sink.
	if n < len(p) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}

// export borrows dst. A size of zero selects direct writes. The caller
// owns the destination and any close or durability checks it needs.
func export(dst io.Writer, orders, size int) (stats, error) {
	var s stats
	if orders < 0 || orders > maxOrders || size < 0 || size > maxBuffer {
		return s, fmt.Errorf("invalid orders=%d buffer=%d", orders, size)
	}

	var out io.Writer = counter{dst, &s}
	var buffered *bufio.Writer
	if size > 0 {
		buffered = bufio.NewWriterSize(out, size)
		out = buffered
	}

	row := make([]byte, 0, 16)
	for i := range orders {
		row = fmt.Appendf(row[:0], "ORD-%06d,%04d\n", i+1, i%9+1)
		n, err := out.Write(row)
		s.attempts++
		s.accepted += n
		if err != nil {
			return s, fmt.Errorf("write row %d: %w", i+1, err)
		}
	}
	if buffered != nil {
		s.tail = buffered.Buffered()
		if err := buffered.Flush(); err != nil {
			return s, fmt.Errorf("final flush: %w", err)
		}
	}
	return s, nil
}
