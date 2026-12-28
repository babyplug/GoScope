package main

import (
	"os"
	"testing"
)

type order struct{ price, qty int64 }

func orders() []order {
	rows := make([]order, 4096)
	for i := range rows {
		rows[i] = order{int64(100 + i*37%9900), int64(1 + i%7)}
	}
	return rows
}

func indexed(rows []order) int64 {
	var sum int64
	for i := range rows {
		sum += rows[i].price * rows[i].qty
	}
	return sum
}

func values(rows []order) int64 {
	var sum int64
	for _, row := range rows {
		sum += row.price * row.qty
	}
	return sum
}

// The complete result is the total in minor units.
const checksum int64 = 81562195

var sink int64

func BenchmarkOrders(b *testing.B) {
	rows := orders()
	if indexed(rows) != checksum || values(rows) != checksum {
		b.Fatal("wrong total")
	}
	method := indexed
	switch os.Getenv("G58_METHOD") {
	case "", "A":
	case "B":
		method = values
	default:
		b.Fatal("unknown method")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = method(rows)
	}
	b.StopTimer()
	if sink != checksum {
		b.Fatal("wrong benchmark output")
	}
}
