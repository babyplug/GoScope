// Command scan compares two struct layouts from G01 with separate columns.
package main

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"
)

type poor struct {
	Flag  bool
	Count int64
	ID    byte
}

type well struct {
	Count int64
	Flag  bool
	ID    byte
}

type columns struct {
	flags  []bool
	counts []int64
	ids    []byte
}

type dataset struct {
	original           []poor
	reordered          []well
	cols               columns
	wantCount, wantAll int64
}

var sizes = [...]int{1024, 1_000_000}

// Generate each logical row once and accumulate reference sums before scanning.
func build(n int) *dataset {
	d := &dataset{
		original:  make([]poor, n),
		reordered: make([]well, n),
		cols:      columns{make([]bool, n), make([]int64, n), make([]byte, n)},
	}
	for i := 0; i < n; i++ {
		flag, count, id := i%3 == 0, int64(i+1), byte(i%256)
		d.original[i] = poor{Flag: flag, Count: count, ID: id}
		d.reordered[i] = well{Count: count, Flag: flag, ID: id}
		d.cols.flags[i], d.cols.counts[i], d.cols.ids[i] = flag, count, id
		d.wantCount += count
		d.wantAll += count + int64(id)
		if flag {
			d.wantAll++
		}
	}
	return d
}

func allFields(count int64, flag bool, id byte) int64 {
	if flag {
		count++
	}
	return count + int64(id)
}

// Keep layout and workload selection outside the per-item loops.
func (d *dataset) poorCount() int64 {
	var sum int64
	for i := range d.original {
		sum += d.original[i].Count
	}
	return sum
}
func (d *dataset) wellCount() int64 {
	var sum int64
	for i := range d.reordered {
		sum += d.reordered[i].Count
	}
	return sum
}
func (d *dataset) columnCount() int64 {
	var sum int64
	for _, v := range d.cols.counts {
		sum += v
	}
	return sum
}
func (d *dataset) poorAll() int64 {
	var sum int64
	for i := range d.original {
		r := &d.original[i]
		sum += allFields(r.Count, r.Flag, r.ID)
	}
	return sum
}
func (d *dataset) wellAll() int64 {
	var sum int64
	for i := range d.reordered {
		r := &d.reordered[i]
		sum += allFields(r.Count, r.Flag, r.ID)
	}
	return sum
}
func (d *dataset) columnAll() int64 {
	var sum int64
	c := d.cols
	for i := range c.counts {
		sum += allFields(c.counts[i], c.flags[i], c.ids[i])
	}
	return sum
}

type layout struct {
	name         string
	bytesPerItem uintptr
	count, all   func() int64
}

func (d *dataset) layouts() []layout {
	return []layout{
		{"poor", unsafe.Sizeof(poor{}), d.poorCount, d.poorAll},
		{"well", unsafe.Sizeof(well{}), d.wellCount, d.wellAll},
		{"columns", unsafe.Sizeof(bool(false)) + unsafe.Sizeof(int64(0)) + unsafe.Sizeof(byte(0)), d.columnCount, d.columnAll},
	}
}

func main() {
	fmt.Printf("%s %s/%s NumCPU=%d GOMAXPROCS=%d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Println("items layout B/item B/dataset countSum allSum")
	for _, n := range sizes {
		d := build(n)
		for _, l := range d.layouts() {
			count, all := l.count(), l.all()
			if count != d.wantCount || all != d.wantAll {
				fmt.Fprintf(os.Stderr, "%s n=%d: got (%d,%d), want (%d,%d)\n", l.name, n, count, all, d.wantCount, d.wantAll)
				os.Exit(1)
			}
			fmt.Printf("%d %s %d %d %d %d\n", n, l.name, l.bytesPerItem, uintptr(n)*l.bytesPerItem, count, all)
		}
	}
}
