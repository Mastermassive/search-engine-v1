package main

import (
	"fmt"
	"strings"
)

func main() {

	documents := []string{
		"go is fast",
		"jo is simple",
		"go power rangers",
	}

	fmt.Println(documents)

	index := make(map[string][]int)

	for docID, doc := range documents {

		words := strings.Fields(doc)

		for _, word := range words {
			index[word] = append(index[word], docID)
		}
	}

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
