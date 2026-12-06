package loader

import (
	"os"
	"path/filepath"
)

type Document struct {
	ID      int
	Content string
}

func LoadDocuments(dir string) ([]Document, error) {
	var documents []Document

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	docID := 0

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		content, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil {
			return nil, err
		}
		documents = append(documents, Document{
			ID:      docID,
			Content: string(content),
		})

		docID++
	}

	return documents, nil
}
