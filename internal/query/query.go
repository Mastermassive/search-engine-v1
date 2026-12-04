package query

import (
	"strings"

	tokenizer "search-engine/internal/tokenizer"
)

func SearchAnd(term string, index map[string][]int) []int {
	var terms = strings.Fields(term)
	for idx, query := range terms {
		terms[idx] = tokenizer.Normalise(query)
	}

	var intersects = index[terms[0]]
	for i := 1; i < len(terms); i++ {
		intersects = Intersect(intersects, index[terms[i]])
	}

	return intersects
}

func Search(term string, index map[string][]int) []int {
	return index[term]
}

func Intersect(a, b []int) []int {
	var intersects []int
	i := 0
	j := 0
	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			i++
			continue
		}
		if a[i] > b[j] {
			j++
			continue
		}
		if a[i] == b[j] {
			intersects = append(intersects, a[i])
			i++
			j++
		}
	}
	return intersects
}
