// Command retry counts the work caused by one request through three layers.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

var (
	temporary = errors.New("origin unavailable")
	permanent = errors.New("invalid request")
)

type policy struct {
	name   string
	limits [3]int
}

var (
	every      = policy{"every", [3]int{3, 3, 3}}
	clientOnly = policy{"client", [3]int{1, 1, 3}}
)

type counts struct {
	attempts [3]int
	origin   int
}

// Each invocation gets its own retry budget. Counts span the whole request.
func execute(ctx context.Context, p policy, origin func(int) error) (counts, error) {
	var c counts
	var call func(int) error
	call = func(layer int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if layer == len(p.limits) {
			c.origin++
			return origin(c.origin)
		}
		var err error
		for range p.limits[layer] {
			c.attempts[layer]++
			err = call(layer + 1)
			if stop := ctx.Err(); stop != nil {
				return stop
			}
			if !errors.Is(err, temporary) {
				return err
			}
		}
		return err
	}
	err := call(0)
	return c, err
}

func demo(w io.Writer, recoverAt int) error {
	if recoverAt < 1 || recoverAt > 27 {
		return errors.New("-recover-at must be between 1 and 27")
	}
	if _, err := fmt.Fprintln(w, "scenario       retry   gateway service client origin result"); err != nil {
		return err
	}
	recovery := fmt.Sprintf("recover-%d", recoverAt)
	for _, scenario := range []string{"always-fail", recovery, "permanent", "cancel-2", "expired"} {
		for _, p := range []policy{every, clientOnly} {
			var ctx context.Context
			var cancel context.CancelFunc
			if scenario == "expired" {
				ctx, cancel = context.WithDeadline(context.Background(), time.Unix(0, 0))
			} else {
				ctx, cancel = context.WithCancel(context.Background())
			}
			c, err := execute(ctx, p, func(n int) error {
				switch scenario {
				case "permanent":
					return permanent
				case "cancel-2":
					if n == 2 {
						cancel()
					}
				case recovery:
					if n == recoverAt {
						return nil
					}
				}
				return temporary
			})
			cancel()
			result := "success"
			if err != nil {
				result = err.Error()
			}
			a := c.attempts
			if _, err := fmt.Fprintf(w, "%-14s %-7s %7d %7d %6d %6d %s\n", scenario, p.name, a[0], a[1], a[2], c.origin, result); err != nil {
				return err
			}
		}
	}
	return nil
}

func main() {
	n := flag.Int("recover-at", 10, "first successful origin call in the recovery scenario (1..27)")
	flag.Parse()
	if err := demo(os.Stdout, *n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
