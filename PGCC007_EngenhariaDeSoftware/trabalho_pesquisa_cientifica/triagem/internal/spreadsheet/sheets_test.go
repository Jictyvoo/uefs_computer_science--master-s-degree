package spreadsheet

import (
	"errors"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func twoSheetParts(rows string) map[string]string {
	const (
		mainNS      = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
		relationsNS = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	)
	return map[string]string{
		"xl/workbook.xml": `<workbook ` + mainNS + ` ` + relationsNS + `><sheets>` +
			`<sheet name="First" sheetId="1" r:id="rId1"/>` +
			`<sheet name="Second &amp; Last" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships>` +
			`<Relationship Id="rId1" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Target="/xl/worksheets/sheet9.xml"/></Relationships>`,
		"xl/sharedStrings.xml":     `<sst><si><t>shared</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet><sheetData>` + rows + `</sheetData></worksheet>`,
		"xl/worksheets/sheet9.xml": `<worksheet><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>other</t></is></c></row></sheetData></worksheet>`,
	}
}

func TestSheetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		parts     map[string]string
		wantNames []string
		wantErr   error
	}{
		{
			name:      "ordered with entity",
			parts:     twoSheetParts(``),
			wantNames: []string{"First", "Second & Last"},
		},
		{
			name:    "no workbook part",
			parts:   map[string]string{"xl/sharedStrings.xml": `<sst/>`},
			wantErr: ErrMissingPart,
		},
		{
			name:    "malformed workbook",
			parts:   map[string]string{"xl/workbook.xml": `<workbook><sheets><sheet>`},
			wantErr: ErrBrokenWorkbook,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			workbook := openParts(t, testCase.parts)
			got, err := workbook.SheetNames()
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("SheetNames() err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.wantNames) {
				t.Fatalf("SheetNames() = %q, want %q", got, testCase.wantNames)
			}
		})
	}
}

func TestSheetRows(t *testing.T) {
	t.Parallel()

	sparse := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1"><v>1.0</v></c><c r="AA1" t="inlineStr"><is><t>wide</t></is></c></row>` +
		`<row r="3"><c r="B3"><v>42</v></c></row>`
	noRef := `<row r="1"><c t="s"><v>0</v></c></row>`
	badShared := `<row r="1"><c r="A1" t="s"><v>7</v></c></row>`
	noNumber := `<row><c r="A1"><v>1</v></c></row>`
	negativeRow := `<row r="-1"><c r="A1"><v>1</v></c></row>`
	zeroRow := `<row r="0"><c r="A1"><v>1</v></c></row>`
	hugeRow := `<row r="900000000"><c r="A1"><v>1</v></c></row>`
	pastLastRow := `<row r="1048577"><c r="A1"><v>1</v></c></row>`
	broken := `<row r="1"><c r="A1">`

	testCases := []struct {
		name      string
		parts     map[string]string
		sheet     string
		wantTable [][]string
		wantErr   error
		isFailure bool
	}{
		{
			name:  "sparse cells keep their columns",
			parts: twoSheetParts(sparse),
			sheet: "First",
			wantTable: [][]string{
				append([]string{"shared", "", "1.0"}, append(make([]string, 23), "wide")...),
				nil,
				{"", "42"},
			},
		},
		{
			name:      "second sheet through an absolute target",
			parts:     twoSheetParts(sparse),
			sheet:     "Second & Last",
			wantTable: [][]string{{"other"}},
		},
		{
			name:    "unknown sheet",
			parts:   twoSheetParts(sparse),
			sheet:   "Missing",
			wantErr: ErrUnknownSheet,
		},
		{
			name:    "cell without reference",
			parts:   twoSheetParts(noRef),
			sheet:   "First",
			wantErr: ErrBadCellRef,
		},
		{
			name:    "shared string out of range",
			parts:   twoSheetParts(badShared),
			sheet:   "First",
			wantErr: ErrBadSharedString,
		},
		{
			name:    "row without number",
			parts:   twoSheetParts(noNumber),
			sheet:   "First",
			wantErr: ErrMissingRowNumber,
		},
		{
			name:    "negative row number",
			parts:   twoSheetParts(negativeRow),
			sheet:   "First",
			wantErr: ErrBadRowNumber,
		},
		{
			name:    "zero row number",
			parts:   twoSheetParts(zeroRow),
			sheet:   "First",
			wantErr: ErrMissingRowNumber,
		},
		{
			name:    "row number far beyond the sheet limit",
			parts:   twoSheetParts(hugeRow),
			sheet:   "First",
			wantErr: ErrBadRowNumber,
		},
		{
			name:    "row number one past the sheet limit",
			parts:   twoSheetParts(pastLastRow),
			sheet:   "First",
			wantErr: ErrBadRowNumber,
		},
		{
			name:      "malformed sheet",
			parts:     twoSheetParts(broken),
			sheet:     "First",
			isFailure: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			workbook := openParts(t, testCase.parts)
			got, err := workbook.Sheet(testCase.sheet)
			if testCase.isFailure {
				if err == nil {
					t.Fatal("Sheet() = nil error, want failure")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Sheet() err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.EqualFunc(got, testCase.wantTable, slices.Equal) {
				t.Fatalf("Sheet() = %q, want %q", got, testCase.wantTable)
			}
		})
	}
}

func TestSheetRoundTrip(t *testing.T) {
	t.Parallel()

	table := [][]string{
		{"id", "title", "note"},
		{"1", "  padded  ", ""},
		{"2", "line\nbreak, \"quoted\"", "Fora do escopo"},
	}
	path := t.TempDir() + "/book.xlsx"
	spreadsheettest.WriteSheets(t, path, []spreadsheettest.Sheet{
		{Name: "Dados", Table: table},
		{Name: "An\u00e1lises", Table: [][]string{{"x"}}},
	})
	workbook, err := Open(path)
	if err != nil {
		t.Fatalf("Open() = %v", err)
	}
	t.Cleanup(func() { _ = workbook.Close() })

	got, err := workbook.Sheet("Dados")
	if err != nil {
		t.Fatalf("Sheet() = %v", err)
	}
	want := [][]string{table[0], table[1][:2], table[2]}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Sheet() = %q, want %q", got, want)
	}
	names, err := workbook.SheetNames()
	if err != nil || !slices.Equal(names, []string{"Dados", "An\u00e1lises"}) {
		t.Fatalf("SheetNames() = %q, %v", names, err)
	}
}
