package handler

import (
	"fmt"
	"net/http"
)

func init() {
	mux.HandleFunc("GET /", root)
}

func root(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world!")
}
