// Command bufferpool audits reuse separately from the timing benchmarks.
package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
)

const (
	batch  = 100
	cycles = 3
)

var streams = []string{"small", "mixed"}

func inputs(stream string) [batch][]byte {
	var data [batch][]byte
	for i := range data {
		size := small
		if stream == "mixed" && i == batch-1 {
			size = large
		}
		data[i] = bytes.Repeat([]byte{byte(i + 1)}, size)
	}
	return data
}

func check(r *recycler, data *[batch][]byte) (audit, error) {
	var a audit
	var outputs [cycles][batch][]byte
	for c := range outputs {
		for i, payload := range data {
			outputs[c][i] = r.process(payload, &a)
		}
	}
	// Check all earlier results after the buffer has had chances to be reused.
	for c := range outputs {
		for i, payload := range data {
			if !bytes.Equal(outputs[c][i], payload) {
				return a, fmt.Errorf("wrong output at cycle %d item %d", c, i)
			}
		}
	}
	if a.created+a.reused != cycles*batch {
		return a, fmt.Errorf("incomplete audit: %+v", a)
	}
	return a, nil
}

func main() {
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d capLimit=%d batch=%d cycles=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), limit, batch, cycles)
	fmt.Println("stream policy verified created reused oversizedForSmall discarded")
	for _, stream := range streams {
		data := inputs(stream)
		for _, policy := range policies {
			a, err := check(&recycler{policy: policy}, &data)
			if err != nil {
				fmt.Fprintln(os.Stderr, stream, policy, err)
				os.Exit(1)
			}
			fmt.Printf("%s %s %d %d %d %d %d\n", stream, policy, cycles*batch, a.created, a.reused, a.oversizedForSmall, a.discarded)
		}
	}
}
