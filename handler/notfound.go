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

	"github.com/tavocg/sifeucr/i18n"
	"github.com/tavocg/sifeucr/views"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Accept-Language")

	t := i18n.T(r.Header.Get("Accept-Language"))

	respond(w, r, response{
		Status: http.StatusNotFound,
		HTML:   views.NotFound(t),
		JSON:   map[string]string{"error": t("not_found.title")},
	})
}
