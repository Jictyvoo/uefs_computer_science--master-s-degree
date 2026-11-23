package busca

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

const Stage = "00-busca"

var (
	ErrNoSources = errors.New("no bibtex sources")
	ErrBadYear   = errors.New("year is not a number")
)

func normalizedHeader() []string {
	return []string{"base", "chave", "tipo", "titulo", "doi", "ano", "veiculo", "editora"}
}

func Normalize(root string) ([]table.Output, error) {
	paths, err := filepath.Glob(filepath.Join(root, Stage, "fontes", "*.bib"))
	if err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	if len(paths) == 0 {
		return nil, ErrNoSources
	}
	rows := [][]string{normalizedHeader()}
	for _, path := range paths {
		base := strings.TrimSuffix(filepath.Base(path), ".bib")
		entries, readErr := readEntries(path)
		if readErr != nil {
			return nil, readErr
		}
		for _, entry := range entries {
			row, rowErr := entryRow(base, entry)
			if rowErr != nil {
				return nil, rowErr
			}
			rows = append(rows, row)
		}
	}
	return []table.Output{{Path: filepath.Join(root, Stage, "normalizado", "busca.csv"), Rows: rows}}, nil
}

func readEntries(path string) (entries []Entry, err error) {
	file, openErr := os.Open(path)
	if openErr != nil {
		return nil, fmt.Errorf("open source: %w", openErr)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close source: %w", closeErr)
		}
	}()
	entries, err = ParseBibTeX(file)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	return entries, nil
}

func entryRow(base string, entry Entry) ([]string, error) {
	year := strings.TrimSpace(entry.Fields["year"])
	if _, err := strconv.Atoi(year); year != "" && err != nil {
		return nil, fmt.Errorf("entry %s: %w", entry.Key, ErrBadYear)
	}
	venue := clean(entry.Fields["journal"])
	if venue == "" {
		venue = clean(entry.Fields["booktitle"])
	}
	return []string{
		base,
		entry.Key,
		entry.Type,
		clean(entry.Fields["title"]),
		textkey.DOI(entry.Fields["doi"]),
		year,
		venue,
		clean(entry.Fields["publisher"]),
	}, nil
}

func clean(text string) string {
	unescape := strings.NewReplacer(`\&`, "&", "{", "", "}", "")
	return textkey.Spaces(unescape.Replace(text))
}
