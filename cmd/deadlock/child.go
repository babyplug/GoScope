package main

import (
	"fmt"
	"os"
	"sync"
)

// Only run inside a disposable subprocess. One line per event.
func child(opposite bool) {
	var locks [2]sync.Mutex
	var start, held, workers sync.WaitGroup
	start.Add(2)
	held.Add(2)
	workers.Add(2)
	for id := range 2 {
		go func() {
			defer workers.Done()
			first := 0
			if opposite {
				first = id
			}
			second := 1 - first
			log := func(action string, k int) { fmt.Fprintf(os.Stdout, "W%d %s %c\n", id+1, action, 'A'+k) }
			start.Done()
			start.Wait()
			locks[first].Lock()
			log("hold", first)
			if opposite {
				// Both first acquisitions are logged before either second probe.
				held.Done()
				held.Wait()
				if !locks[second].TryLock() {
					log("blocked", second)
					locks[second].Lock()
				}
			} else {
				// Waiting for two holders of A here would itself deadlock.
				locks[second].Lock()
			}
			log("hold", second)
			// Record release intent before unlocking so a new holder cannot
			// print its acquisition before this event.
			log("release", second)
			locks[second].Unlock()
			log("release", first)
			locks[first].Unlock()
		}()
	}
	workers.Wait()
}
