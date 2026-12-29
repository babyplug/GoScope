// Command typednil observes the exact error returned to HTTP middleware.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func demonstrate(name string, next endpoint, sku string) {
	req := httptest.NewRequest(http.MethodGet, "/product?sku="+sku, nil)
	rec := httptest.NewRecorder()
	// Capture the interface from this call, without repeating the lookup.
	var observed error
	middleware(func(r *http.Request) error {
		observed = next(r)
		return observed
	}).ServeHTTP(rec, req)

	var target *lookupError
	matched := errors.As(observed, &target)
	pointer := "n/a"
	if matched {
		if target == nil {
			pointer = "nil"
		} else {
			pointer = "non-nil"
		}
	}
	fmt.Printf("%s sku=%s type=%T err==nil=%t As=%t target=%s status=%d body=%q\n",
		name, sku, observed, observed == nil, matched, pointer, rec.Code, rec.Body.String())
}

func main() {
	for _, sku := range []string{"ready", "offline"} {
		demonstrate("broken", broken, sku)
		demonstrate("fixed", fixed, sku)
	}
}
