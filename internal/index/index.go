package index

import (
	"strings"

	loader "search-engine/internal/loader"
	tokenizer "search-engine/internal/tokenizer"
)

func BuildIndex(documents []loader.Document) map[string][]int {
	var stopWords = map[string]bool{
		"the": true,
		"is":  true,
		"a":   true,
		"an":  true,
		"of":  true,
	}

	index := make(map[string][]int)
	for _, doc := range documents {

		words := strings.Fields(doc.Content)

		for _, word := range words {
			if stopWords[word] {
				continue
			}
			word = tokenizer.Normalise(word)
			index[word] = append(index[word], doc.ID)
		}
	}
	return index
}
