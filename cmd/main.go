package main

import (
	"fmt"
	"strings"
)

func main() {

	documents := []string{
		"Go is fast",
		"jo is simple, he go fast",
		"go power rangers",
		"Go! now?",
	}

	fmt.Println(documents)

	index := BuildIndex(documents)

	for word, docs := range index {
		fmt.Println(word, " ", docs)
	}

	var query = "go"
	query = Normalise(query)

	fmt.Println("search:", Search(query, index))
	results := Search(query, index)

	for _, docID := range results {
		fmt.Println(documents[docID])
	}

	var queryAnd = "go fast"

	fmt.Println("search and:", SearchAnd(queryAnd, index))

}

func SearchAnd(term string, index map[string][]int) []int {
	var terms = strings.Fields(term)
	for idx, query := range terms {
		terms[idx] = Normalise(query)
	}
	var intersects []int

	for _, docId := range index[terms[0]] {
		for _, docId2 := range index[terms[1]] {
			if docId == docId2 {
				intersects = append(intersects, docId)
			}
		}
	}

	return intersects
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
