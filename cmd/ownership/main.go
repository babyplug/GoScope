// Command ownership shows what a receiver sees after ordered buffer reuse.
package main

import (
	"fmt"
	"slices"
)

func prepare(buf []byte, clone bool) []byte {
	if clone {
		return slices.Clone(buf)
	}
	return buf
}

// transfer overwrites the prefix that fits in buf, without resizing it.
// The caller owns buf exclusively until transfer returns.
func transfer(buf, next []byte, clone bool) []byte {
	payload := make(chan []byte, 1)
	received := make(chan struct{})
	overwritten := make(chan struct{})

	go func() {
		payload <- prepare(buf, clone)
		<-received
		copy(buf, next)
		close(overwritten)
	}()

	msg := <-payload
	close(received) // Only the slice header has been received.
	<-overwritten   // The sender has finished writing the backing array.
	return msg
}

func main() {
	for _, mode := range []struct {
		name  string
		clone bool
	}{
		{"shared", false},
		{"cloned", true},
	} {
		buf := []byte("order-01")
		original := string(buf)
		msg := transfer(buf, []byte("order-02"), mode.clone)
		fmt.Printf("%s original=%q reused=%q receiver=%q\n", mode.name, original, buf, msg)
	}
}
