package main

import (
	"math/rand"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestRecordBytes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields []string
		want   string
	}{
		{"no fields", nil, "\n"},
		{"empty field", []string{""}, "\n"},
		{"empty ends", []string{"", "abc", ""}, ",abc,\n"},
		{"two empty", []string{"", ""}, ",\n"},
		{"comma", []string{"a,b", "c"}, "\"a,b\",c\n"},
		{"quotes", []string{`say "yes"`}, "\"say \"\"yes\"\"\"\n"},
		{"breaks", []string{"a\nb", "\r", "end\r\n"}, "\"a\nb\",\"\r\",\"end\r\n\"\n"},
		{"unicode", []string{"ชาเย็น", "🥭", "東京"}, "ชาเย็น,🥭,東京\n"},
		{"spaces", []string{" a", "b ", "\t", "\u2003x"}, "\" a\",b ,\"\t\",\"\u2003x\"\n"},
		{"literal", []string{"%s", "100%", "\\."}, "%s,100%,\"\\.\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.fields)
			r, ref, err := checked(tc.fields)
			if err != nil || ref != tc.want || r.size != len(tc.want) {
				t.Fatalf("got %q (%d bytes), %v want %q", ref, r.size, err, tc.want)
			}
			if !slices.Equal(before, tc.fields) {
				t.Fatal("input modified")
			}
		})
	}
}

func TestCases(t *testing.T) {
	for _, ex := range examples() {
		t.Run(ex.name, func(t *testing.T) {
			r, _, err := checked(ex.fields)
			if err != nil {
				t.Fatal(err)
			}
			if (ex.name == "8x4095" || ex.name == "128x255") && r.size != 32768 {
				t.Fatalf("size=%d", r.size)
			}
		})
	}
}

func TestLongEscaped(t *testing.T) {
	// Exceed the CSV writer's buffer and follow with short and empty fields.
	long := strings.Repeat("ก,\"\n", 4096)
	fields := []string{long, "", long + "\r", "end"}
	r, want, err := checked(fields)
	if err != nil {
		t.Fatal(err)
	}
	clear(fields)
	for _, m := range methods {
		if m.assemble(r) != want {
			t.Fatal(m.name, "retained input slice")
		}
	}
}

func TestSeeded(t *testing.T) {
	rng := rand.New(rand.NewSource(44))
	alphabet := []rune("ab,\r\n\" \t%ก🥭\x00")
	for range 64 {
		fields := make([]string, rng.Intn(17))
		for i := range fields {
			var b strings.Builder
			for range rng.Intn(24) {
				b.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			fields[i] = b.String()
		}
		if _, _, err := checked(fields); err != nil {
			t.Fatalf("%q: %v", fields, err)
		}
	}
}

func TestConcurrentAssembly(t *testing.T) {
	r, want, err := checked([]string{"", "a,b", strings.Repeat("ชา", 50), "\n", "%d", "\""})
	if err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(r.fields)
	var wg sync.WaitGroup
	for range 4 {
		for _, m := range methods {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 10 {
					if m.assemble(r) != want {
						t.Error(m.name, "mismatch")
						return
					}
				}
			}()
		}
	}
	wg.Wait()
	if !slices.Equal(before, r.fields) {
		t.Fatal("prepared fields modified")
	}
}
