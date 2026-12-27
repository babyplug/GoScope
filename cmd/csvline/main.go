// Command csvline compares three ways to assemble one CSV record.
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type example struct {
	name   string
	fields []string
}

func examples() []example {
	out := []example{{"mixed", []string{"SKU-42", "ชา,เย็น", `size "L"`, "", "a\nb", "50%"}}}
	for _, shape := range [][2]int{{2, 1}, {2, 256}, {32, 1}, {32, 256}, {8, 4095}, {128, 255}} {
		n, width := shape[0], shape[1]
		fields := make([]string, n)
		for i := range fields {
			fields[i] = strings.Repeat(string(rune('a'+i%26)), width)
		}
		out = append(out, example{fmt.Sprintf("%dx%d", n, width), fields})
	}
	return out
}

// Write the original fields as a single record, independently of prepare.
func reference(fields []string) (string, error) {
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	if err := w.Write(fields); err != nil {
		return "", err
	}
	w.Flush()
	return buf.String(), w.Error()
}

func checked(fields []string) (record, string, error) {
	want, err := reference(fields)
	if err != nil {
		return record{}, "", err
	}
	r, err := prepare(fields)
	if err != nil {
		return record{}, "", err
	}
	if r.size != len(want) {
		return record{}, "", fmt.Errorf("size %d, expected %d", r.size, len(want))
	}
	for _, m := range methods {
		if m.assemble(r) != want {
			return record{}, "", fmt.Errorf("%s differs from csv.Writer", m.name)
		}
	}
	return r, want, nil
}

func run() error {
	for _, ex := range examples() {
		r, want, err := checked(ex.fields)
		if err != nil {
			return fmt.Errorf("%s: %w", ex.name, err)
		}
		fmt.Printf("%s fields=%d bytes=%d matched=%d\n", ex.name, len(r.fields), r.size, len(methods))
		if ex.name == "mixed" {
			fmt.Printf("record=%q\n", want)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
