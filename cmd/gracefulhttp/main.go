// Command gracefulhttp contrasts a completed drain with a Shutdown deadline
// while one real loopback HTTP request is still running.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

var scenarios = []struct {
	name    string
	budget  time.Duration
	late    bool
	wantErr error
}{
	{"finish-before", 3 * time.Second, false, nil},
	{"finish-after", 20 * time.Millisecond, true, context.DeadlineExceeded},
}

func run() error {
	for _, sc := range scenarios {
		o, err := trial(context.Background(), sc.budget, sc.late)
		if err != nil {
			return fmt.Errorf("%s: %w", sc.name, err)
		}
		if !errors.Is(o.shutdownErr, sc.wantErr) || o.activeAtReturn != sc.late ||
			o.client.status != http.StatusOK || o.client.body != reply {
			return fmt.Errorf("%s: unexpected outcome %+v", sc.name, o)
		}
		fmt.Printf("%s budget=%s listener=closed dial=refused\n", sc.name, sc.budget)
		fmt.Printf("  Shutdown=%v returnedAt=%s activeAtReturn=%t\n", o.shutdownErr, o.shutdownAt, o.activeAtReturn)
		fmt.Printf("  handlerExitAt=%s client=%d body=%q\n", o.handlerAt, o.client.status, o.client.body)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
