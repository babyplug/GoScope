// Command escape compares three ways to create and consume the same records.
package main

import (
	"fmt"
	"os"
	"runtime"
)

func verify(first uint64, slots *[batchSize]*Record) (uint64, error) {
	var sum uint64
	for i, r := range slots {
		if r == nil || *r != newValue(first+uint64(i)) {
			return 0, fmt.Errorf("invalid retained record at slot %d", i)
		}
		sum += checksum(*r)
	}
	return sum, nil
}

func main() {
	const first = 1
	var slots [batchSize]*Record
	value := valueBatch(first)
	immediate := immediateBatch(first)
	retained := retainedBatch(first, &slots)
	after, err := verify(first, &slots)
	if err != nil || value != immediate || value != retained || value != after {
		fmt.Fprintf(os.Stderr, "mismatch: value=%d immediate=%d retained=%d after=%d err=%v\n", value, immediate, retained, after, err)
		os.Exit(1)
	}
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d records=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0), batchSize)
	fmt.Printf("value=%d immediate=%d retained=%d after=%d\n", value, immediate, retained, after)
}
