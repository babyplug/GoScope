package main

import (
	"bufio"
	"fmt"
	"io"
)

const (
	records       = 65536
	badItem       = records - 2 // one-based
	firstID int64 = 1<<53 + 1
)

type fixture struct {
	complete, prefix totals
	badByte          int64 // zero-based file offset of first digit in badItem's units
}

// Generate directly into a file. Neither measurement holds the input bytes.
func generate(dst io.Writer) (fixture, error) {
	w := bufio.NewWriter(dst)
	var f fixture
	var offset int64
	for i := 1; i <= records; i++ {
		sep := ","
		if i == 1 {
			sep = "["
		}
		id := firstID + int64(i-1)
		units := int64((i-1)%100 + 1)
		if i == 1 {
			units = firstID
		}
		n, err := fmt.Fprintf(w, "%s\n{\"id\":%d,\"units\":", sep, id)
		if err != nil {
			return fixture{}, err
		}
		offset += int64(n)
		if i == badItem {
			f.prefix = f.complete
			f.badByte = offset
		}
		n, err = fmt.Fprintf(w, "%d}", units)
		if err != nil {
			return fixture{}, err
		}
		offset += int64(n)
		f.complete.Count++
		f.complete.Sum += units
		f.complete.LastID = id
	}
	if _, err := w.WriteString("\n]\n"); err != nil {
		return fixture{}, err
	}
	return f, w.Flush()
}
