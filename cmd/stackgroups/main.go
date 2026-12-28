// Command stackgroups follows two named groups across a staged drain.
package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
)

const readers, writers = 4, 2

func waitForJob(ready *sync.WaitGroup, gate <-chan struct{}, done *sync.WaitGroup) {
	defer done.Done()
	ready.Done()
	<-gate
}

func sendResult(ready *sync.WaitGroup, out chan<- struct{}, done *sync.WaitGroup) {
	defer done.Done()
	ready.Done()
	out <- struct{}{}
}

type report struct {
	before, waiting, drained, after counts
	joined                          int
}

func observe(take func() (counts, error)) (r report, err error) {
	r.before, err = take()
	if err != nil {
		return r, err
	}
	gate, out := make(chan struct{}), make(chan struct{})
	var ready, readDone, writeDone sync.WaitGroup
	ready.Add(readers + writers)
	readDone.Add(readers)
	writeDone.Add(writers)
	for range readers {
		go waitForJob(&ready, gate, &readDone)
	}
	for range writers {
		go sendResult(&ready, out, &writeDone)
	}
	drainJobs := sync.OnceFunc(func() {
		close(gate)
		readDone.Wait()
		r.joined += readers
	})
	drainResults := sync.OnceFunc(func() {
		for range writers {
			<-out
		}
		writeDone.Wait()
		r.joined += writers
	})
	defer drainResults()
	defer drainJobs()

	ready.Wait()
	// A ready signal precedes the channel operation. Confirm parking in
	// the dump itself before releasing either group, with bounded retries.
	for range 32 {
		r.waiting, err = take()
		if err != nil {
			return r, err
		}
		if r.waiting[jobs] == readers && r.waiting[results] == writers {
			break
		}
		runtime.Gosched()
	}
	if r.waiting[jobs] != readers || r.waiting[results] != writers {
		return r, fmt.Errorf("could not confirm both wait sites: %v", r.waiting)
	}
	drainJobs()
	r.drained, err = take()
	if err != nil {
		return r, err
	}
	drainResults()
	r.after, err = take()
	return r, err
}

func main() {
	r, err := observe(snapshot)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("phase waitForJob[chan receive] sendResult[chan send]")
	fmt.Println("before", r.before[jobs], r.before[results])
	fmt.Println("waiting", r.waiting[jobs], r.waiting[results])
	fmt.Println("jobs-drained", r.drained[jobs], r.drained[results])
	fmt.Println("after", r.after[jobs], r.after[results])
	fmt.Printf("joined=%d/%d\n", r.joined, readers+writers)
}
