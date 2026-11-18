package fulltext

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type document struct {
	path  string
	key   string
	title string
}

type Library struct {
	documents []document
}

func Index(dir string) (Library, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Library{}, fmt.Errorf("list pdf directory: %w", err)
	}
	var library Library
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !textkey.Equal(filepath.Ext(name), ".pdf") {
			continue
		}
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		title, _, _ := strings.Cut(stem, "_10.")
		library.documents = append(library.documents, document{
			path:  filepath.Join(dir, name),
			key:   textkey.Compact(stem),
			title: textkey.Compact(title),
		})
	}
	return library, nil
}

func (library Library) Find(doi, title string) (string, bool) {
	const minTitleKey = 40
	if doiKey := textkey.Compact(textkey.DOI(doi)); doiKey != "" {
		for _, candidate := range library.documents {
			if strings.HasSuffix(candidate.key, doiKey) {
				return candidate.path, true
			}
		}
	}
	titleKey := textkey.Compact(title)
	if len(titleKey) < minTitleKey {
		return "", false
	}
	for _, candidate := range library.documents {
		if len(candidate.title) >= minTitleKey &&
			(strings.HasPrefix(titleKey, candidate.title) || strings.HasPrefix(candidate.title, titleKey)) {
			return candidate.path, true
		}
	}
	return "", false
}
