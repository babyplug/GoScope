package main

import (
	"errors"
	"fmt"
)

// Synthetic storage failures. Only this sentinel is retryable in the lab.
var errBusy = errors.New("storage busy")

type validationError struct{ Field string }

func (e *validationError) Error() string {
	if e == nil {
		return "nil validation error"
	}
	return "invalid " + e.Field
}

// Inject the storage result instead of contacting a database.
func repository(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("repository: %w", cause)
}

type propagation int

const (
	wrap propagation = iota
	textOnly
)

func service(repoErr error, mode propagation) error {
	if repoErr == nil {
		return nil
	}
	if mode == textOnly {
		return fmt.Errorf("service: %v", repoErr)
	}
	return fmt.Errorf("service: %w", repoErr)
}

type action string

const (
	success    action = "success"
	retry      action = "retry"
	validation action = "validation"
	unknown    action = "unknown"
)

type decision struct {
	Storage    bool
	Validation bool
	Action     action
}

// errors.Is answers "does any cause match?". Require every leaf to be
// the storage sentinel before recommending a retry of the entire operation.
// Inputs here are finite trees of standard wrappers, joins and lab errors.
func onlyBusy(err error) bool {
	switch e := err.(type) {
	case interface{ Unwrap() []error }:
		children := e.Unwrap()
		for _, child := range children {
			if !onlyBusy(child) {
				return false
			}
		}
		return len(children) > 0
	case interface{ Unwrap() error }:
		return onlyBusy(e.Unwrap())
	default:
		return err == errBusy
	}
}

// The handler only reports a decision. It never schedules a retry.
func handler(err error) decision {
	var target *validationError
	d := decision{
		Storage:    errors.Is(err, errBusy),
		Validation: errors.As(err, &target),
		Action:     unknown,
	}
	switch {
	case err == nil:
		d.Action = success
	case d.Validation:
		// A typed nil matches As but has no usable validation details.
		if target != nil {
			d.Action = validation
		}
	case d.Storage && onlyBusy(err):
		d.Action = retry
	}
	return d
}
