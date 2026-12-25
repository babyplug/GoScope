package main

import (
	"reflect"
	"testing"
)

func TestLayout(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(original{}), reflect.TypeOf(reordered{})} {
		t.Run(typ.Name(), func(t *testing.T) {
			l := inspect(typ)
			if len(l.fields) != typ.NumField() {
				t.Fatal("missing fields")
			}
			var data, gaps, end uintptr
			for i, f := range l.fields {
				want := typ.Field(i)
				align := uintptr(want.Type.FieldAlign())
				if f.Name != want.Name || f.Offset != want.Offset || f.Offset%align != 0 || end+f.gap != want.Offset {
					t.Fatalf("field %s: end=%d gap=%d offset=%d, expected offset=%d alignment=%d", want.Name, end, f.gap, f.Offset, want.Offset, align)
				}
				data += want.Type.Size()
				gaps += f.gap
				end = want.Offset + want.Type.Size()
			}
			if l.data != data || l.internal != gaps || end+l.tail != typ.Size() || l.data+l.internal+l.tail != typ.Size() {
				t.Fatalf("fields %d + gaps %d + tail %d, struct size %d", l.data, l.internal, l.tail, typ.Size())
			}
			if l.total() != int64(reflect.ArrayOf(1_000_000, typ).Size()) {
				t.Errorf("incorrect array size %d", l.total())
			}
		})
	}
}

func TestComparison(t *testing.T) {
	a, b := inspect(reflect.TypeOf(original{})), inspect(reflect.TypeOf(reordered{}))
	// With these three fields, moving Count to the front saves one
	// alignment unit on Go targets with 4- or 8-byte int64 alignment.
	align := reflect.TypeOf(int64(0)).FieldAlign()
	if align == 4 || align == 8 {
		if a.internal != uintptr(align-1) || b.internal != 0 || a.total()-b.total() != int64(align)*1_000_000 {
			t.Fatalf("alignment %d, gaps %d/%d, savings %d", align, a.internal, b.internal, a.total()-b.total())
		}
	}
}
