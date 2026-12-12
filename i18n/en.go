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
	"hello": "Hello, world!",
}
