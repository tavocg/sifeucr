/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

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
