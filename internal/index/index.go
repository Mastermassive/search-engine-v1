package index

import (
	"strings"

	tokenizer "search-engine/internal/tokenizer"
)

func BuildIndex(documents []string) map[string][]int {
	var stopWords = map[string]bool{
		"the": true,
		"is":  true,
		"a":   true,
		"an":  true,
		"of":  true,
	}

	index := make(map[string][]int)
	for docID, doc := range documents {

		words := strings.Fields(doc)

		for _, word := range words {
			if stopWords[word] {
				continue
			}
			word = tokenizer.Normalise(word)
			index[word] = append(index[word], docID)
		}
	}
	return index
}
