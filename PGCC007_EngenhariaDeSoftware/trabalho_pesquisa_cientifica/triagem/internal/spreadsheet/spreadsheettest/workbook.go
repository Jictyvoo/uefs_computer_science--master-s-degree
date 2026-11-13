package spreadsheettest

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const Header = "bibtex_key,title,author,journal,year,source,pages,volume,abstract,document_type,doi,url," +
	"affiliation,author_keywords,keywords,publisher,issn,language,note,selection_criteria,created_at," +
	"updated_at,created_by,updated_by,status,Crit\u00e9rio de exclus\u00e3o,comments"

type Row struct {
	Title, Pages, Abstract, DOI, Status, Criterion string
}

func WriteParts(tb testing.TB, path string, parts map[string]string) {
	tb.Helper()
	file, err := os.Create(path)
	if err != nil {
		tb.Fatalf("create xlsx: %v", err)
	}
	archive := zip.NewWriter(file)
	for _, name := range slices.Sorted(maps.Keys(parts)) {
		writer, createErr := archive.Create(name)
		if createErr != nil {
			tb.Fatalf("create part: %v", createErr)
		}
		if _, writeErr := writer.Write([]byte(parts[name])); writeErr != nil {
			tb.Fatalf("write part: %v", writeErr)
		}
	}
	if err = archive.Close(); err != nil {
		tb.Fatalf("close zip: %v", err)
	}
	if err = file.Close(); err != nil {
		tb.Fatalf("close xlsx: %v", err)
	}
}

func WriteArticles(tb testing.TB, path string, rows []Row) {
	tb.Helper()
	headers := strings.Split(Header, ",")
	table := [][]string{headers}
	for _, row := range rows {
		values := make([]string, len(headers))
		for header, value := range map[string]string{
			"title": row.Title, "pages": row.Pages, "abstract": row.Abstract, "doi": row.DOI,
			"status": row.Status, "Crit\u00e9rio de exclus\u00e3o": row.Criterion,
		} {
			values[slices.Index(headers, header)] = value
		}
		table = append(table, values)
	}
	WriteTable(tb, path, table)
}

type Sheet struct {
	Name  string
	Table [][]string
}

func WriteTable(tb testing.TB, path string, table [][]string) {
	tb.Helper()
	WriteSheets(tb, path, []Sheet{{Name: "Sheet1", Table: table}})
}

func WriteSheets(tb testing.TB, path string, sheets []Sheet) {
	tb.Helper()
	var shared []string
	parts := map[string]string{}
	var book, rels strings.Builder
	book.WriteString(
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
			`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`,
	)
	rels.WriteString(
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`,
	)
	for position, sheet := range sheets {
		number := position + 1
		var sheetXML strings.Builder
		sheetXML.WriteString(
			`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`,
		)
		for rowIndex, values := range sheet.Table {
			fmt.Fprintf(&sheetXML, `<row r="%d">`, rowIndex+1)
			for columnIndex, value := range values {
				if value == "" {
					continue
				}
				fmt.Fprintf(
					&sheetXML,
					`<c r="%s%d" t="s"><v>%d</v></c>`,
					column(columnIndex),
					rowIndex+1,
					len(shared),
				)
				shared = append(shared, value)
			}
			sheetXML.WriteString(`</row>`)
		}
		sheetXML.WriteString(`</sheetData></worksheet>`)
		parts[fmt.Sprintf("xl/worksheets/sheet%d.xml", number)] = sheetXML.String()
		fmt.Fprintf(
			&book,
			`<sheet name="%s" sheetId="%d" r:id="rId%d"/>`,
			escape(tb, sheet.Name),
			number,
			number,
		)
		fmt.Fprintf(
			&rels,
			`<Relationship Id="rId%d" Type="worksheet" Target="worksheets/sheet%d.xml"/>`,
			number,
			number,
		)
	}
	book.WriteString(`</sheets></workbook>`)
	rels.WriteString(`</Relationships>`)

	var strs strings.Builder
	strs.WriteString(`<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	for _, value := range shared {
		strs.WriteString(`<si><t xml:space="preserve">` + escape(tb, value) + `</t></si>`)
	}
	strs.WriteString(`</sst>`)
	parts["xl/sharedStrings.xml"] = strs.String()
	parts["xl/workbook.xml"] = book.String()
	parts["xl/_rels/workbook.xml.rels"] = rels.String()
	WriteParts(tb, path, parts)
}

func escape(tb testing.TB, value string) string {
	tb.Helper()
	var builder strings.Builder
	if err := xml.EscapeText(&builder, []byte(value)); err != nil {
		tb.Fatalf("escape: %v", err)
	}
	return builder.String()
}

func column(index int) string {
	name := ""
	for index++; index > 0; index = (index - 1) / ('Z' - 'A' + 1) {
		name = string(rune('A'+(index-1)%('Z'-'A'+1))) + name
	}
	return name
}
