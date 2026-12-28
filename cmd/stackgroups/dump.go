package main

import (
	"errors"
	"runtime"
	"strings"
)

const maxDump = 1 << 20

var errTruncated = errors.New("stack dump reached 1 MiB limit")

// A full buffer is ambiguous. Retry the whole snapshot, never parse a prefix.
func capture(stack func([]byte, bool) int) ([]byte, error) {
	for size := 4096; size <= maxDump; size *= 2 {
		buf := make([]byte, size)
		if n := stack(buf, true); n < len(buf) {
			return buf[:n], nil
		}
	}
	return nil, errTruncated
}

type group struct{ state, fn string }
type counts map[group]int

var (
	jobs    = group{"chan receive", "waitForJob"}
	results = group{"chan send", "sendResult"}
)

// Only the first frame identifies the wait site. Ignore callers, creator
// lines, arguments, IDs and optional state details such as elapsed minutes.
func parse(dump []byte) counts {
	out := counts{}
	for _, block := range strings.Split(string(dump), "\n\n") {
		header, frames, ok := strings.Cut(block, "\n")
		if !ok || !strings.HasPrefix(header, "goroutine ") || !strings.HasSuffix(header, "]:") {
			continue
		}
		_, state, ok := strings.Cut(strings.TrimSuffix(header, "]:"), "[")
		if !ok {
			continue
		}
		state, _, _ = strings.Cut(state, ",")
		line, _, _ := strings.Cut(frames, "\n")
		symbol, _, ok := strings.Cut(line, "(")
		if !ok {
			continue
		}
		fn, local := strings.CutPrefix(symbol, "main.")
		if !local {
			fn, local = strings.CutPrefix(symbol, "github.com/babyplug/GoScope/cmd/stackgroups.")
		}
		if !local {
			continue
		}
		if fn == jobs.fn || fn == results.fn {
			out[group{state, fn}]++
		}
	}
	return out
}

func snapshot() (counts, error) {
	dump, err := capture(runtime.Stack)
	if err != nil {
		return nil, err
	}
	return parse(dump), nil
}
