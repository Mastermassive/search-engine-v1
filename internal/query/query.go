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

func SearchOr(term string, index map[string][]int) []int {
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
		intersects = IntersectOr(intersects, index[finalTerms[i]])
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

func IntersectOr(a, b []int) []int {
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}

	var result []int
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		switch {
		case a[i] < b[j]:
			result = append(result, a[i])
			i++
		case a[i] > b[j]:
			result = append(result, b[j])
			j++
		default:
			result = append(result, a[i])
			i++
			j++
		}
	}
	for i < len(a) {
		result = append(result, a[i])
		i++
	}
	for j < len(b) {
		result = append(result, b[j])
		j++
	}
	return result
}
