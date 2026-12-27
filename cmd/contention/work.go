package main

import "sync"

const (
	rows    = 32768
	workers = 16
)

type row [128]byte

func dataset(n int) []row {
	in := make([]row, n)
	for i := range in {
		for j := range in[i] {
			in[i][j] = byte(i*37 + (i>>8)*11 + j*j + (i^j)*13)
		}
	}
	return in
}

// Smooth a private copy with fixed endpoints. Each pass reads the preceding pass.
func smooth(x row) row {
	y := x
	for range 16 {
		for j := 1; j < len(x)-1; j++ {
			y[j] = byte((int(x[j-1]) + 2*int(x[j]) + int(x[j+1]) + 2) / 4)
		}
		x = y
	}
	return x
}

type result struct {
	output []row
	count  int
	sum    uint64
}

// The caller owns the result exclusively or holds the batch mutex.
func (r *result) record(i int, x row) {
	r.output[i] = x
	r.count++
	r.sum += uint64(x[len(x)/2])
}

type batch struct {
	mu sync.Mutex
	result
}

func (b *batch) inside(i int, x row) {
	b.mu.Lock()
	b.record(i, smooth(x))
	b.mu.Unlock()
}

func (b *batch) outside(i int, x row) {
	y := smooth(x)
	b.mu.Lock()
	b.record(i, y)
	b.mu.Unlock()
}

type variant func(*batch, int, row)

// A common start gate and static stripes avoid a queue lock in the hot path.
func process(in []row, n int, apply variant) result {
	b := batch{result: result{output: make([]row, len(in))}}
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(n)
	done.Add(n)
	for id := range n {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			for i := id; i < len(in); i += n {
				apply(&b, i, in[i])
			}
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	return b.result
}
