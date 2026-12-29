package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
)

func check(t *testing.T, r io.Reader, want []string, end error) {
	t.Helper()
	d := decoder{in: input{src: r}}
	var frames [][]byte
	for i := range want {
		got, err := d.next()
		if err != nil || got == nil || string(got) != want[i] {
			t.Fatalf("frame %d length=%d err=%v", i, len(got), err)
		}
		frames = append(frames, got)
	}
	for range 2 {
		got, err := d.next()
		if got != nil || !errors.Is(err, end) {
			t.Fatalf("after frames: got %d bytes, %v want %v", len(got), err, end)
		}
		if end == io.EOF && err != io.EOF {
			t.Fatalf("clean EOF must be exact: %v", err)
		}
	}
	// Earlier payloads must still be usable after subsequent reads.
	for i, p := range frames {
		if string(p) != want[i] {
			t.Fatal("payload overwritten", i)
		}
	}
}

func TestChunks(t *testing.T) {
	want := []string{"", "abc", "\x00\xff", "ไทย", "last"}
	var data []byte
	for _, s := range want {
		data = append(data, frame(s)...)
	}
	before := slices.Clone(data)
	for _, limit := range []int{1, 2, 3, 4, 5, 7, 32, 1024} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			check(t, &chunks{data, limit, io.EOF}, want, io.EOF)
		})
	}
	check(t, bytes.NewReader(data), want, io.EOF) // EOF on a separate call
	if !bytes.Equal(before, data) {
		t.Fatal("mutated input")
	}
}

func TestEveryCut(t *testing.T) {
	// Independent on-wire example, including a valid zero-length frame.
	data := []byte{0, 0, 0, 1, 'A', 0, 0, 0, 0, 0, 0, 0, 3, 'x', 'y', 'z'}
	for cut := 0; cut <= len(data); cut++ {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			var want []string
			if cut >= 5 {
				want = append(want, "A")
			}
			if cut >= 9 {
				want = append(want, "")
			}
			if cut == 16 {
				want = append(want, "xyz")
			}
			end := io.ErrUnexpectedEOF
			if cut == 0 || cut == 5 || cut == 9 || cut == 16 {
				end = io.EOF
			}
			check(t, &chunks{data[:cut], 2, io.EOF}, want, end)
			check(t, bytes.NewReader(data[:cut]), want, end)
		})
	}
}

func TestInterrupted(t *testing.T) {
	fault := errors.New("transport failed")
	for _, tc := range []struct {
		name string
		data []byte
		want []string
	}{
		{"before header", nil, nil},
		{"partial header", frame("a")[:3], nil},
		{"full header", frame("a")[:4], nil},
		{"partial body", frame("abc")[:6], nil},
		{"full body", frame("abc"), []string{"abc"}},
		{"zero length", frame(""), []string{""}},
		{"after complete prefix", append(frame("ok"), frame("bad")[:5]...), []string{"ok"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check(t, &chunks{tc.data, 2, fault}, tc.want, fault)
		})
	}
}

func TestBounds(t *testing.T) {
	s := strings.Repeat("x", maxPayload)
	check(t, &chunks{frame(s), 257, io.EOF}, []string{s}, io.EOF)
	for _, size := range []uint32{maxPayload + 1, ^uint32(0)} {
		data := binary.BigEndian.AppendUint32(nil, size)
		r := bytes.NewReader(append(data, frame("untouched")...))
		check(t, r, nil, errOversize)
		if r.Len() != len(frame("untouched")) {
			t.Fatal("consumed oversized body")
		}
	}
}

type pauses struct {
	left int
	src  io.Reader
}

func (p *pauses) Read(b []byte) (int, error) {
	if p.left > 0 {
		p.left--
		return 0, nil
	}
	return p.src.Read(b)
}

func TestNoProgress(t *testing.T) {
	check(t, &pauses{3, bytes.NewReader(frame("ok"))}, []string{"ok"}, io.EOF)
	stuck := &pauses{101, bytes.NewReader(nil)}
	check(t, stuck, nil, io.ErrNoProgress)
	if stuck.left != 1 {
		t.Fatal("unexpected number of reads", stuck.left)
	}
}

func TestNaiveFailures(t *testing.T) {
	for _, tc := range []struct {
		limit, n int
		body     string
		err      error
	}{
		{2, 0, "", io.ErrUnexpectedEOF},
		{4, 4, "GoSc", nil},
		{8, 7, "", io.EOF},
	} {
		got, n, err := naive(&chunks{frame("GoScope"), tc.limit, io.EOF})
		if n != tc.n || string(got) != tc.body || err != tc.err {
			t.Fatal(tc.limit, n, string(got), err)
		}
		check(t, &chunks{frame("GoScope"), tc.limit, io.EOF}, []string{"GoScope"}, io.EOF)
	}
}

func TestIndependentDecoders(t *testing.T) {
	data := append(frame("first"), frame("second")...)
	var wg sync.WaitGroup
	for limit := 1; limit <= 16; limit++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			check(t, &chunks{data, limit, io.EOF}, []string{"first", "second"}, io.EOF)
		}()
	}
	wg.Wait()
}
