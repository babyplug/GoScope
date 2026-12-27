package main

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

func TestTransfer(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		initial, next, reused []byte
	}{
		{"nil", nil, []byte("new"), nil},
		{"empty", []byte{}, []byte("new"), []byte{}},
		{"empty-with-capacity", make([]byte, 0, 8), []byte("new"), []byte{}},
		{"one", []byte("a"), []byte("b"), []byte("b")},
		{"equal", []byte("order-01"), []byte("order-02"), []byte("order-02")},
		{"shorter", []byte("abcdef"), []byte("XY"), []byte("XYcdef")},
		{"longer", []byte("abc"), []byte("12345"), []byte("123")},
		{"no-write", []byte("old"), nil, []byte("old")},
		{"binary", []byte{0, 255, 0}, []byte{1, 0}, []byte{1, 0, 0}},
	} {
		for _, clone := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/clone=%t", tc.name, clone), func(t *testing.T) {
				var buf []byte
				if tc.initial != nil {
					buf = make([]byte, len(tc.initial), cap(tc.initial))
					copy(buf, tc.initial)
				}
				msg := transfer(buf, tc.next, clone)
				want := tc.reused
				if clone {
					want = tc.initial
				}
				if !bytes.Equal(buf, tc.reused) || !bytes.Equal(msg, want) || (msg == nil) != (want == nil) {
					t.Fatalf("sender=%#v receiver=%#v want %#v and %#v", buf, msg, tc.reused, want)
				}
				if len(buf) > 0 {
					// After both sides finish, probe aliasing even for a no-op overwrite.
					before := msg[0]
					buf[0] ^= 0xff
					if (msg[0] == before) != clone {
						t.Fatal("unexpected backing array ownership")
					}
				}
			})
		}
	}
}

func TestConcurrentTransfers(t *testing.T) {
	const workers = 16
	start := make(chan struct{})
	var done sync.WaitGroup
	done.Add(workers)
	for id := range workers {
		go func() {
			defer done.Done()
			<-start
			for i := range 64 {
				buf := []byte{byte(id), byte(i), 0}
				clone := i%2 == 0
				msg := transfer(buf, []byte{byte(id), byte(i), 1}, clone)
				want := byte(1)
				if clone {
					want = 0
				}
				if !bytes.Equal(msg, []byte{byte(id), byte(i), want}) || buf[2] != 1 {
					t.Errorf("worker=%d iteration=%d got %v, sender %v", id, i, msg, buf)
					return
				}
			}
		}()
	}
	close(start)
	done.Wait()
}

var prepared []byte

// Measure only preparation, excluding goroutines, channels and buffer reuse.
func BenchmarkPrepare(b *testing.B) {
	for _, size := range []int{64, 4096, 65536} {
		buf := bytes.Repeat([]byte{42}, size)
		for _, clone := range []bool{false, true} {
			b.Run(fmt.Sprintf("bytes=%d/clone=%t", size, clone), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					prepared = prepare(buf, clone)
				}
			})
		}
	}
}
