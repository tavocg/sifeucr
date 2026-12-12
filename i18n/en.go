package i18n

import "github.com/tavocg/go-kick/localize"

func init() {
	localize.AddLanguages(map[string]map[string]string{"en": en})
}

var en = map[string]string{
	"hello": "Hello, world!",
}
