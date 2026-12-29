// Command errorclass traces storage causes through a repository and service.
package main

import (
	"errors"
	"fmt"
)

type scenario struct {
	name  string
	cause error
	mode  propagation
}

func scenarios() []scenario {
	invalid := &validationError{Field: "sku"}
	other := errors.New("unexpected failure")
	nested := errors.Join(fmt.Errorf("primary: %w", errBusy), errors.Join(nil, fmt.Errorf("replica: %w", errBusy)))
	return []scenario{
		{"nil", nil, wrap},
		{"busy/wrap", errBusy, wrap},
		{"busy/text", errBusy, textOnly},
		{"invalid/wrap", invalid, wrap},
		{"invalid/text", invalid, textOnly},
		{"same-text", errors.New(errBusy.Error()), wrap},
		{"join/nil", errors.Join(nil, nil), wrap},
		{"join/busy+nil", errors.Join(errBusy, nil), wrap},
		{"join/busy+busy", nested, wrap},
		{"join/busy+invalid", errors.Join(errBusy, invalid), wrap},
		{"join/invalid+busy", errors.Join(invalid, errBusy), wrap},
		{"join/busy+unknown", errors.Join(errBusy, other), wrap},
		{"join/nested-invalid", errors.Join(nested, fmt.Errorf("check: %w", invalid)), wrap},
		{"join/text", errors.Join(errBusy, invalid), textOnly},
	}
}

func main() {
	fmt.Printf("%-20s %-8s %-9s %s\n", "case", "IsBusy", "AsInvalid", "action")
	for _, s := range scenarios() {
		err := service(repository(s.cause), s.mode)
		d := handler(err)
		fmt.Printf("%-20s %-8t %-9t %s\n", s.name, d.Storage, d.Validation, d.Action)
	}
}
