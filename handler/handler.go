// Package handler implements handlers
package handler

import "net/http"

var mux = http.NewServeMux()

func Handler() http.Handler {
	return mux
}

func Stack(mw ...http.Handler) http.Handler {
	// TODO: Implement
}
