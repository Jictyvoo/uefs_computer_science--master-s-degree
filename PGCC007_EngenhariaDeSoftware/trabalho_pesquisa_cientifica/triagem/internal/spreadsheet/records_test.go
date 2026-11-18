package spreadsheet

import (
	"errors"
	"path/filepath"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func TestWorkbookRecords(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "records.xlsx")
	spreadsheettest.WriteTable(t, path, [][]string{
		{"title", "Categoria SWEBOK v4 (KA principal)", "Observa\u00e7\u00e3o"},
		{"  First  ", "07 - Software Maintenance", "ok"},
		{"Second"},
	})
	workbook, err := Open(path)
	if err != nil {
		t.Fatalf("Open() = %v", err)
	}
	t.Cleanup(func() { _ = workbook.Close() })

	var records []Record
	for record, readErr := range workbook.Records() {
		if readErr != nil {
			t.Fatalf("Records() = %v", readErr)
		}
		records = append(records, record)
	}

	testCases := []struct {
		name   string
		index  int
		prefix string
		want   string
	}{
		{"trims exact field", 0, "title", "First"},
		{"finds by prefix", 0, "categoria swebok v4 (ka principal", "07 - Software Maintenance"},
		{"keeps cedilla headers", 0, "observa\u00e7", "ok"},
		{"missing field is empty", 1, "categoria", ""},
		{"second row title", 1, "title", "Second"},
	}
	if len(records) != 2 || records[0].Row != 2 || records[1].Row != 3 {
		t.Fatalf("records = %+v", records)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := records[testCase.index].FieldWithPrefix(testCase.prefix); got != testCase.want {
				t.Fatalf("FieldWithPrefix() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWorkbookRecordsFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		parts   map[string]string
		wantErr error
	}{
		{"missing sheet", map[string]string{"xl/other.xml": "x"}, ErrMissingPart},
		{"row without number", map[string]string{
			"xl/worksheets/sheet1.xml": `<worksheet><sheetData><row><c r="A1"><v>x</v></c></row></sheetData></worksheet>`,
		}, ErrMissingRowNumber},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			workbook := openParts(t, testCase.parts)
			var failure error
			for _, readErr := range workbook.Records() {
				if readErr != nil {
					failure = readErr
					break
				}
			}
			if !errors.Is(failure, testCase.wantErr) {
				t.Fatalf("Records() error = %v, want %v", failure, testCase.wantErr)
			}
		})
	}
}
