/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

/*
 * We need a wrappedWriter to expose the status code, this middleware checks if
 * the status code is a server error, and logs accordingly.
 */

type wrappedWriter struct {
	http.ResponseWriter
	status int
}

func (w *wrappedWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *wrappedWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}

func (w *wrappedWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &wrappedWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(ww, r)

		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"status", ww.status,
			"duration", time.Since(start),
		}

		if ww.status >= http.StatusInternalServerError {
			slog.ErrorContext(r.Context(), "request failed", attrs...)
			return
		}
		slog.DebugContext(r.Context(), "hit", attrs...)
	})
}
