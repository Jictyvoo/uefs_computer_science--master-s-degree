package spreadsheet

import (
	"errors"
	"path/filepath"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func openParts(t *testing.T, parts map[string]string) *Workbook {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.xlsx")
	spreadsheettest.WriteParts(t, path, parts)
	workbook, err := Open(path)
	if err != nil {
		t.Fatalf("Open() = %v", err)
	}
	t.Cleanup(func() { _ = workbook.Close() })
	return workbook
}

func TestWorkbookArticles(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "articles.xlsx")
	spreadsheettest.WriteArticles(t, path, []spreadsheettest.Row{
		{Title: "First", Pages: "1--4", DOI: "10.1/a"},
		{Title: "Second", Abstract: "Abs", Status: "Rejected", Criterion: "Fora"},
		{Title: "Third"},
		{Title: "Fourth"},
	})
	workbook, err := Open(path)
	if err != nil {
		t.Fatalf("Open() = %v", err)
	}
	t.Cleanup(func() { _ = workbook.Close() })

	testCases := []struct {
		name       string
		rows       screening.RowRange
		stopAfter  int
		wantTitles []string
	}{
		{"whole range", screening.RowRange{First: 2, Last: 5}, 0, []string{"First", "Second", "Third", "Fourth"}},
		{"middle", screening.RowRange{First: 3, Last: 4}, 0, []string{"Second", "Third"}},
		{"caller breaks", screening.RowRange{First: 2, Last: 5}, 1, []string{"First"}},
		{"beyond sheet", screening.RowRange{First: 50, Last: 60}, 0, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var titles []string
			for article, readErr := range workbook.Articles(testCase.rows) {
				if readErr != nil {
					t.Fatalf("Articles() err = %v", readErr)
				}
				titles = append(titles, article.Title)
				if len(titles) == testCase.stopAfter {
					break
				}
			}
			if len(titles) != len(testCase.wantTitles) {
				t.Fatalf("titles = %v, want %v", titles, testCase.wantTitles)
			}
			for index, title := range titles {
				if title != testCase.wantTitles[index] {
					t.Fatalf("titles = %v, want %v", titles, testCase.wantTitles)
				}
			}
		})
	}
}

func TestWorkbookArticlesErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		parts   map[string]string
		wantErr error
	}{
		{"missing sheet", map[string]string{"xl/sharedStrings.xml": "<sst/>"}, ErrMissingPart},
		{"row without number", map[string]string{sheetPart: `<worksheet><sheetData><row><c><v>1</v></c></row></sheetData></worksheet>`}, ErrMissingRowNumber},
		{"bad shared index", map[string]string{sheetPart: `<worksheet><sheetData><row r="1"><c r="A1" t="s"><v>9</v></c></row></sheetData></worksheet>`}, ErrBadSharedString},
		{"truncated sheet", map[string]string{sheetPart: `<worksheet><sheetData><row r="1"><c r="A1"`}, nil},
		{"broken row", map[string]string{sheetPart: `<worksheet><sheetData><row r="x"></row></sheetData></worksheet>`}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			workbook := openParts(t, testCase.parts)
			var gotErr error
			for _, readErr := range workbook.Articles(screening.RowRange{First: 2, Last: 9}) {
				gotErr = readErr
			}
			if gotErr == nil {
				t.Fatal("Articles() yielded no error")
			}
			if testCase.wantErr != nil && !errors.Is(gotErr, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", gotErr, testCase.wantErr)
			}
		})
	}
}

func TestDecodeRowCellTypes(t *testing.T) {
	t.Parallel()

	workbook := openParts(t, map[string]string{
		"xl/sharedStrings.xml": `<sst><si><t>shared</t></si></sst>`,
		sheetPart:              `<worksheet/>`,
	})
	row := sheetRow{Number: 4, Cells: []sheetCell{
		{Ref: "A4", Type: "s", Value: "0"},
		{Ref: "B4", Type: "inlineStr", Inline: richText{Text: "inline"}},
		{Ref: "AA4", Value: "2024"},
	}}
	decoded, err := workbook.decodeRow(row)
	if err != nil {
		t.Fatalf("decodeRow() = %v", err)
	}
	testCases := []struct {
		name   string
		column string
		want   string
	}{
		{"shared", "A", "shared"},
		{"inline", "B", "inline"},
		{"number", "AA", "2024"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := decoded.values[testCase.column]; got != testCase.want {
				t.Fatalf("column %s = %q, want %q", testCase.column, got, testCase.want)
			}
		})
	}
}
