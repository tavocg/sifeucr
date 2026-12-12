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
	"hello": "Hola, mundo!",
}
