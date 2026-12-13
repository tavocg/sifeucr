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

import "net/http"

// NotFound serves the supplied page when the wrapped handler returns a 404.
func NotFound(page http.Handler) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(&notFoundWriter{ResponseWriter: w, request: r, page: page}, r)
		})
	}
}

type notFoundWriter struct {
	http.ResponseWriter
	request     *http.Request
	page        http.Handler
	wroteHeader bool
	replaced    bool
}

func (w *notFoundWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = status >= 200
	if status == http.StatusNotFound {
		w.replaced = true
		w.page.ServeHTTP(w.ResponseWriter, w.request)
		return
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *notFoundWriter) Write(p []byte) (int, error) {
	if w.replaced {
		return len(p), nil
	}
	w.wroteHeader = true
	return w.ResponseWriter.Write(p)
}

func (w *notFoundWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
