package tokenizer

import (
	"testing"
)

func TestNormalise(t *testing.T) {
	got := Normalise("Go!")
	want := "go"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
