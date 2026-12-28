// Command bufferedoutput compares synthetic order exports in memory.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

var errSink = errors.New("injected sink failure")

// cutSink accepts a prefix, then fails on the first byte past the cut.
type cutSink struct {
	data bytes.Buffer
	cut  int
}

func (w *cutSink) Write(p []byte) (int, error) {
	left := w.cut - w.data.Len()
	if len(p) > left {
		w.data.Write(p[:left])
		return left, errSink
	}
	return w.data.Write(p)
}

func run() error {
	const orders = 1001
	var reference []byte
	fmt.Printf("orders=%d rowBytes=16 buffer=0 means direct\n", orders)
	for _, size := range []int{0, 64, 256, 4096} {
		var dst bytes.Buffer
		s, err := export(&dst, orders, size)
		if err != nil {
			return err
		}
		if size == 0 {
			reference = dst.Bytes()
		}
		if len(reference) != orders*16 || !bytes.Equal(dst.Bytes(), reference) ||
			s.accepted != len(reference) || s.written != len(reference) {
			return fmt.Errorf("buffer=%d: output mismatch %+v", size, s)
		}
		fmt.Printf("buffer=%d attempts=%d accepted=%d tail=%d calls=%d written=%d match=true\n",
			size, s.attempts, s.accepted, s.tail, s.calls, s.written)
	}

	fmt.Println("orders=4 failAfter=19")
	for _, size := range []int{0, 40, 64} {
		dst := &cutSink{cut: 19}
		s, err := export(dst, 4, size)
		if !errors.Is(err, errSink) || s.written != dst.cut || !bytes.Equal(dst.data.Bytes(), reference[:dst.cut]) {
			return fmt.Errorf("buffer=%d: unexpected failure result %+v err=%v", size, s, err)
		}
		fmt.Printf("buffer=%d attempts=%d accepted=%d calls=%d written=%d err=%v\n",
			size, s.attempts, s.accepted, s.calls, s.written, err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
