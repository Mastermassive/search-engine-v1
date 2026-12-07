package loader

import (
	"testing"
)

func TestLoadDocuments(t *testing.T) {
	documents, err := LoadDocuments("../../data")
	if err != nil {
		panic(err)
	}
	got := len(documents)
	want := 4
	if got != want {
		t.Errorf("Only %d documents loaded expected %d", got, want)
	}
}
