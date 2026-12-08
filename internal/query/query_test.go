package query

import (
	"testing"
)

var index = map[string][]int{
	"i":    {0},
	"am":   {0, 1, 3},
	"go":   {0, 1, 3},
	"lion": {1, 2, 3},
	"do":   {2},
}

func TestSearch(t *testing.T) {

	got := Search("go", index)
	want := []int{0, 1, 3}

	if len(got) != len(want) {
		t.Errorf("Search: Length mismatch %d(got), %d(want)", len(got), len(want))
		return
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("Search: got %d, want %d", got[i], want[i])
			return
		}
	}

}

func TestSearchAnd(t *testing.T) {

	got := SearchAnd("go am Lion", index)
	want := []int{1, 3}

	if len(got) != len(want) {
		t.Errorf("SearchAnd: Length mismatch %d(got), %d(want)", len(got), len(want))
		return
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("SearchAnd: got %d, want %d", got[i], want[i])
			return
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
		return
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("Intersect: got %d, want %d", got[i], want[i])
			return
		}
	}
}

func TestSearchOr(t *testing.T) {
	got := SearchOr("go do lion", index)
	want := []int{0, 1, 2, 3}

	if len(got) != len(want) {
		t.Errorf("SearchOr: Length mismatch %d(got), %d(want)", len(got), len(want))
		return
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("SearchOr: wrong docID got %d, want %d", got[i], want[i])
			return
		}
	}
}

func TestIntersesctOr(t *testing.T) {
	got := IntersectOr([]int{1, 2, 4}, []int{1, 3})
	want := []int{1, 2, 3, 4}
	if len(got) != len(want) {
		t.Errorf("IntersectOr: Length mismatch %d(got), %d(want)", len(got), len(want))
		return
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("Intersect: got %d, want %d", got[i], want[i])
			return
		}
	}
}
