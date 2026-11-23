package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func writeBook(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.xlsx")
	spreadsheettest.WriteSheets(t, path, []spreadsheettest.Sheet{
		{
			Name:  "Consolidado",
			Table: [][]string{{"id", "titulo", ""}, {"1.0", "a, b", ""}, {"", "", ""}},
		},
		{Name: "An\u00e1lises e mais", Table: [][]string{{"k", "v"}, {"x", "1"}}},
	})
	return path
}

func TestPlanExtract(t *testing.T) {
	t.Parallel()

	book := writeBook(t)
	outDir := t.TempDir()
	testCases := []struct {
		name      string
		options   extractOptions
		wantPaths []string
		wantRows  [][][]string
		wantErr   error
		isFailure bool
	}{
		{
			name:      "all sheets with default names",
			options:   extractOptions{xlsx: book, outDir: outDir},
			wantPaths: []string{"Consolidado.csv", "An\u00e1lises_e_mais.csv"},
			wantRows: [][][]string{
				{{"id", "titulo"}, {"1.0", "a, b"}},
				{{"k", "v"}, {"x", "1"}},
			},
		},
		{
			name: "one sheet with a chosen name",
			options: extractOptions{
				xlsx:   book,
				outDir: outDir,
				sheets: "Consolidado",
				names:  "Consolidado=consolidado",
			},
			wantPaths: []string{"consolidado.csv"},
			wantRows:  [][][]string{{{"id", "titulo"}, {"1.0", "a, b"}}},
		},
		{name: "no workbook flag", options: extractOptions{outDir: outDir}, wantErr: kit.ErrUsage},
		{name: "no out flag", options: extractOptions{xlsx: book}, wantErr: kit.ErrUsage},
		{
			name:    "malformed names",
			options: extractOptions{xlsx: book, outDir: outDir, names: "Consolidado"},
			wantErr: kit.ErrUsage,
		},
		{
			name:    "name escaping the directory",
			options: extractOptions{xlsx: book, outDir: outDir, names: "Consolidado=../x"},
			wantErr: kit.ErrUsage,
		},
		{
			name:    "unknown sheet",
			options: extractOptions{xlsx: book, outDir: outDir, sheets: "Nada"},
			wantErr: spreadsheet.ErrUnknownSheet,
		},
		{
			name: "two sheets one file",
			options: extractOptions{
				xlsx:   book,
				outDir: outDir,
				names:  "Consolidado=same,An\u00e1lises e mais=same",
			},
			wantErr: ErrExtract,
		},
		{
			name:      "missing workbook",
			options:   extractOptions{xlsx: filepath.Join(outDir, "none.xlsx"), outDir: outDir},
			isFailure: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			outputs, err := planExtract(testCase.options)
			if testCase.isFailure {
				if err == nil {
					t.Fatal("planExtract() = nil error, want failure")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("planExtract() err = %v, want %v", err, testCase.wantErr)
			}
			if len(outputs) != len(testCase.wantPaths) {
				t.Fatalf("outputs = %v, want %d files", outputs, len(testCase.wantPaths))
			}
			for position, output := range outputs {
				if output.Path != filepath.Join(outDir, testCase.wantPaths[position]) {
					t.Fatalf("path = %q, want %q", output.Path, testCase.wantPaths[position])
				}
				if !slices.EqualFunc(output.Rows, testCase.wantRows[position], slices.Equal) {
					t.Fatalf("rows = %q, want %q", output.Rows, testCase.wantRows[position])
				}
			}
		})
	}
}

func TestExtractPlanThenApply(t *testing.T) {
	t.Parallel()

	book := writeBook(t)
	outDir := t.TempDir()
	args := []string{
		"extrair",
		"-xlsx",
		book,
		"-out",
		outDir,
		"-sheets",
		"Consolidado",
		"-names",
		"Consolidado=consolidado",
	}
	target := filepath.Join(outDir, "consolidado.csv")

	var planOut bytes.Buffer
	if code := kit.Main(context.Background(), args, kit.Streams{Out: &planOut, Err: &planOut}, extractCommand()); code != 0 {
		t.Fatalf("plan code = %d, output %q", code, planOut.String())
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("plan wrote the file: %v", err)
	}

	var applyOut bytes.Buffer
	if code := kit.Main(
		context.Background(),
		append(args, "--apply"),
		kit.Streams{Out: &applyOut, Err: &applyOut},
		extractCommand(),
	); code != 0 {
		t.Fatalf("apply code = %d, output %q", code, applyOut.String())
	}
	got, err := table.Read(target)
	if err != nil || len(got.Records) != 1 || got.Records[0]["titulo"] != "a, b" {
		t.Fatalf("applied file = %v, %v", got, err)
	}
	wantPlan := "file=" + target + " rows=1\nfiles=1 overwrite=0 rows=1 written=0\n"
	if planOut.String() != wantPlan {
		t.Fatalf("plan output = %q, want %q", planOut.String(), wantPlan)
	}
	if want := "files=1 overwrite=0 rows=1 written=1\n"; !bytes.HasSuffix(applyOut.Bytes(), []byte(want)) {
		t.Fatalf("apply output = %q, want suffix %q", applyOut.String(), want)
	}
}
