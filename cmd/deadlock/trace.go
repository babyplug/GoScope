package main

import (
	"fmt"
	"strings"
)

// Replay just the two workers and two resources used by this lab.
type trace struct {
	owner map[string]string // lock -> worker
	wants map[string]string // worker -> lock
	order map[string]string // acquisition history
}

func replay(events string) (trace, error) {
	t := trace{map[string]string{}, map[string]string{}, map[string]string{}}
	for _, line := range strings.Split(strings.TrimSuffix(events, "\n"), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || (f[0] != "W1" && f[0] != "W2") || (f[2] != "A" && f[2] != "B") {
			return t, fmt.Errorf("invalid event %q", line)
		}
		w, action, k := f[0], f[1], f[2]
		switch action {
		case "hold":
			if t.owner[k] != "" || t.wants[w] != "" || strings.Contains(t.order[w], k) {
				return t, fmt.Errorf("invalid acquisition %q", line)
			}
			t.owner[k] = w
			t.order[w] += k
		case "blocked":
			if len(t.owner) != 2 || t.owner[k] == w || t.wants[w] != "" || len(t.order[w]) != 1 {
				return t, fmt.Errorf("invalid wait %q", line)
			}
			t.wants[w] = k
		case "release":
			if t.owner[k] != w || t.wants[w] != "" || len(t.order[w]) != 2 {
				return t, fmt.Errorf("invalid release %q", line)
			}
			delete(t.owner, k)
		default:
			return t, fmt.Errorf("unknown action %q", action)
		}
	}
	return t, nil
}

func (t trace) cycle() string {
	a := "W1"
	x := t.wants[a]
	b := t.owner[x]
	y := t.wants[b]
	if b == "" || b == a || t.owner[y] != a {
		return ""
	}
	return strings.Join([]string{a, x, b, y, a}, " -> ")
}

func (t trace) complete() bool {
	return len(t.owner) == 0 && len(t.wants) == 0 && t.order["W1"] == "AB" && t.order["W2"] == "AB"
}
