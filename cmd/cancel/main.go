// Command cancel compares two ways to handle a consumer that stops after item 1.
package main

import (
	"context"
	"fmt"
)

type producer struct {
	values  <-chan int
	blocked <-chan struct{} // item 2 found no receiver
	done    <-chan struct{}
	sent    int
	err     error
}

// Only read sent and err after done closes.
func start(ctx context.Context, aware bool) *producer {
	values := make(chan int)
	blocked := make(chan struct{})
	done := make(chan struct{})
	p := &producer{values: values, blocked: blocked, done: done}
	go func() {
		defer close(done)
		defer close(values)
		for i := 1; i <= 3; i++ {
			// A nonblocking probe proves the second send could not proceed at
			// this point. If a receiver was ready, do not send the item twice.
			if i == 2 {
				select {
				case values <- i:
					p.sent++
					continue
				default:
					close(blocked)
				}
			}
			if aware {
				select {
				case values <- i:
				case <-ctx.Done():
					p.err = ctx.Err()
					return
				}
			} else {
				values <- i
			}
			p.sent++
		}
	}()
	return p
}

// Draining is the explicit release for a plain send. It also works if
// the caller exits early, or the producer has already closed the stream.
func (p *producer) drainAndJoin() {
	for range p.values {
	}
	<-p.done
}

func demo(aware bool) {
	ctx, cancel := context.WithCancel(context.Background())
	p := start(ctx, aware)
	defer p.drainAndJoin()
	defer cancel()
	fmt.Printf("received=%d; consumer stopped\n", <-p.values)
	<-p.blocked
	fmt.Println("item 2: no receiver")
	cancel()
	if !aware {
		fmt.Println("cancel alone cannot release a plain send; cleanup drains the stream")
		p.drainAndJoin()
	} else {
		// Do not drain until the producer has exited: only cancellation is ready.
		<-p.done
	}
	fmt.Printf("joined: sent=%d err=%v\n", p.sent, p.err)
}

func main() {
	fmt.Println("Plain send")
	demo(false)
	fmt.Println("Cancel-aware select")
	demo(true)
}
