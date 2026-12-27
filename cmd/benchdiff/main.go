// Command benchdiff prints a descriptive Markdown comparison of two Go benchmark logs.
package main

import (
	"fmt"
	"os"
)

func read(path string) (input, error) {
	f, err := os.Open(path)
	if err != nil {
		return input{}, err
	}
	defer f.Close()
	in, err := parse(f)
	if err != nil {
		return input{}, fmt.Errorf("%s: %w", path, err)
	}
	return in, nil
}

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: benchdiff BEFORE.txt AFTER.txt")
	}
	a, err := read(args[0])
	if err != nil {
		return err
	}
	b, err := read(args[1])
	if err != nil {
		return err
	}
	_, err = fmt.Print(report(a, b))
	return err
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
