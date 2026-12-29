package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"testing/iotest"
)

const one = `{"id":9007199254740993,"units":7}`

func TestGood(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  totals
	}{
		{" [] \n", totals{}},
		{"[" + one + "]", totals{1, 7, 9007199254740993}},
		{`[{"id":0,"units":0},{"id":-1,"units":9007199254740993},{"id":2,"units":-2}]`, totals{3, 9007199254740991, 2}},
		{`[{"id":9223372036854775807,"units":-9223372036854775808}]`, totals{1, math.MinInt64, math.MaxInt64}},
	} {
		for _, m := range methods {
			var seen int64
			got, err := m.run(iotest.OneByteReader(strings.NewReader(tc.input)), func(n int64) {
				seen++
				if seen != n {
					t.Fatalf("checkpoint %d want %d", n, seen)
				}
			})
			if err != nil || got != tc.want || seen != tc.want.Count {
				t.Fatalf("%s %q got %+v, %v seen %d", m.name, tc.input, got, err, seen)
			}
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, input := range []string{"", "null", "true", "{}", "1", "[null]", "[[]]", "[}", "[", "[{}]",
		`[{"id":1}]`, `[{"units":1}]`, `[{"id":null,"units":1}]`, `[{"id":1,"units":null}]`,
		`[{"id":"1","units":0}]`, `[{"id":1,"units":2.5}]`, `[{"id":1,"units":9223372036854775808}]`,
	} {
		for _, m := range methods {
			if got, err := m.run(strings.NewReader(input), nil); err == nil || got != (totals{}) {
				t.Errorf("%s %q got %+v %v", m.name, input, got, err)
			}
		}
	}
}

func TestBadTail(t *testing.T) {
	for _, suffix := range []string{"", "}", ",]", ",null]", `,{"id":2,"units":!}]`, `,{"id":3,"units":`, "][]", "] 42", "] null", "] x", "]]", "] {"} {
		input := "[" + one + suffix
		a, err := full(strings.NewReader(input), nil)
		if err == nil || a != (totals{}) {
			t.Errorf("full %q got %+v %v", input, a, err)
		}
		b, err := stream(strings.NewReader(input), nil)
		if err == nil || b != (totals{1, 7, 9007199254740993}) {
			t.Errorf("stream %q got %+v %v", input, b, err)
		}
	}
}

func TestOverflow(t *testing.T) {
	for _, tc := range []struct {
		input string
		sum   int64
	}{
		{`[{"id":1,"units":9223372036854775807},{"id":2,"units":1}]`, math.MaxInt64},
		{`[{"id":1,"units":-9223372036854775808},{"id":2,"units":-1}]`, math.MinInt64},
	} {
		a, err := full(strings.NewReader(tc.input), nil)
		if !errors.Is(err, errOverflow) || a != (totals{}) {
			t.Fatal(a, err)
		}
		b, err := stream(strings.NewReader(tc.input), nil)
		if !errors.Is(err, errOverflow) || b != (totals{1, tc.sum, 1}) {
			t.Fatal(b, err)
		}
	}
}

type stalled struct{}

func (stalled) Read([]byte) (int, error) { return 0, nil }

func TestReadFailure(t *testing.T) {
	fault := errors.New("read failure")
	for _, m := range methods {
		for _, prefix := range []string{"", "[", `[{"id":`, "[" + one, "[" + one + "]"} {
			src := io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(fault))
			got, err := m.run(src, nil)
			want := totals{}
			if m.name == "stream" && strings.Contains(prefix, one) {
				want = totals{1, 7, 9007199254740993}
			}
			if !errors.Is(err, fault) || got != want {
				t.Errorf("%s %q got %+v %v", m.name, prefix, got, err)
			}
		}
		if _, err := m.run(stalled{}, nil); !errors.Is(err, io.ErrNoProgress) {
			t.Fatal(m.name, err)
		}
	}
}

// More peeks across a read boundary. A retry after this single failure
// would see the closing bracket and could incorrectly report success.
func TestOneShotFailure(t *testing.T) {
	src := iotest.TimeoutReader(iotest.OneByteReader(strings.NewReader("[]")))
	if _, err := stream(src, nil); !errors.Is(err, iotest.ErrTimeout) {
		t.Fatal(err)
	}
}

func TestFixture(t *testing.T) {
	var buf bytes.Buffer
	f, err := generate(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if f.complete != (totals{65536, 9007199258049408, 9007199254806528}) || f.prefix != (totals{65533, 9007199258049303, 9007199254806525}) {
		t.Fatal(f)
	}
	data := buf.Bytes()
	for _, m := range methods {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			got, err := m.run(bytes.NewReader(data), nil)
			if err != nil || got != f.complete {
				t.Fatal(got, err)
			}
			broken := bytes.Clone(data)
			broken[f.badByte] = '!'
			got, err = m.run(bytes.NewReader(broken), nil)
			var syn *json.SyntaxError
			if !errors.As(err, &syn) {
				t.Fatal(err)
			}
			if m.name == "full" {
				if syn.Offset != f.badByte+1 || got != (totals{}) {
					t.Fatal(syn.Offset, got)
				}
			} else if got != f.prefix || !strings.Contains(err.Error(), "item 65534:") {
				t.Fatal(got, err)
			}
		})
	}
}
