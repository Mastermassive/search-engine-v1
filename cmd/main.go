package main

import (
	"fmt"

	buildindex "search-engine/internal/index"
	loader "search-engine/internal/loader"
	search "search-engine/internal/query"
	tokenizer "search-engine/internal/tokenizer"
)

func main() {

	documents, err := loader.LoadDocuments("data")
	if err != nil {
		panic(err)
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

	fmt.Println("search and: ", search.SearchAnd(queryAnd, index))
	fmt.Println(search.Search("go", index))
	fmt.Println(search.Search("now", index))
	fmt.Println("search or: ", search.SearchOr("go now", index))

}
