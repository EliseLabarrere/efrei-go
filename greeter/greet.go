package greeter

import (
	"fmt"
)

type Language string

var phrasebook = map[Language]string{
	"fr": "Bonjour le monde !",
	"es": "¡Hola Mundo!",
	"de": "Hallo Welt!",
	"en": "Hello Word!",
}

func Greet(l Language) (string, error) {
	greeting, ok := phrasebook[l]
	if !ok {
		return fmt.Sprintf("Unsupported language: %q", l), error(nil)
	}
	return greeting, error(nil)
}
