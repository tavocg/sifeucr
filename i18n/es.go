/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

package i18n

import "github.com/tavocg/go-kick/localize"

func init() {
	if err := localize.AddLanguages(map[string]map[string]string{
		"es": es,
	}); err != nil {
		panic(err)
	}
}

var es = map[string]string{
	"hello":           "Hola, mundo!",
	"not_found.title": "Página no encontrada",
	"not_found.home":  "Volver al inicio",
}
