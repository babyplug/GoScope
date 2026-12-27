package main

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

const (
	blockSize   = 64 << 10
	slots       = 128
	rounds      = 2048
	every       = 16
	memoryLimit = 64 << 20
	procs       = 4
	timed       = "timed"
	sampled     = "sampled"
)

type result struct {
	GOGC, Limit, Procs       int
	Mode                     string
	LiveBytes                int
	Checksum                 uint64
	Elapsed                  time.Duration
	NumGC                    uint32
	TotalAlloc, PauseTotalNs uint64
	Samples                  int
	MaxHeapAlloc             uint64
}

func settings(mode string) result {
	m := []metrics.Sample{{Name: "/gc/gogc:percent"}, {Name: "/gc/gomemlimit:bytes"}}
	metrics.Read(m)
	return result{Mode: mode, GOGC: int(m[0].Value.Uint64()), Limit: int(m[1].Value.Uint64()), Procs: runtime.GOMAXPROCS(0)}
}

type ring [slots][]byte

// Touch each 4 KiB interval and give each allocation a distinct identity.
func block(id int) []byte {
	b := make([]byte, blockSize)
	for off := 0; off < len(b); off += 4096 {
		binary.LittleEndian.PutUint64(b[off:], uint64(id))
	}
	return b
}

func (r *result) verifyLive(live *ring) error {
	// The fixed workload replaces every slot an integral number of times.
	for i, b := range live {
		if len(b) != blockSize {
			return fmt.Errorf("slot %d has %d bytes", i, len(b))
		}
		for off := 0; off < len(b); off += 4096 {
			if binary.LittleEndian.Uint64(b[off:]) != uint64(rounds+i+1) {
				return fmt.Errorf("invalid live block at slot %d offset %d", i, off)
			}
		}
		r.LiveBytes += len(b)
		r.Checksum += binary.LittleEndian.Uint64(b)
	}
	return nil
}

func measure(mode string) (result, error) {
	if mode != timed && mode != sampled {
		return result{}, fmt.Errorf("unknown child mode %q", mode)
	}
	r := settings(mode)
	var live ring
	for i := range live {
		live[i] = block(i + 1)
	}
	// Normalize the initial live set before either interval begins.
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if mode == sampled {
		r.MaxHeapAlloc = before.HeapAlloc
		r.Samples = 1
	}
	start := time.Now()
	for i := 0; i < rounds; i++ {
		j := i % slots
		r.Checksum += binary.LittleEndian.Uint64(live[j])
		live[j] = block(slots + i + 1)
		if mode == sampled && (i+1)%every == 0 {
			runtime.ReadMemStats(&after)
			r.MaxHeapAlloc = max(r.MaxHeapAlloc, after.HeapAlloc)
			r.Samples++
		}
	}
	if mode == timed {
		r.Elapsed = time.Since(start)
		runtime.ReadMemStats(&after)
		r.NumGC = after.NumGC - before.NumGC
		r.TotalAlloc = after.TotalAlloc - before.TotalAlloc
		r.PauseTotalNs = after.PauseTotalNs - before.PauseTotalNs
	}
	if after.NumForcedGC != before.NumForcedGC {
		return result{}, fmt.Errorf("forced GC during workload")
	}
	if err := r.verifyLive(&live); err != nil {
		return result{}, err
	}
	runtime.KeepAlive(live)
	return r, nil
}
