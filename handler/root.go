package handler

import (
	"net/http"

	"github.com/tavocg/sifeucr/views/base"
)

func init() {
	mux.HandleFunc("GET /{$}", root)
}

func root(w http.ResponseWriter, r *http.Request) {
	b := base.Page(base.PageParams{})

	if err := b.Render(r.Context(), w); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
