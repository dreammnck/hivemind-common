package httpclient

import (
	"context"
	"fmt"
	"net/http"
)

// RequestOption adapts a simple request-mutating function into an OptionFunc.
// Useful for wrapping existing option helpers that don't need context.
func RequestOption(fn func(r *http.Request)) OptionFunc {
	return func(r *http.Request, _ ...context.Context) {
		fn(r)
	}
}

// HeaderOption sets a request header.
func HeaderOption(key, value string) OptionFunc {
	return func(r *http.Request, _ ...context.Context) {
		r.Header.Set(key, value)
	}
}

// BearerTokenOption sets Authorization header as a Bearer token.
func BearerTokenOption(token string) OptionFunc {
	return HeaderOption("Authorization", fmt.Sprintf("Bearer %s", token))
}

func AuthorizationOption(token string) func(r *http.Request) {
	return func(r *http.Request) {
		r.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))
	}
}

func jsonOption(r *http.Request, ctx ...context.Context) {
	if r.Header.Get("Content-Type") == "" {
		r.Header.Set("Content-Type", "application/json")
	}
}
