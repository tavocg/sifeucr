// Package server implements initialization and routing
package server

import "net/http"

func Mux(srv *http.Server) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", root)

	return mux
}
