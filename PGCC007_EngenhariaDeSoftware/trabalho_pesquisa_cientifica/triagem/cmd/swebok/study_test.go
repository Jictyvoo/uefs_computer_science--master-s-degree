package main

import (
	"errors"
	"path/filepath"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func newApp(tb testing.TB) app {
	tb.Helper()
	catalog, err := swebok.Load()
	if err != nil {
		tb.Fatalf("Load() = %v", err)
	}
	return app{catalog: catalog}
}

func TestAppReadStudies(t *testing.T) {
	t.Parallel()

	application := newApp(t)
	studies, err := application.readStudies(newFixture(t).sheet)
	if err != nil {
		t.Fatalf("readStudies() = %v", err)
	}
	want := []struct {
		row       int
		title     string
		principal int
		secondary int
	}{{2, debtTitle, 7, 9}, {3, mutationTitle, 5, 0}, {4, cropTitle, 0, 0}}
	if len(studies) != len(want) {
		t.Fatalf("studies = %d, want %d", len(studies), len(want))
	}
	for index, expected := range want {
		got := studies[index]
		if got.dossier.Row != expected.row || got.dossier.Title != expected.title ||
			got.partner.Principal != expected.principal ||
			got.partner.Secondary != expected.secondary {
			t.Fatalf("study %d = %+v", index, got)
		}
	}
	if studies[2].observation == "" {
		t.Fatal("observation not read")
	}
}

func TestAppReadStudiesFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		table   [][]string
		wantErr error
	}{
		{"header only", [][]string{{"title"}}, ErrNoStudies},
		{"blank titles skipped", [][]string{{"title", "doi"}, {"", "10.1/x"}}, ErrNoStudies},
		{"unknown principal", [][]string{{"title", principalHeader}, {"T", "Gardening"}}, swebok.ErrUnknownKA},
		{"unknown secondary", [][]string{{"title", secondaryHeader}, {"T", "99"}}, swebok.ErrUnknownKA},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "sheet.xlsx")
			spreadsheettest.WriteTable(t, path, testCase.table)
			if _, err := newApp(t).readStudies(path); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("readStudies() = %v, want %v", err, testCase.wantErr)
			}
		})
	}

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()
		if _, err := newApp(t).readStudies(filepath.Join(t.TempDir(), "absent.xlsx")); err == nil {
			t.Fatal("readStudies() error = nil")
		}
	})

	t.Run("broken sheet", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "sheet.xlsx")
		spreadsheettest.WriteParts(t, path, map[string]string{"xl/other.xml": "x"})
		if _, err := newApp(t).readStudies(path); !errors.Is(err, spreadsheet.ErrMissingPart) {
			t.Fatalf("readStudies() = %v, want %v", err, spreadsheet.ErrMissingPart)
		}
	})
}
