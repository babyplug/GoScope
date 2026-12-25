package main

const batchSize = 64

type Record struct {
	ID    uint64
	Units uint64
	Price uint64
}

func newValue(id uint64) Record {
	return Record{ID: id, Units: 1 + id%7, Price: 100 + id%31}
}

func newPointer(id uint64) *Record {
	return &Record{ID: id, Units: 1 + id%7, Price: 100 + id%31}
}

func checksum(r Record) uint64 {
	return r.ID + r.Units*r.Price
}

func valueBatch(first uint64) uint64 {
	var sum uint64
	for i := 0; i < batchSize; i++ {
		r := newValue(first + uint64(i))
		sum += checksum(r)
	}
	return sum
}

func immediateBatch(first uint64) uint64 {
	var sum uint64
	for i := 0; i < batchSize; i++ {
		r := newPointer(first + uint64(i))
		sum += checksum(*r)
	}
	return sum
}

// The caller owns the slots and can read each record after the batch returns.
func retainedBatch(first uint64, slots *[batchSize]*Record) uint64 {
	var sum uint64
	for i := 0; i < batchSize; i++ {
		r := newPointer(first + uint64(i))
		sum += checksum(*r)
		slots[i] = r
	}
	return sum
}
