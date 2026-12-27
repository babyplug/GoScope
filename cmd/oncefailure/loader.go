package main

import "sync"

type config struct {
	host string
	port int
}

type result struct {
	cfg config
	err error
}

type source func() (config, error)

// A failed source can return partially decoded data. Never publish it.
func (s source) read() result {
	cfg, err := s()
	if err != nil {
		return result{err: err}
	}
	return result{cfg: cfg}
}

type onceLoader struct {
	once  sync.Once
	fetch source
	saved result
}

func (l *onceLoader) load() result {
	l.once.Do(func() { l.saved = l.fetch.read() })
	return l.saved
}

type attempt struct {
	done chan struct{}
	out  result
}

type retryLoader struct {
	fetch source
	// Optional lab signal after a waiter has selected its attempt.
	onWait func()

	mu      sync.Mutex
	current *attempt
}

func (l *retryLoader) load() result {
	l.mu.Lock()
	if a := l.current; a != nil {
		l.mu.Unlock()
		select {
		case <-a.done:
			return a.out
		default:
			if l.onWait != nil {
				l.onWait()
			}
			<-a.done
			return a.out
		}
	}

	a := &attempt{done: make(chan struct{})}
	l.current = a
	l.mu.Unlock()

	out := l.fetch.read()
	l.mu.Lock()
	a.out = out
	if out.err != nil {
		l.current = nil // Only a subsequent caller can initiate a retry.
	}
	close(a.done) // Publish to readers of this attempt, even after a retry.
	l.mu.Unlock()
	return out
}
