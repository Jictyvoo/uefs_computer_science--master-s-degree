package spreadsheet

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

const sheetPart = "xl/worksheets/sheet1.xml"

func TestOpen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		parts       map[string]string
		wantStrings []string
		wantErr     bool
	}{
		{
			name: "plain and rich text",
			parts: map[string]string{
				"xl/sharedStrings.xml": `<sst><si><t>plain</t></si><si><r><t>ri</t></r><r><t>ch</t></r></si></sst>`,
				sheetPart:              `<worksheet/>`,
			},
			wantStrings: []string{"plain", "rich"},
		},
		{
			name:  "no shared strings",
			parts: map[string]string{sheetPart: `<worksheet/>`},
		},
		{
			name:    "malformed shared strings",
			parts:   map[string]string{"xl/sharedStrings.xml": `<sst><si><t>broken</si>`},
			wantErr: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "book.xlsx")
			spreadsheettest.WriteParts(t, path, testCase.parts)
			workbook, err := Open(path)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("Open() err = %v, wantErr %v", err, testCase.wantErr)
			}
			if err != nil {
				return
			}
			t.Cleanup(func() {
				if closeErr := workbook.Close(); closeErr != nil {
					t.Errorf("Close() = %v", closeErr)
				}
			})
			if !slices.Equal(workbook.strings, testCase.wantStrings) {
				t.Fatalf("strings = %v, want %v", workbook.strings, testCase.wantStrings)
			}
		})
	}
}

func TestOpenNotZip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "plain.xlsx")
	if err := os.WriteFile(path, []byte("not a zip"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("Open() = nil, want error")
	}
}

func TestOpenMissingPart(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "book.xlsx")
	spreadsheettest.WriteParts(t, path, map[string]string{"other.xml": "<x/>"})
	workbook, err := Open(path)
	if err != nil {
		t.Fatalf("Open() = %v", err)
	}
	t.Cleanup(func() { _ = workbook.Close() })
	if _, err = workbook.open(sheetPart); !errors.Is(err, ErrMissingPart) {
		t.Fatalf("open() = %v, want ErrMissingPart", err)
	}
}
