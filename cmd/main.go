package main

import (
	"fmt"

	buildindex "search-engine/internal/index"
	search "search-engine/internal/query"
	tokenizer "search-engine/internal/tokenizer"
)

func main() {

	documents := []string{
		"Go is fast",
		"go is simple, he go fast",
		"go power rangers simple fast",
		"Go! now?",
	}

	fmt.Println(documents)

	index := buildindex.BuildIndex(documents)

	for word, docs := range index {
		fmt.Println(word, " ", docs)
	}

	var query = "go"
	query = tokenizer.Normalise(query)

	fmt.Println("search:", search.Search(query, index))
	results := search.Search(query, index)

	for _, docID := range results {
		fmt.Println(documents[docID])
	}

	var queryAnd = "go fast simple"

	fmt.Println("search and:", search.SearchAnd(queryAnd, index))

}
