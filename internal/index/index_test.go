package index

import (
	"fmt"
	"testing"
)

func TestBuildIndex(t *testing.T) {
	docs := []string{
		"I am go",
		"a lion go",
		"do lion",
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
