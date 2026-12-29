package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestMatrix(t *testing.T) {
	want := map[string]decision{
		"nil":                 {false, false, success},
		"busy/wrap":           {true, false, retry},
		"busy/text":           {false, false, unknown},
		"invalid/wrap":        {false, true, validation},
		"invalid/text":        {false, false, unknown},
		"same-text":           {false, false, unknown},
		"join/nil":            {false, false, success},
		"join/busy+nil":       {true, false, retry},
		"join/busy+busy":      {true, false, retry},
		"join/busy+invalid":   {true, true, validation},
		"join/invalid+busy":   {true, true, validation},
		"join/busy+unknown":   {true, false, unknown},
		"join/nested-invalid": {true, true, validation},
		"join/text":           {false, false, unknown},
	}
	for _, s := range scenarios() {
		expected, ok := want[s.name]
		if !ok {
			t.Fatalf("unexpected or duplicate scenario %q", s.name)
		}
		delete(want, s.name)
		t.Run(s.name, func(t *testing.T) {
			got := handler(service(repository(s.cause), s.mode))
			if got != expected {
				t.Fatalf("got %+v want %+v", got, expected)
			}
		})
	}
	if len(want) != 0 {
		t.Fatalf("missing scenarios %v", want)
	}
}

func TestBoundaryIdentity(t *testing.T) {
	invalid := &validationError{Field: "sku"}
	for _, cause := range []error{errBusy, invalid, errors.Join(errBusy, invalid)} {
		repo := repository(cause)
		kept := service(repo, wrap)
		lost := service(repo, textOnly)
		if errors.Unwrap(kept) != repo || errors.Unwrap(repo) != cause || !errors.Is(kept, cause) {
			t.Fatal("original identity lost", cause)
		}
		if kept.Error() != lost.Error() || errors.Unwrap(lost) != nil || errors.Is(lost, cause) {
			t.Fatal("expected equal text without identity", cause)
		}
		// A later %w cannot restore the erased cause.
		if got := handler(fmt.Errorf("outer: %w", lost)); got != (decision{Action: unknown}) {
			t.Fatal(got)
		}
	}
	if repository(nil) != nil || service(nil, wrap) != nil || service(nil, textOnly) != nil || errors.Join(nil, nil) != nil {
		t.Fatal("unexpected error on success")
	}
	if errors.Is(errors.New(errBusy.Error()), errBusy) {
		t.Fatal("matched by message")
	}
}

func TestNestedTargets(t *testing.T) {
	sku := &validationError{Field: "sku"}
	price := &validationError{Field: "price"}
	for _, tc := range []struct{ first, second *validationError }{{sku, price}, {price, sku}} {
		joined := errors.Join(nil, repository(errBusy), errors.Join(repository(tc.first), tc.second))
		err := service(joined, wrap)
		var target *validationError
		if !errors.As(err, &target) || target != tc.first || target.Field != tc.first.Field {
			t.Fatalf("wrong target %p", target)
		}
		if !errors.Is(err, tc.second) || !errors.Is(err, errBusy) {
			t.Fatal("missing nested cause")
		}
		if got := handler(err); got != (decision{true, true, validation}) {
			t.Fatal(got)
		}
	}
}

func TestConservativeRetry(t *testing.T) {
	erased := service(repository(errBusy), textOnly)
	var empty *validationError
	for _, tc := range []struct {
		err  error
		want decision
	}{
		{errBusy, decision{true, false, retry}},
		{errors.Join(nil, repository(errBusy), errors.Join(errBusy, nil)), decision{true, false, retry}},
		{errors.Join(erased, errBusy), decision{true, false, unknown}},
		{errors.Join(errBusy, errors.Join(repository(errBusy), errors.New("storage busy"))), decision{true, false, unknown}},
		{fmt.Errorf("first: %w second: %w", errBusy, errors.New("permanent")), decision{true, false, unknown}},
		{empty, decision{false, true, unknown}},
		{errors.Join(errBusy, empty), decision{true, true, unknown}},
	} {
		if got := handler(tc.err); got != tc.want {
			t.Errorf("%v got %+v want %+v", tc.err, got, tc.want)
		}
	}
}

func TestConcurrentClassification(t *testing.T) {
	busy := repository(errBusy)
	invalid := repository(&validationError{Field: "sku"})
	// Readers share the same immutable trees. Each As target must be local.
	cases := []struct {
		err  error
		want decision
	}{
		{nil, decision{false, false, success}},
		{service(busy, wrap), decision{true, false, retry}},
		{service(errors.Join(busy, invalid), wrap), decision{true, true, validation}},
		{service(errors.Join(busy, service(invalid, textOnly)), wrap), decision{true, false, unknown}},
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 20 {
				for _, tc := range cases {
					if got := handler(tc.err); got != tc.want {
						t.Errorf("got %+v want %+v", got, tc.want)
						return
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
