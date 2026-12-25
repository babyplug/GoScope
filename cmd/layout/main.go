package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"text/tabwriter"
)

type original struct {
	Flag  bool
	Count int64
	ID    byte
}

type reordered struct {
	Count int64
	Flag  bool
	ID    byte
}

type field struct {
	reflect.StructField
	gap uintptr
}

type layout struct {
	typ                  reflect.Type
	fields               []field
	data, internal, tail uintptr
}

func inspect(t reflect.Type) layout {
	l := layout{typ: t}
	var end uintptr
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		gap := f.Offset - end
		l.fields = append(l.fields, field{f, gap})
		l.internal += gap
		l.data += f.Type.Size()
		end = f.Offset + f.Type.Size()
	}
	l.tail = t.Size() - end
	return l
}

const instances = 1_000_000

func (l layout) total() int64 {
	return int64(l.typ.Size()) * instances
}

func (l layout) print(w io.Writer) {
	fmt.Fprintf(w, "\n%s (alignment %d bytes)\n", l.typ.Name(), l.typ.Align())
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Field\tType\tOffset\tSize\tAlignment\tPadding before")
	for _, f := range l.fields {
		fmt.Fprintf(table, "%s\t%s\t%d\t%d\t%d\t%d\n", f.Name, f.Type, f.Offset, f.Type.Size(), f.Type.FieldAlign(), f.gap)
	}
	table.Flush()
	fmt.Fprintf(w, "Fields %d + internal padding %d + tail padding %d = %d bytes\n", l.data, l.internal, l.tail, l.typ.Size())
	fmt.Fprintf(w, "%d instances = %d bytes\n", instances, l.total())
}

func main() {
	fmt.Printf("GOOS=%s GOARCH=%s Go=%s (byte is uint8)\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	a, b := inspect(reflect.TypeOf(original{})), inspect(reflect.TypeOf(reordered{}))
	a.print(os.Stdout)
	b.print(os.Stdout)
	fmt.Printf("\nSavings per instance = %d bytes\nSavings for %d instances = %d bytes\n",
		int64(a.typ.Size())-int64(b.typ.Size()), instances, a.total()-b.total())
}
