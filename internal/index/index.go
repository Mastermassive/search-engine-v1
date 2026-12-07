package index

import (
	"strings"

	loader "search-engine/internal/loader"
	tokenizer "search-engine/internal/tokenizer"
)

func BuildIndex(documents []loader.Document) map[string][]int {

	index := make(map[string][]int)
	for _, doc := range documents {

		words := strings.Fields(doc.Content)

		for _, word := range words {
			if tokenizer.IsStopWord(word) {
				continue
			}
			word = tokenizer.Normalise(word)
			index[word] = append(index[word], doc.ID)
		}
	}
	return index
}
