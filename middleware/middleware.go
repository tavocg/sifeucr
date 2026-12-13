/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package middleware provides composable HTTP middleware.
package middleware

import (
	"net/http"
	"slices"
)

// Middleware wraps a handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// Stack applies middleware to h in the given order: the first one is the
// outermost, so it runs first on the way in and last on the way out.
func Stack(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}
