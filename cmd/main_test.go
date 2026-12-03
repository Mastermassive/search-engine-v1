package main

import "testing"

func TestNormalise(t *testing.T) {
	got := Normalise("Go!")
	want := "go"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestIntersect(t *testing.T) {
	a := []int{1, 2}
	b := []int{2, 3, 4}
	got := Intersect(a, b)
	want := []int{2}
	if len(got) != len(want) {
		t.Errorf("Length mismatch %d(got), %d(want)", len(got), len(want))
	}
	for i := 0; i < len(got); i++ {
		if got[i] != want[i] {
			t.Errorf("got %d, want %d", got[i], want[i])
		}
	}
}
