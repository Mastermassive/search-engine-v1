package tokenizer

import (
	"strings"
)

func Normalise(word string) string {
	word = strings.ToLower(word)
	word = strings.Trim(word, ".,!?")
	return word
}
