package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

// A record contains escaped fields, without separators or the final LF.
type record struct {
	fields []string
	size   int // exact assembled byte length
}

// Run the same CSV writer on one field at a time, then strip just the
// writer's terminator. Buffer.String makes a string independent of Reset.
func prepare(fields []string) (record, error) {
	r := record{fields: make([]string, len(fields)), size: max(1, len(fields))}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	for i, field := range fields {
		buf.Reset()
		if err := w.Write([]string{field}); err != nil {
			return record{}, err
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return record{}, err
		}
		r.fields[i] = strings.TrimSuffix(buf.String(), "\n")
		r.size += len(r.fields[i])
	}
	return r, nil
}

func concat(r record) string {
	var line string
	for i, field := range r.fields {
		if i == 0 {
			line = field
		} else {
			line += "," + field
		}
	}
	return line + "\n"
}

func builder(r record) string {
	var b strings.Builder
	b.Grow(r.size)
	for i, field := range r.fields {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(field)
	}
	b.WriteByte('\n')
	return b.String()
}

func formatted(r record) string {
	var b strings.Builder
	b.Grow(r.size)
	for i, field := range r.fields {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%s", field)
	}
	b.WriteByte('\n')
	return b.String()
}

var methods = []struct {
	name     string
	assemble func(record) string
}{
	{"concat", concat}, {"builder", builder}, {"fmt", formatted},
}
