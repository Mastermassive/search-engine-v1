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

func TestIsStopWord(t *testing.T) {
	if !IsStopWord("The!") {
		t.Error("normalized stop word not recognized")
	}
	if IsStopWord("search") {
		t.Error("non stop word recognized as stop word")
	}
}
