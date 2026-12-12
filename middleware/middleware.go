// Package middleware provides composable HTTP middleware.
package middleware

import "net/http"

// Middleware wraps a handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// Stack applies middleware to h in the given order: the first one is the
// outermost, so it runs first on the way in and last on the way out.
func Stack(h http.Handler, mw ...Middleware) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}
