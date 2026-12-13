/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package routes registers routes and builds the HTTP handler stack.
package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/tavocg/go-kick/middleware"
)

var mux = http.NewServeMux()

func Handler(ctx context.Context, dev bool) http.Handler {
	mws := []middleware.Middleware{
		middleware.Slog(),
		middleware.NotFound(http.HandlerFunc(notFound)),
	}
	if dev {
		// Outermost, so it also sees the 404 page and serves the reload stream.
		mws = append([]middleware.Middleware{middleware.Reload(ctx)}, mws...)
	}
	return middleware.Stack(mux, mws...)
}

type response struct {
	Status int
	JSON   any
	HTML   templ.Component
}

func respond(w http.ResponseWriter, r *http.Request, res response) {
	if res.HTML != nil && res.JSON != nil {
		w.Header().Add("Vary", "Accept")
	}

	var body bytes.Buffer
	var contentType string
	var err error

	switch {
	case res.HTML != nil && (res.JSON == nil || prefersHTML(r.Header.Values("Accept"))):
		contentType = "text/html; charset=utf-8"
		err = res.HTML.Render(r.Context(), &body)
	case res.JSON != nil:
		contentType = "application/json"
		err = json.NewEncoder(&body).Encode(res.JSON)
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to prepare response", "content_type", contentType, "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}

	if res.Status != 0 {
		w.WriteHeader(res.Status)
	}

	if _, err := body.WriteTo(w); err != nil {
		slog.ErrorContext(r.Context(), "failed to write response", "content_type", contentType, "err", err)
	}
}

func prefersHTML(accept []string) bool {
	for _, value := range accept {
		if strings.Contains(value, "html") {
			return true
		}
	}
	return false
}
