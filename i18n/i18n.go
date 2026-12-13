/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

// Package i18n registers translation strings
package i18n

import "github.com/tavocg/go-kick/localize"

type TranslateFunc func(key string, args ...any) string

// T returns a translator for the request, using Spanish when no language is specified.
func T(acceptLanguage string) TranslateFunc {
	if acceptLanguage == "" {
		acceptLanguage = "es"
	}
	return localize.Translator(acceptLanguage)
}
