// Command deadlock replays mutex contention in disposable subprocesses.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const childFlag = "--lock-child"

// os/exec copies stdout to this writer and joins the copy before Wait returns.
// Keep a bounded transcript even if the helper misbehaves.
type capture struct {
	buf  bytes.Buffer
	stop context.CancelFunc
}

func (c *capture) Write(p []byte) (int, error) {
	const limit = 64 << 10
	if len(p) > limit-c.buf.Len() {
		return 0, errors.New("child output too large")
	}
	c.buf.Write(p)
	if c.stop != nil && bytes.HasSuffix(c.buf.Bytes(), []byte("\n")) {
		t, err := replay(c.buf.String())
		if err == nil && t.cycle() != "" {
			c.stop()
		}
	}
	return len(p), nil
}

type outcome struct {
	events, stderr, cycle string
	reaped, detected      bool
}

func runChild(parent context.Context, mode string) (outcome, error) {
	exe, err := os.Executable()
	if err != nil {
		return outcome{}, err
	}
	deadline, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	ctx, stop := context.WithCancel(deadline)
	defer stop()
	cmd := exec.CommandContext(ctx, exe, childFlag, mode)
	cmd.WaitDelay = time.Second
	var stdout, stderr capture
	if mode == "opposite" {
		stdout.stop = stop
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Start(); err != nil {
		return outcome{}, err
	}
	waitErr := cmd.Wait()
	o := outcome{events: stdout.buf.String(), stderr: stderr.buf.String(), reaped: cmd.ProcessState != nil}
	o.detected = bytes.Contains(stderr.buf.Bytes(), []byte("fatal error: all goroutines are asleep - deadlock!"))
	if err := deadline.Err(); err != nil {
		return o, err
	}
	t, err := replay(o.events)
	if err != nil {
		return o, fmt.Errorf("child transcript: %w (exit %v)", err, waitErr)
	}
	o.cycle = t.cycle()
	if mode == "opposite" {
		var exit *exec.ExitError
		if o.cycle == "" || !errors.As(waitErr, &exit) || (ctx.Err() == nil && !o.detected) {
			return o, fmt.Errorf("unexpected opposite run: %v", waitErr)
		}
	} else if waitErr != nil || !t.complete() {
		return o, fmt.Errorf("incomplete ordered run: %v", waitErr)
	}
	return o, nil
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == childFlag {
		child(os.Args[2] == "opposite")
		return
	}
	for _, mode := range []string{"opposite", "ordered"} {
		o, err := runChild(context.Background(), mode)
		fmt.Printf("%s\n%s", mode, o.events)
		if err != nil {
			fmt.Fprintln(os.Stderr, err, o.stderr)
			os.Exit(1)
		}
		if mode == "opposite" {
			fmt.Printf("cycle=%s runtime-diagnostic=%t reaped=%t\n", o.cycle, o.detected, o.reaped)
		} else {
			fmt.Printf("completed=2 reaped=%t\n", o.reaped)
		}
	}
}
