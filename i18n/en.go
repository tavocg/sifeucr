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
		"en": en,
	}); err != nil {
		panic(err)
	}
}

var en = map[string]string{
	"hello":           "Hello, world!",
	"not_found.title": "Page not found",
	"not_found.home":  "Back to home",
}
