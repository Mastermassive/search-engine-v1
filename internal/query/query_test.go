package query

import (
	"testing"
)

func TestSearch(t *testing.T) {
	index := map[string][]int{
		"i":    {0},
		"am":   {0},
		"go":   {0, 1},
		"lion": {1, 2},
		"do":   {2},
	}

	got := Search("go", index)
	want := []int{0, 1}

	if len(got) != len(want) {
		t.Errorf("Search: Length mismatch %d(got), %d(want)", len(got), len(want))
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("Search: got %d, want %d", got[i], want[i])
		}
	}

}

func TestSearchAnd(t *testing.T) {
	index := map[string][]int{
		"i":    {0},
		"am":   {0},
		"go":   {0, 1},
		"lion": {1, 2},
		"do":   {2},
	}

	got := SearchAnd("go Lion", index)
	want := []int{1}

	if len(got) != len(want) {
		t.Errorf("SearchAnd: Length mismatch %d(got), %d(want)", len(got), len(want))
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("SearchAnd: got %d, want %d", got[i], want[i])
		}
	}
}

func TestIntersect(t *testing.T) {
	a := []int{1, 2, 3, 3}
	b := []int{2, 3, 4}
	got := Intersect(a, b)
	want := []int{2, 3}
	if len(got) != len(want) {
		t.Errorf("Intersect: Length mismatch %d(got), %d(want)", len(got), len(want))
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("Intersect: got %d, want %d", got[i], want[i])
		}
	}
}
