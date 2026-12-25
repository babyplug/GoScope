package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
)

type step struct {
	length, capacity int
}

// build records the initial state and each append only when a trace is requested.
func build(n int, preallocate bool, trace *[]step) []int {
	var values []int
	if preallocate {
		values = make([]int, 0, n)
	}
	if trace != nil {
		*trace = append(*trace, step{len(values), cap(values)})
	}
	for i := 0; i < n; i++ {
		values = append(values, i)
		if trace != nil {
			*trace = append(*trace, step{len(values), cap(values)})
		}
	}
	return values
}

func printTrace(name string, trace []step) {
	fmt.Printf("\n%s\nlen\tcap\tchange\n", name)
	changes := 0
	for i, s := range trace {
		change := ""
		if i == 0 {
			change = "initial"
		} else if prev := trace[i-1].capacity; prev != s.capacity {
			changes++
			change = fmt.Sprintf("%d -> %d", prev, s.capacity)
		}
		fmt.Printf("%d\t%d\t%s\n", s.length, s.capacity, change)
	}
	fmt.Printf("Capacity changes after initialization: %d\n", changes)
}

func main() {
	n := flag.Int("n", 16, "number of integers to append (0-10000)")
	flag.Parse()
	if *n < 0 || *n > 10000 || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	var a, b []step
	fromNil := build(*n, false, &a)
	reserved := build(*n, true, &b)
	printTrace("nil", a)
	printTrace("make([]int, 0, n)", b)
	if len(fromNil) != *n || !slices.Equal(fromNil, reserved) {
		fmt.Fprintln(os.Stderr, "sequence mismatch")
		os.Exit(1)
	}
	fmt.Printf("\nSame values in the same order: true (n=%d)\n", *n)
}
