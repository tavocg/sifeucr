package handler

import (
	"log/slog"
	"net/http"

	"github.com/tavocg/sifeucr/i18n"
	"github.com/tavocg/sifeucr/views"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	t := i18n.T(r.Header.Get("Accept-Language"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if err := views.NotFound(t).Render(r.Context(), w); err != nil {
		slog.ErrorContext(r.Context(), "failed to render 404 page", "err", err)
	}
}
