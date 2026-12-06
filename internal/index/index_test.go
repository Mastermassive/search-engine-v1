package index

import (
	"fmt"
	"search-engine/internal/loader"
	"testing"
)

func TestBuildIndex(t *testing.T) {
	docs := []loader.Document{
		{
			ID:      0,
			Content: "I am go",
		},
		{
			ID:      1,
			Content: "a lion go",
		},
		{
			ID:      2,
			Content: "do lion",
		},
	}
	got := BuildIndex(docs)
	want := map[string][]int{
		"i":    {0},
		"am":   {0},
		"go":   {0, 1},
		"lion": {1, 2},
		"do":   {2},
	}
	fmt.Println(got)
	for word := range got {
		for i := 0; i < len(got[word]); i++ {
			if got[word][i] != want[word][i] {
				t.Errorf("wrong index of word: %q", word)
			}
		}
	}
}
