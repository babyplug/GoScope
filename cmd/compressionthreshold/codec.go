// Command compressionthreshold measures encoding and models body transfer.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
)

const (
	seed     = 56
	maxSize  = 64 << 10
	identity = -2 // private sentinel, never passed to gzip
)

// The two inputs have the same JSON envelope and exact byte length.
// Random symbols are drawn from a JSON-safe, 64-character alphabet.
func payload(size int, noisy bool) ([]byte, error) {
	const prefix = `{"data":"`
	const suffix = `"}`
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	if size < len(prefix)+len(suffix) || size > maxSize {
		return nil, fmt.Errorf("invalid body size %d", size)
	}
	p := make([]byte, size)
	copy(p, prefix)
	copy(p[size-len(suffix):], suffix)
	rng := rand.New(rand.NewSource(seed))
	for i := len(prefix); i < size-len(suffix); i++ {
		p[i] = "ORDER123"[(i-len(prefix))%8]
		if noisy {
			p[i] = alphabet[rng.Intn(len(alphabet))]
		}
	}
	if !json.Valid(p) {
		return nil, fmt.Errorf("invalid synthetic JSON")
	}
	return p, nil
}

// Each response gets a fresh destination, including the uncompressed copy.
func encode(src []byte, level int) ([]byte, error) {
	var dst bytes.Buffer
	if level == identity {
		dst.Write(src)
		return dst.Bytes(), nil
	}
	w, err := gzip.NewWriterLevel(&dst, level)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(src); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return dst.Bytes(), nil
}

func verify(src, body []byte, level int) error {
	got := body
	if level != identity {
		r, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return err
		}
		// Allow one extra byte to detect excess output. Exact matches read
		// through EOF so gzip also checks its trailer.
		got, err = io.ReadAll(io.LimitReader(r, int64(len(src))+1))
		closeErr := r.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	if !bytes.Equal(src, got) {
		return fmt.Errorf("round trip mismatch")
	}
	return nil
}
