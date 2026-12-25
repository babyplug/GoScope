package main

import (
	"bytes"
	"runtime"
	"sync"
	"testing"
)

func TestCapacity(t *testing.T) {
	for _, capacity := range []int{limit - 1, limit, limit + 1, large} {
		for _, policy := range []string{all, capped} {
			r := &recycler{policy: policy}
			// Length is deliberately tiny even for an oversized backing array.
			b := bytes.NewBuffer(make([]byte, 1, capacity))
			if got, want := r.release(b), policy == all || capacity <= limit; got != want {
				t.Fatalf("%s cap=%d: returned=%t want=%t", policy, capacity, got, want)
			}
		}
	}
}

func TestIndependentCopy(t *testing.T) {
	// Force reuse directly instead of relying on sync.Pool.Get returning b.
	var b bytes.Buffer
	source := []byte("original")
	first := writeCopy(&b, source)
	source[0] = 'X'
	second := writeCopy(&b, []byte("replaced"))
	if string(first) != "original" || string(second) != "replaced" {
		t.Fatal("result aliases source or buffer")
	}
	first[0] = 'Y'
	if string(second) != "replaced" || b.String() != "replaced" {
		t.Fatal("mutation reached another owner")
	}
}

func TestStreams(t *testing.T) {
	for _, stream := range streams {
		data := inputs(stream)
		for i, p := range data {
			want := small
			if stream == "mixed" && i == 99 {
				want = large
			}
			if len(p) != want {
				t.Fatalf("%s item %d length=%d", stream, i, len(p))
			}
		}
		for _, policy := range policies {
			r := &recycler{policy: policy}
			a, err := check(r, &data)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if policy == capped && stream == "mixed" {
				want = cycles
			}
			if a.discarded != want || (policy != all && a.oversizedForSmall != 0) || (policy == fresh && a.reused != 0) {
				t.Fatalf("%s %s: unexpected audit %+v", stream, policy, a)
			}
			if len(r.process(nil, nil)) != 0 {
				t.Fatal("nonempty result for empty payload")
			}
		}
	}
}

func TestParallelOwnership(t *testing.T) {
	for _, policy := range policies {
		t.Run(policy, func(t *testing.T) {
			r := &recycler{policy: policy}
			var wg sync.WaitGroup
			const workers = 4
			wg.Add(workers)
			gate := make(chan struct{})
			for id := 0; id < workers; id++ {
				go func() {
					defer wg.Done()
					<-gate
					src := bytes.Repeat([]byte{byte(id + 1)}, large)
					saved := r.process(src, nil)
					for i := 0; i < batch; i++ {
						p := bytes.Repeat([]byte{byte(10 + i)}, small)
						got := r.process(p, nil)
						if !bytes.Equal(got, p) {
							t.Errorf("worker %d item %d", id, i)
							return
						}
						got[0]++
					}
					if !bytes.Equal(saved, src) {
						t.Errorf("worker %d lost original output", id)
					}
				}()
			}
			close(gate)
			wg.Wait()
		})
	}
}

func BenchmarkBuffer(b *testing.B) {
	for _, stream := range streams {
		data := inputs(stream)
		for _, policy := range policies {
			b.Run(stream+"/"+policy, func(b *testing.B) {
				r := &recycler{policy: policy}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					for j := range data {
						out := r.process(data[j], nil)
						runtime.KeepAlive(out)
					}
				}
			})
		}
	}
}
