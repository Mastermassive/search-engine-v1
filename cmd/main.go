package main

import (
	"fmt"
	"strings"
)

func main() {

	documents := []string{
		"Go is fast",
		"jo is simple",
		"go power rangers",
		"Go! now?",
	}

	fmt.Println(documents)

	index := BuildIndex(documents)

	for word, docs := range index {
		fmt.Println(word, " ", docs)
	}

	fmt.Println("search:", Search("go", index))

	results := Search("go", index)

	for _, docID := range results {
		fmt.Println(documents[docID])
	}
}

func Search(term string, index map[string][]int) []int {
	return index[term]
}

func Normalise(word string) string {
	word = strings.ToLower(word)
	word = strings.Trim(word, ".,!?")
	return word
}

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
			word = Normalise(word)
			index[word] = append(index[word], docID)
		}
	}
	return index
}
