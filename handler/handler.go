/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package handler implements handlers
package handler

import (
	"context"
	"net/http"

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
