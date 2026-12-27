// Command shortreads compares a single Read per field with framed reads.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// chunks yields at most limit bytes per call, with end on the last bytes.
type chunks struct {
	data  []byte
	limit int
	end   error
}

func (c *chunks) Read(p []byte) (int, error) {
	if c.limit <= 0 {
		return 0, errors.New("chunk limit must be positive")
	}
	n := copy(p, c.data[:min(len(c.data), c.limit)])
	c.data = c.data[n:]
	if len(c.data) == 0 {
		return n, c.end
	}
	return n, nil
}

// Intentionally wrong: assumes a full Read and checks err before using n.
// The second return value exposes how many body bytes were actually read.
func naive(r io.Reader) ([]byte, int, error) {
	var header [4]byte
	n, err := r.Read(header[:])
	if err != nil {
		return nil, 0, err
	}
	if n != len(header) {
		return nil, 0, io.ErrUnexpectedEOF
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxPayload {
		return nil, 0, errOversize
	}
	body := make([]byte, size)
	n, err = r.Read(body)
	if err != nil {
		return nil, n, err
	}
	return body[:n], n, nil
}

// Fixed, small synthetic inputs only.
func frame(s string) []byte {
	return append(binary.BigEndian.AppendUint32(nil, uint32(len(s))), s...)
}

func main() {
	data := frame("GoScope")
	for _, limit := range []int{4, 8} {
		body, n, err := naive(&chunks{data, limit, io.EOF})
		fmt.Printf("naive limit=%d bodyRead=%d emitted=%q err=%v\n", limit, n, body, err)
		show("full", data, limit, io.EOF)
	}
	multi := append(frame("A"), frame("")...)
	multi = append(multi, frame("ไทย")...)
	show("multiple", multi, 1, io.EOF)
	show("empty-stream", nil, 2, io.EOF)
	show("cut-header", data[:2], 2, io.EOF)
	show("cut-body", data[:7], 2, io.EOF)
	show("oversize", binary.BigEndian.AppendUint32(nil, maxPayload+1), 4, io.EOF)
	fault := errors.New("interrupted")
	show("partial+error", data[:7], 2, fault)
	show("complete+error", data, 2, fault)
}

func show(name string, data []byte, limit int, end error) {
	d := decoder{in: input{src: &chunks{data, limit, end}}}
	fmt.Printf("%s limit=%d", name, limit)
	for {
		body, err := d.next()
		if err != nil {
			fmt.Printf(" err=%v\n", err)
			return
		}
		fmt.Printf(" frame=%q", body)
	}
}
