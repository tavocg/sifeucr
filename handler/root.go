package handler

import (
	"net/http"

	"github.com/tavocg/sifeucr/views/base"
)

func init() {
	mux.HandleFunc("GET /{$}", root)
}

func root(w http.ResponseWriter, r *http.Request) {
	respond(w, r, response{
		HTML: base.Page(base.Params{}),
	})
}
