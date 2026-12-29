// Command patchlist shows where JSON list updates lose their meaning.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type observation struct {
	decoded, action, stored, forwarded, replayed string
}

func observe(old record, data []byte, aware bool) (observation, error) {
	simple, change, err := decodeBoth(data)
	if err != nil {
		return observation{}, err
	}
	var request any = change
	if !aware {
		request = simple
		change = simple.intent()
	}
	decoded := "missing"
	if !aware || change.present {
		list, err := json.Marshal(change.tags)
		if err != nil {
			return observation{}, err
		}
		decoded = string(list)
	}
	stored, err := json.Marshal(change.apply(old))
	if err != nil {
		return observation{}, err
	}
	wire, err := json.Marshal(request)
	if err != nil {
		return observation{}, err
	}
	// A second handler receives the forwarded request against the SAME initial state.
	again, replay, err := decodeBoth(wire)
	if err != nil {
		return observation{}, err
	}
	if !aware {
		replay = again.intent()
	}
	after, err := json.Marshal(replay.apply(old))
	if err != nil {
		return observation{}, err
	}
	return observation{decoded, change.action(), string(stored), string(wire), string(after)}, nil
}

func run() error {
	old := record{Tags: []string{"old"}}
	initial, err := json.Marshal(old)
	if err != nil {
		return err
	}
	fmt.Printf("initial=%s\n", initial)
	for _, input := range []string{`{}`, `{"tags":null}`, `{"tags":[]}`, `{"tags":["new"]}`} {
		fmt.Printf("input=%s\n", input)
		for _, mode := range []string{"plain", "aware"} {
			o, err := observe(old, []byte(input), mode == "aware")
			if err != nil {
				return err
			}
			fmt.Printf("  %s decoded=%s action=%s stored=%s forwarded=%s replayed=%s\n", mode, o.decoded, o.action, o.stored, o.forwarded, o.replayed)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
