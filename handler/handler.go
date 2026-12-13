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
	"net/http"

	"github.com/tavocg/sifeucr/middleware"
)

var mux = http.NewServeMux()

func Handler() http.Handler {
	return middleware.Stack(
		mux,
		middleware.Log,
		middleware.NotFound(http.HandlerFunc(notFound)),
	)
}
