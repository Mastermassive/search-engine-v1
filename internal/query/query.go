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
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	var result []int
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			result = append(result, a[i])
			i++
			j++
		}
	}
	return result
}
