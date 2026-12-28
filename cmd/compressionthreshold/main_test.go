package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"testing"
)

func TestPayload(t *testing.T) {
	for _, n := range []int{-1, 0, 10, maxSize + 1} {
		if _, err := payload(n, true); err == nil {
			t.Fatalf("accepted %d", n)
		}
	}
	empty, err := payload(11, false)
	if err != nil || string(empty) != `{"data":""}` {
		t.Fatalf("%q %v", empty, err)
	}
	a, _ := payload(128, true)
	b, _ := payload(128, false)
	if bytes.Equal(a, b) || !bytes.HasPrefix(b, []byte(`{"data":"ORDER123ORDER123`)) {
		t.Fatal("unexpected fixtures")
	}
}

func TestRoundTrip(t *testing.T) {
	for _, size := range []int{11, 128, 4096, maxSize} {
		for _, noisy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/random=%t", size, noisy), func(t *testing.T) {
				t.Parallel()
				src, err := payload(size, noisy)
				if err != nil || !json.Valid(src) || len(src) != size {
					t.Fatalf("fixture %v len=%d", err, len(src))
				}
				original, _ := payload(size, noisy)
				for _, m := range methods {
					body, err := encode(src, m.level)
					if err != nil {
						t.Fatal(err)
					}
					if m.level == identity && !bytes.Equal(body, original) {
						t.Fatal("plain mismatch")
					}
					if m.level != identity && !bytes.HasPrefix(body, []byte{0x1f, 0x8b}) {
						t.Fatal("missing gzip header")
					}
					if err := verify(original, body, m.level); err != nil {
						t.Fatalf("%s: %v", m.name, err)
					}
					if !bytes.Equal(src, original) {
						t.Fatal("changed input")
					}
				}
			})
		}
	}
}

func TestBadBody(t *testing.T) {
	if _, err := encode(nil, 10); err == nil {
		t.Fatal("accepted invalid level")
	}
	src := []byte(`{"data":"x"}`)
	const level = gzip.DefaultCompression
	body, err := encode(src, level)
	if err != nil {
		t.Fatal(err)
	}
	corrupt := bytes.Clone(body)
	corrupt[len(body)-8] ^= 1
	for _, bad := range [][]byte{nil, body[:len(body)-1], corrupt, append(bytes.Clone(body), body...)} {
		if verify(src, bad, level) == nil {
			t.Fatal("accepted bad gzip")
		}
	}
	wrong := bytes.Clone(src)
	wrong[9] = 'y'
	if verify(wrong, body, level) == nil || verify(wrong, src, identity) == nil {
		t.Fatal("accepted different bytes")
	}
}

func TestModel(t *testing.T) {
	// 1000 bytes at 10 Mbps take 800 us. Saving 250 bytes buys 200 us.
	if transferUS(1000, 10) != 800 || transferUS(750, 10)+200 != 800 {
		t.Fatal("units or break-even")
	}
	for _, tc := range []struct {
		saved int
		extra float64
		want  string
	}{
		{250, 200, "<10.000"}, {0, 200, "none"}, {-250, 200, "none"},
		{250, 0, "all"}, {0, 0, "none"}, {-250, 0, "none"},
		{250, -200, "all"}, {0, -200, "all"}, {-250, -200, ">10.000"},
	} {
		if got := wins(tc.saved, tc.extra); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}
