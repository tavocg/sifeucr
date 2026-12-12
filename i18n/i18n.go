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
