package query

import (
	"strings"

	tokenizer "search-engine/internal/tokenizer"
)

func SearchAnd(term string, index map[string][]int) []int {
	var terms = strings.Fields(term)
	var finalTerms []string
	for _, query := range terms {
		if tokenizer.IsStopWord(query) {
			continue
		}
		finalTerms = append(finalTerms, tokenizer.Normalise(query))
	}
	if len(finalTerms) == 0 {
		return nil
	}
	var intersects = index[finalTerms[0]]
	for i := 1; i < len(finalTerms); i++ {
		intersects = Intersect(intersects, index[finalTerms[i]])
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
