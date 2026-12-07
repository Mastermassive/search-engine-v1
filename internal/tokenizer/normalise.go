package tokenizer

import (
	"strings"
)

var stopWords = map[string]bool{
	"the": true,
	"is":  true,
	"a":   true,
	"an":  true,
	"of":  true,
}

func Normalise(word string) string {
	word = strings.ToLower(word)
	word = strings.Trim(word, ".,!?")
	return word
}

func IsStopWord(word string) bool {
	return stopWords[Normalise(word)]
}
