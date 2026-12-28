// Command heapdetective captures one heap profile for two allocation sites.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"
)

const (
	requests     = 4096
	scratchBytes = 8 << 10
	pages        = 32
	pageBytes    = 128 << 10
)

// Return the buffer across a non-inlined call so the temporary payload
// escapes to the heap and has a distinct allocation site.
//
//go:noinline
func scratch(i int) []byte {
	buf := make([]byte, scratchBytes)
	buf[0] = byte(i)
	return buf
}

func churn(n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		buf := scratch(i)
		sum += int(buf[0])
	}
	return sum
}

//go:noinline
func cache(n int) [][]byte {
	kept := make([][]byte, n)
	for i := range kept {
		page := make([]byte, pageBytes)
		page[0] = byte(i)
		kept[i] = page
	}
	return kept
}

func capture(out io.Writer, kept [][]byte) error {
	// Heap accounting can lag collection. Give unreachable scratch buffers
	// two GC cycles before recording, keeping the cache live throughout.
	runtime.GC()
	runtime.GC()
	err := pprof.WriteHeapProfile(out)
	runtime.KeepAlive(kept)
	return err
}

func run(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	sum := churn(requests)
	kept := cache(pages)
	err = capture(f, kept)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Printf("%s %s/%s P=%d MemProfileRate=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), runtime.MemProfileRate)
	fmt.Printf("A scratch requests=%d bytes/each=%d checksum=%d\n", requests, scratchBytes, sum)
	fmt.Printf("B cache pages=%d bytes/each=%d\n", pages, pageBytes)
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: heapdetective NEW_PROFILE")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
