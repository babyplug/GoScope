package main

import (
	"runtime"
	"testing"
)

func TestBatches(t *testing.T) {
	for _, first := range []uint64{0, 1, 31, 64, 1 << 40} {
		var slots [batchSize]*Record
		got := retainedBatch(first, &slots)
		after, err := verify(first, &slots)
		if err != nil {
			t.Fatal(err)
		}
		var want uint64
		for id := first; id < first+batchSize; id++ {
			want += id + (id%7+1)*(id%31+100)
		}
		if v, p := valueBatch(first), immediateBatch(first); v != want || p != want || got != want || after != want {
			t.Fatalf("first=%d: value=%d immediate=%d retained=%d after=%d want=%d", first, v, p, got, after, want)
		}
	}
}

func TestRetainedLifetime(t *testing.T) {
	var slots [batchSize]*Record
	retainedBatch(1, &slots)
	saved := slots
	retainedBatch(1, &slots)
	seen := make(map[*Record]bool)
	for _, batch := range []*[batchSize]*Record{&saved, &slots} {
		for i, r := range batch {
			if r == nil || seen[r] {
				t.Fatalf("nil or aliased pointer at slot %d", i)
			}
			seen[r] = true
		}
	}
	slots[0].Price++
	if _, err := verify(1, &saved); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(1, &slots); err == nil {
		t.Fatal("missed mutation")
	}
}

func BenchmarkEscape(b *testing.B) {
	b.Run("value", func(b *testing.B) {
		var sum uint64
		for i := 0; i < b.N; i++ {
			sum += valueBatch(uint64(i) * batchSize)
		}
		runtime.KeepAlive(sum)
	})
	b.Run("immediate", func(b *testing.B) {
		var sum uint64
		for i := 0; i < b.N; i++ {
			sum += immediateBatch(uint64(i) * batchSize)
		}
		runtime.KeepAlive(sum)
	})
	b.Run("retained", func(b *testing.B) {
		var slots [batchSize]*Record
		var sum uint64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sum += retainedBatch(uint64(i)*batchSize, &slots)
		}
		runtime.KeepAlive(sum)
		b.StopTimer()
		if _, err := verify(uint64(b.N-1)*batchSize, &slots); err != nil {
			b.Fatal(err)
		}
	})
}
